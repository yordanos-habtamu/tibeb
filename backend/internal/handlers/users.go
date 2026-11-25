package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func (h *UserHandler) ListTopics(c *gin.Context) {
	var topics []models.Topic
	h.DB.Order("name ASC").Find(&topics)
	c.JSON(http.StatusOK, gin.H{"topics": topics})
}

func (h *UserHandler) GetMe(c *gin.Context) {
	user := middleware.GetUser(c)
	var userTopics []models.UserTopic
	h.DB.Preload("Topic").Where("user_id = ?", user.ID).Find(&userTopics)
	topics := make([]models.Topic, 0, len(userTopics))
	for _, ut := range userTopics {
		topics = append(topics, ut.Topic)
	}
	c.JSON(http.StatusOK, gin.H{
		"user":             ToUserDTO(h.Cfg, user, true),
		"preferred_topics": topics,
	})
}

func (h *UserHandler) CompleteOnboarding(c *gin.Context) {
	user := middleware.GetUser(c)
	var req struct {
		Roles    []string `json:"roles"`
		TopicIDs []string `json:"topic_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid onboarding payload"})
		return
	}
	if len(req.TopicIDs) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please pick at least 3 topics so we can curate your feed."})
		return
	}

	// Always grant reader + any combination of writer/curator chosen by the user
	roleSet := map[string]bool{models.RoleReader: true}
	for _, r := range req.Roles {
		switch strings.ToLower(strings.TrimSpace(r)) {
		case models.RoleReader, models.RoleWriter, models.RoleCurator:
			roleSet[strings.ToLower(strings.TrimSpace(r))] = true
		}
	}

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", user.ID).Delete(&models.UserRole{}).Error; err != nil {
			return err
		}
		for r := range roleSet {
			if err := tx.Create(&models.UserRole{UserID: user.ID, Role: r}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("user_id = ?", user.ID).Delete(&models.UserTopic{}).Error; err != nil {
			return err
		}
		for _, tid := range req.TopicIDs {
			uid, err := uuid.Parse(tid)
			if err != nil {
				continue
			}
			_ = tx.FirstOrCreate(&models.UserTopic{UserID: user.ID, TopicID: uid}).Error
		}
		return tx.Model(user).Update("onboarding_completed", true).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save onboarding preferences"})
		return
	}

	h.DB.Preload("Roles").First(user, "id = ?", user.ID)
	c.JSON(http.StatusOK, gin.H{"user": ToUserDTO(h.Cfg, user, true)})
}

func (h *UserHandler) UpdateRoles(c *gin.Context) {
	user := middleware.GetUser(c)
	var req struct {
		Roles []string `json:"roles" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "roles array is required"})
		return
	}
	roleSet := map[string]bool{models.RoleReader: true}
	for _, r := range req.Roles {
		r = strings.ToLower(strings.TrimSpace(r))
		if r == models.RoleWriter || r == models.RoleCurator || r == models.RoleReader {
			roleSet[r] = true
		}
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", user.ID).Delete(&models.UserRole{}).Error; err != nil {
			return err
		}
		for r := range roleSet {
			if err := tx.Create(&models.UserRole{UserID: user.ID, Role: r}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update roles"})
		return
	}
	h.DB.Preload("Roles").First(user, "id = ?", user.ID)
	c.JSON(http.StatusOK, gin.H{"user": ToUserDTO(h.Cfg, user, true)})
}

func (h *UserHandler) UpdatePreferences(c *gin.Context) {
	user := middleware.GetUser(c)
	var req struct {
		TopicIDs          []string `json:"topic_ids"`
		DefaultTemplateID *string  `json:"default_template_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid preferences"})
		return
	}
	if len(req.TopicIDs) > 0 {
		h.DB.Where("user_id = ?", user.ID).Delete(&models.UserTopic{})
		for _, tid := range req.TopicIDs {
			if uid, err := uuid.Parse(tid); err == nil {
				h.DB.FirstOrCreate(&models.UserTopic{UserID: user.ID, TopicID: uid})
			}
		}
	}
	if req.DefaultTemplateID != nil {
		if uid, err := uuid.Parse(*req.DefaultTemplateID); err == nil {
			h.DB.Model(user).Update("default_template_id", uid)
		}
	}
	h.DB.Preload("Roles").First(user, "id = ?", user.ID)
	c.JSON(http.StatusOK, gin.H{"user": ToUserDTO(h.Cfg, user, true)})
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	user := middleware.GetUser(c)
	var req struct {
		DisplayName *string `json:"display_name"`
		Bio         *string `json:"bio"`
		AvatarURL   *string `json:"avatar_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid profile payload"})
		return
	}
	updates := map[string]interface{}{}
	if req.DisplayName != nil && strings.TrimSpace(*req.DisplayName) != "" {
		updates["display_name"] = strings.TrimSpace(*req.DisplayName)
	}
	if req.Bio != nil {
		updates["bio"] = strings.TrimSpace(*req.Bio)
	}
	if req.AvatarURL != nil {
		updates["avatar_url"] = strings.TrimSpace(*req.AvatarURL)
	}
	if len(updates) > 0 {
		h.DB.Model(user).Updates(updates)
	}
	h.DB.Preload("Roles").First(user, "id = ?", user.ID)
	c.JSON(http.StatusOK, gin.H{"user": ToUserDTO(h.Cfg, user, true)})
}

