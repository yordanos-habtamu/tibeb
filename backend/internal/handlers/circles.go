package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"gorm.io/gorm"
)

type CircleHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func (h *CircleHandler) ListCircles(c *gin.Context) {
	me := middleware.GetUser(c)
	var circles []models.Circle
	h.DB.Preload("Creator.Roles").Preload("Channels", func(db *gorm.DB) *gorm.DB {
		return db.Order("position ASC")
	}).Order("members_count DESC, created_at DESC").Find(&circles)

	joined := map[uuid.UUID]bool{}
	if me != nil {
		var ms []models.CircleMember
		h.DB.Where("user_id = ?", me.ID).Find(&ms)
		for _, m := range ms {
			joined[m.CircleID] = true
		}
	}

	out := make([]gin.H, 0, len(circles))
	for _, ci := range circles {
		out = append(out, gin.H{
			"id":            ci.ID,
			"slug":          ci.Slug,
			"name":          ci.Name,
			"initials":      ci.Initials,
			"accent_color":  ci.AccentColor,
			"description":   ci.Description,
			"members_count": ci.MembersCount,
			"creator":       ToUserDTO(h.Cfg, &ci.Creator, false),
			"channels":      ci.Channels,
			"is_member":     joined[ci.ID],
		})
	}
	c.JSON(http.StatusOK, gin.H{"circles": out})
}

func (h *CircleHandler) CreateCircle(c *gin.Context) {
	me := middleware.GetUser(c)
	var req struct {
		Name        string `json:"name" binding:"required,min=2,max=100"`
		Description string `json:"description"`
		AccentColor string `json:"accent_color"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "circle name is required"})
		return
	}
	name := strings.TrimSpace(req.Name)
	words := strings.Fields(name)
	initials := "TB"
	if len(words) >= 2 {
		initials = strings.ToUpper(string(words[0][0]) + string(words[1][0]))
	} else if len(name) >= 2 {
		initials = strings.ToUpper(name[:2])
	}

	slug := Slugify(name)
	var cnt int64
	h.DB.Model(&models.Circle{}).Where("slug = ?", slug).Count(&cnt)
	if cnt > 0 {
		slug = fmt.Sprintf("%s-%s", slug, uuid.NewString()[:4])
	}

	accent := req.AccentColor
	if accent == "" {
		accent = "#B55029"
	}
	ci := models.Circle{
		Slug:         slug,
		Name:         name,
		Initials:     initials,
		AccentColor:  accent,
		Description:  strings.TrimSpace(req.Description),
		CreatedBy:    me.ID,
		MembersCount: 1,
	}
	if err := h.DB.Create(&ci).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create circle"})
		return
	}
	h.DB.Create(&models.CircleMember{CircleID: ci.ID, UserID: me.ID, CircleRole: "owner"})
	h.DB.Create(&models.Channel{CircleID: ci.ID, Slug: "welcome", Name: "welcome", Description: "Say hello to the circle.", Position: 0})
	h.DB.Create(&models.Channel{CircleID: ci.ID, Slug: "discussion", Name: "discussion", Description: "Open threads and craft talks.", Position: 1})

	h.DB.Preload("Channels").Preload("Creator.Roles").First(&ci, "id = ?", ci.ID)
	c.JSON(http.StatusCreated, gin.H{"circle": ci})
}

func (h *CircleHandler) ToggleJoinCircle(c *gin.Context) {
	me := middleware.GetUser(c)
	slug := c.Param("slug")
	var ci models.Circle
	if err := h.DB.Where("slug = ?", slug).First(&ci).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "circle not found"})
		return
	}
	var existing models.CircleMember
	if err := h.DB.Where("circle_id = ? AND user_id = ?", ci.ID, me.ID).First(&existing).Error; err == nil {
		if existing.CircleRole == "owner" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "circle owners cannot leave their own circle"})
			return
		}
		h.DB.Delete(&existing)
		h.DB.Model(&models.Circle{}).Where("id = ?", ci.ID).UpdateColumn("members_count", gorm.Expr("GREATEST(members_count - 1, 0)"))
		c.JSON(http.StatusOK, gin.H{"is_member": false})
		return
	}
	h.DB.Create(&models.CircleMember{CircleID: ci.ID, UserID: me.ID, CircleRole: "member"})
	h.DB.Model(&models.Circle{}).Where("id = ?", ci.ID).UpdateColumn("members_count", gorm.Expr("members_count + 1"))
	c.JSON(http.StatusOK, gin.H{"is_member": true})
}

func (h *CircleHandler) CreateChannel(c *gin.Context) {
	me := middleware.GetUser(c)
	slug := c.Param("slug")
	var ci models.Circle
	if err := h.DB.Where("slug = ?", slug).First(&ci).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "circle not found"})
		return
	}
	if ci.CreatedBy != me.ID && !middleware.HasRole(c, models.RoleCurator) && !middleware.HasRole(c, models.RoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only circle owners, curators, or admins can create channels"})
		return
	}
	var req struct {
		Name        string `json:"name" binding:"required,min=2,max=50"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "channel name is required"})
		return
	}
	chSlug := Slugify(req.Name)
	var maxPos int64
	h.DB.Model(&models.Channel{}).Where("circle_id = ?", ci.ID).Count(&maxPos)
	ch := models.Channel{
		CircleID:    ci.ID,
		Slug:        chSlug,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		Position:    int(maxPos),
	}
	if err := h.DB.Create(&ch).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "channel already exists in this circle"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"channel": ch})
}