func (h *UserHandler) GetPublicProfile(c *gin.Context) {
	username := strings.ToLower(c.Param("username"))
	var target models.User
	if err := h.DB.Preload("Roles").Where("username = ?", username).First(&target).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	var articles []models.Article
	h.DB.Preload("Topics").Where("author_id = ? AND status = ?", target.ID, "published").
		Order("published_at DESC").Find(&articles)

	var collections []models.CuratedCollection
	h.DB.Preload("Items.Article").Where("curator_id = ? AND is_public = true", target.ID).
		Order("created_at DESC").Find(&collections)

	var circles []models.Circle
	h.DB.Preload("Channels").Where("created_by = ?", target.ID).Find(&circles)

	var followersCount, followingCount int64
	h.DB.Model(&models.Follow{}).Where("following_id = ?", target.ID).Count(&followersCount)
	h.DB.Model(&models.Follow{}).Where("follower_id = ?", target.ID).Count(&followingCount)

	isFollowing := false
	if me := middleware.GetUser(c); me != nil {
		var cnt int64
		h.DB.Model(&models.Follow{}).Where("follower_id = ? AND following_id = ?", me.ID, target.ID).Count(&cnt)
		isFollowing = cnt > 0
	}

	c.JSON(http.StatusOK, gin.H{
		"user":            ToUserDTO(h.Cfg, &target, false),
		"articles":        articles,
		"collections":     collections,
		"circles":         circles,
		"followers_count": followersCount,
		"following_count": followingCount,
		"is_following":    isFollowing,
	})
}

func (h *UserHandler) ToggleFollow(c *gin.Context) {
	me := middleware.GetUser(c)
	username := strings.ToLower(c.Param("username"))
	var target models.User
	if err := h.DB.Where("username = ?", username).First(&target).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if target.ID == me.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot follow yourself"})
		return
	}
	var existing models.Follow
	if err := h.DB.Where("follower_id = ? AND following_id = ?", me.ID, target.ID).First(&existing).Error; err == nil {
		h.DB.Delete(&existing)
		c.JSON(http.StatusOK, gin.H{"following": false})
		return
	}
	h.DB.Create(&models.Follow{FollowerID: me.ID, FollowingID: target.ID})
	c.JSON(http.StatusOK, gin.H{"following": true})
}

func (h *UserHandler) SuggestedWriters(c *gin.Context) {
	me := middleware.GetUser(c)
	var users []models.User
	q := h.DB.Preload("Roles").
		Joins("JOIN user_roles ur ON ur.user_id = users.id AND ur.role IN ('writer','curator')").
		Group("users.id").Limit(6)
	if me != nil {
		q = q.Where("users.id != ?", me.ID)
	}
	q.Find(&users)

	followedSet := map[uuid.UUID]bool{}
	if me != nil {
		var follows []models.Follow
		h.DB.Where("follower_id = ?", me.ID).Find(&follows)
		for _, f := range follows {
			followedSet[f.FollowingID] = true
		}
	}

	out := make([]gin.H, 0, len(users))
	for i := range users {
		out = append(out, gin.H{
			"user":         ToUserDTO(h.Cfg, &users[i], false),
			"is_following": followedSet[users[i].ID],
		})
	}
	c.JSON(http.StatusOK, gin.H{"writers": out})
}

func (h *UserHandler) StudioOverview(c *gin.Context) {
	me := middleware.GetUser(c)

	var articles []models.Article
	h.DB.Preload("Topics").Where("author_id = ?", me.ID).Order("updated_at DESC").Find(&articles)

	totalViews := 0
	totalPDFDownloads := 0
	for _, a := range articles {
		totalViews += a.ViewsCount
		totalPDFDownloads += a.PDFDownloadsCount
	}

	var followersCount int64
	h.DB.Model(&models.Follow{}).Where("following_id = ?", me.ID).Count(&followersCount)

	var circleActivity int64
	h.DB.Model(&models.DiscussionThread{}).
		Joins("JOIN channels ch ON ch.id = discussion_threads.channel_id").
		Joins("JOIN circles ci ON ci.id = ch.circle_id").
		Where("ci.created_by = ?", me.ID).Count(&circleActivity)

	var collectionsCount int64
	h.DB.Model(&models.CuratedCollection{}).Where("curator_id = ?", me.ID).Count(&collectionsCount)

	var templatesCount int64
	h.DB.Model(&models.PDFTemplate{}).Where("owner_id = ?", me.ID).Count(&templatesCount)

	c.JSON(http.StatusOK, gin.H{
		"stats": gin.H{
			"readers":           totalViews,
			"followers":         followersCount,
			"pdf_downloads":     totalPDFDownloads,
			"circle_activity":   circleActivity,
			"collections_count": collectionsCount,
			"templates_count":   templatesCount,
		},
		"recent_posts": articles,
	})
}