func (h *CircleHandler) ListThreads(c *gin.Context) {
	me := middleware.GetUser(c)
	chID, err := uuid.Parse(c.Param("channelId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid channel id"})
		return
	}
	var threads []models.DiscussionThread
	h.DB.Preload("Author.Roles").Preload("LinkedArticle").
		Where("channel_id = ?", chID).
		Order("is_pinned DESC, created_at DESC").Find(&threads)

	upvoted := map[uuid.UUID]bool{}
	if me != nil {
		var ups []models.ThreadUpvote
		h.DB.Where("user_id = ?", me.ID).Find(&ups)
		for _, u := range ups {
			upvoted[u.ThreadID] = true
		}
	}

	out := make([]gin.H, 0, len(threads))
	for _, t := range threads {
		item := gin.H{
			"id":            t.ID,
			"channel_id":    t.ChannelID,
			"title":         t.Title,
			"body":          t.Body,
			"is_pinned":     t.IsPinned,
			"is_locked":     t.IsLocked,
			"upvotes_count": t.UpvotesCount,
			"replies_count": t.RepliesCount,
			"created_at":    t.CreatedAt,
			"author":        ToUserDTO(h.Cfg, &t.Author, false),
			"is_upvoted":    upvoted[t.ID],
		}
		if t.LinkedArticle != nil {
			item["linked_article"] = gin.H{
				"id":    t.LinkedArticle.ID,
				"slug":  t.LinkedArticle.Slug,
				"title": t.LinkedArticle.Title,
			}
		}
		out = append(out, item)
	}
	c.JSON(http.StatusOK, gin.H{"threads": out})
}

func (h *CircleHandler) CreateThread(c *gin.Context) {
	me := middleware.GetUser(c)
	chID, err := uuid.Parse(c.Param("channelId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid channel id"})
		return
	}
	var req struct {
		Title           string  `json:"title" binding:"required,min=2,max=240"`
		Body            string  `json:"body" binding:"required,min=1"`
		LinkedArticleID *string `json:"linked_article_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and body are required"})
		return
	}
	t := models.DiscussionThread{
		ChannelID: chID,
		AuthorID:  me.ID,
		Title:     strings.TrimSpace(req.Title),
		Body:      strings.TrimSpace(req.Body),
	}
	if req.LinkedArticleID != nil && *req.LinkedArticleID != "" {
		if uid, err := uuid.Parse(*req.LinkedArticleID); err == nil {
			t.LinkedArticleID = &uid
		}
	}
	if err := h.DB.Create(&t).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start thread"})
		return
	}
	h.DB.Preload("Author.Roles").First(&t, "id = ?", t.ID)
	c.JSON(http.StatusCreated, gin.H{
		"thread": gin.H{
			"id":            t.ID,
			"channel_id":    t.ChannelID,
			"title":         t.Title,
			"body":          t.Body,
			"is_pinned":     t.IsPinned,
			"upvotes_count": t.UpvotesCount,
			"replies_count": t.RepliesCount,
			"created_at":    t.CreatedAt,
			"author":        ToUserDTO(h.Cfg, &t.Author, false),
			"is_upvoted":    false,
		},
	})
}

func (h *CircleHandler) ToggleThreadUpvote(c *gin.Context) {
	me := middleware.GetUser(c)
	tid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid thread id"})
		return
	}
	var existing models.ThreadUpvote
	if err := h.DB.Where("user_id = ? AND thread_id = ?", me.ID, tid).First(&existing).Error; err == nil {
		h.DB.Delete(&existing)
		h.DB.Model(&models.DiscussionThread{}).Where("id = ?", tid).UpdateColumn("upvotes_count", gorm.Expr("GREATEST(upvotes_count - 1, 0)"))
		c.JSON(http.StatusOK, gin.H{"upvoted": false})
		return
	}
	h.DB.Create(&models.ThreadUpvote{UserID: me.ID, ThreadID: tid})
	h.DB.Model(&models.DiscussionThread{}).Where("id = ?", tid).UpdateColumn("upvotes_count", gorm.Expr("upvotes_count + 1"))
	c.JSON(http.StatusOK, gin.H{"upvoted": true})
}

type CommentNodeDTO struct {
	ID           string           `json:"id"`
	ParentID     *string          `json:"parent_id"`
	Depth        int              `json:"depth"`
	Body         string           `json:"body"`
	UpvotesCount int              `json:"upvotes_count"`
	IsUpvoted    bool             `json:"is_upvoted"`
	CreatedAt    time.Time        `json:"created_at"`
	Author       UserDTO          `json:"author"`
	Replies      []CommentNodeDTO `json:"replies"`
}

func (h *CircleHandler) buildCommentTree(comments []models.Comment, me *models.User) []CommentNodeDTO {
	upvoted := map[uuid.UUID]bool{}
	if me != nil {
		var ups []models.CommentUpvote
		h.DB.Where("user_id = ?", me.ID).Find(&ups)
		for _, u := range ups {
			upvoted[u.CommentID] = true
		}
	}

	byParent := map[string][]models.Comment{}
	for _, cm := range comments {
		key := "root"
		if cm.ParentID != nil {
			key = cm.ParentID.String()
		}
		byParent[key] = append(byParent[key], cm)
	}

	var build func(parentKey string) []CommentNodeDTO
	build = func(parentKey string) []CommentNodeDTO {
		children := byParent[parentKey]
		out := make([]CommentNodeDTO, 0, len(children))
		for _, cm := range children {
			var pid *string
			if cm.ParentID != nil {
				s := cm.ParentID.String()
				pid = &s
			}
			body := cm.Body
			if cm.DeletedAt != nil {
				body = "[deleted]"
			}
			out = append(out, CommentNodeDTO{
				ID:           cm.ID.String(),
				ParentID:     pid,
				Depth:        cm.Depth,
				Body:         body,
				UpvotesCount: cm.UpvotesCount,
				IsUpvoted:    upvoted[cm.ID],
				CreatedAt:    cm.CreatedAt,
				Author:       ToUserDTO(h.Cfg, &cm.Author, false),
				Replies:      build(cm.ID.String()),
			})
		}
		return out
	}
	return build("root")
}

func (h *CircleHandler) ListThreadComments(c *gin.Context) {
	me := middleware.GetUser(c)
	tid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid thread id"})
		return
	}
	var comments []models.Comment
	h.DB.Preload("Author.Roles").Where("thread_id = ?", tid).Order("created_at ASC").Find(&comments)
	c.JSON(http.StatusOK, gin.H{"comments": h.buildCommentTree(comments, me)})
}

func (h *CircleHandler) CreateThreadComment(c *gin.Context) {
	me := middleware.GetUser(c)
	tid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid thread id"})
		return
	}
	h.createComment(c, me, nil, &tid)
}

func (h *CircleHandler) ListArticleComments(c *gin.Context) {
	me := middleware.GetUser(c)
	aid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	var comments []models.Comment
	h.DB.Preload("Author.Roles").Where("article_id = ?", aid).Order("created_at ASC").Find(&comments)
	c.JSON(http.StatusOK, gin.H{"comments": h.buildCommentTree(comments, me)})
}

func (h *CircleHandler) CreateArticleComment(c *gin.Context) {
	me := middleware.GetUser(c)
	aid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	h.createComment(c, me, &aid, nil)
}

func (h *CircleHandler) createComment(c *gin.Context, me *models.User, articleID, threadID *uuid.UUID) {
	var req struct {
		Body     string  `json:"body" binding:"required,min=1,max=4000"`
		ParentID *string `json:"parent_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "comment body is required"})
		return
	}
	cm := models.Comment{
		AuthorID:  me.ID,
		ArticleID: articleID,
		ThreadID:  threadID,
		Body:      strings.TrimSpace(req.Body),
		Depth:     0,
	}
	if req.ParentID != nil && *req.ParentID != "" {
		if pid, err := uuid.Parse(*req.ParentID); err == nil {
			var parent models.Comment
			if err := h.DB.First(&parent, "id = ?", pid).Error; err == nil {
				cm.ParentID = &pid
				cm.Depth = parent.Depth + 1
				if cm.Depth > 5 {
					cm.Depth = 5
				}
			}
		}
	}
	if err := h.DB.Create(&cm).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to post reply"})
		return
	}
	if threadID != nil {
		h.DB.Model(&models.DiscussionThread{}).Where("id = ?", *threadID).UpdateColumn("replies_count", gorm.Expr("replies_count + 1"))
	}
	h.DB.Preload("Author.Roles").First(&cm, "id = ?", cm.ID)
	var pid *string
	if cm.ParentID != nil {
		s := cm.ParentID.String()
		pid = &s
	}
	c.JSON(http.StatusCreated, gin.H{
		"comment": CommentNodeDTO{
			ID:           cm.ID.String(),
			ParentID:     pid,
			Depth:        cm.Depth,
			Body:         cm.Body,
			UpvotesCount: 0,
			IsUpvoted:    false,
			CreatedAt:    cm.CreatedAt,
			Author:       ToUserDTO(h.Cfg, &cm.Author, false),
			Replies:      []CommentNodeDTO{},
		},
	})
}

func (h *CircleHandler) ToggleCommentUpvote(c *gin.Context) {
	me := middleware.GetUser(c)
	cid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid comment id"})
		return
	}
	var existing models.CommentUpvote
	if err := h.DB.Where("user_id = ? AND comment_id = ?", me.ID, cid).First(&existing).Error; err == nil {
		h.DB.Delete(&existing)
		h.DB.Model(&models.Comment{}).Where("id = ?", cid).UpdateColumn("upvotes_count", gorm.Expr("GREATEST(upvotes_count - 1, 0)"))
		c.JSON(http.StatusOK, gin.H{"upvoted": false})
		return
	}
	h.DB.Create(&models.CommentUpvote{UserID: me.ID, CommentID: cid})
	h.DB.Model(&models.Comment{}).Where("id = ?", cid).UpdateColumn("upvotes_count", gorm.Expr("upvotes_count + 1"))
	c.JSON(http.StatusOK, gin.H{"upvoted": true})
}
