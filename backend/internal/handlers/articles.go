package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ArticleHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

type ArticleCardDTO struct {
	ID                string         `json:"id"`
	Slug              string         `json:"slug"`
	Title             string         `json:"title"`
	Subtitle          string         `json:"subtitle"`
	Category          string         `json:"category"`
	CoverImageURL     string         `json:"cover_image_url"`
	Excerpt           string         `json:"excerpt"`
	ReadingTimeMins   int            `json:"reading_time_mins"`
	Status            string         `json:"status"`
	Audience          string         `json:"audience"`
	IsFeatured        bool           `json:"is_featured"`
	FeaturedAt        *time.Time     `json:"featured_at,omitempty"`
	IsPaywalled       bool           `json:"is_paywalled"`
	DefaultTemplateID *string        `json:"default_template_id"`
	CircleID          *string        `json:"circle_id"`
	ReactionsCount    int            `json:"reactions_count"`
	PDFDownloadsCount int            `json:"pdf_downloads_count"`
	ViewsCount        int            `json:"views_count"`
	ScheduledAt       *time.Time     `json:"scheduled_at"`
	PublishedAt       *time.Time     `json:"published_at"`
	CreatedAt         time.Time      `json:"created_at"`
	Author            UserDTO        `json:"author"`
	Topics            []models.Topic `json:"topics"`
	IsBookmarked      bool           `json:"is_bookmarked"`
	IsReacted         bool           `json:"is_reacted"`
	ContentJSON       datatypes.JSON `json:"content_json,omitempty"`
	ContentHTML       string         `json:"content_html,omitempty"`
}

func (h *ArticleHandler) toDTO(a models.Article, me *models.User, includeContent bool, bookmarked map[uuid.UUID]bool, reacted map[uuid.UUID]bool) ArticleCardDTO {
	var tplID, circleID *string
	if a.DefaultTemplateID != nil {
		s := a.DefaultTemplateID.String()
		tplID = &s
	}
	if a.CircleID != nil {
		s := a.CircleID.String()
		circleID = &s
	}
	dto := ArticleCardDTO{
		ID:                a.ID.String(),
		Slug:              a.Slug,
		Title:             a.Title,
		Subtitle:          a.Subtitle,
		Category:          a.Category,
		CoverImageURL:     a.CoverImageURL,
		Excerpt:           a.Excerpt,
		ReadingTimeMins:   a.ReadingTimeMins,
		Status:            a.Status,
		Audience:          a.Audience,
		IsFeatured:        a.IsFeatured,
		FeaturedAt:        a.FeaturedAt,
		DefaultTemplateID: tplID,
		CircleID:          circleID,
		ReactionsCount:    a.ReactionsCount,
		PDFDownloadsCount: a.PDFDownloadsCount,
		ViewsCount:        a.ViewsCount,
		ScheduledAt:       a.ScheduledAt,
		PublishedAt:       a.PublishedAt,
		CreatedAt:         a.CreatedAt,
		Author:            ToUserDTO(h.Cfg, &a.Author, false),
		Topics:            a.Topics,
		IsBookmarked:      bookmarked[a.ID],
		IsReacted:         reacted[a.ID],
	}
	if includeContent {
		dto.ContentJSON = a.ContentJSON
		dto.ContentHTML = a.ContentHTML
	}
	return dto
}

func (h *ArticleHandler) userArticleFlags(me *models.User) (map[uuid.UUID]bool, map[uuid.UUID]bool) {
	bm := map[uuid.UUID]bool{}
	rc := map[uuid.UUID]bool{}
	if me == nil {
		return bm, rc
	}
	var bookmarks []models.Bookmark
	h.DB.Where("user_id = ?", me.ID).Find(&bookmarks)
	for _, b := range bookmarks {
		bm[b.ArticleID] = true
	}
	var reactions []models.Reaction
	h.DB.Where("user_id = ?", me.ID).Find(&reactions)
	for _, r := range reactions {
		rc[r.ArticleID] = true
	}
	return bm, rc
}

// GetFeed serves "for_you" (preference-curated on login), "following", "circles", or "explore"
func (h *ArticleHandler) GetFeed(c *gin.Context) {
	me := middleware.GetUser(c)
	tab := strings.ToLower(c.DefaultQuery("tab", "for_you"))
	topicSlug := strings.TrimSpace(c.Query("topic"))
	queryStr := strings.TrimSpace(c.Query("q"))

	var articles []models.Article
	q := h.DB.Preload("Author.Roles").Preload("Topics").Where("articles.status = ?", "published")

	if topicSlug != "" {
		q = q.Joins("JOIN article_topics at ON at.article_id = articles.id").
			Joins("JOIN topics t ON t.id = at.topic_id AND t.slug = ?", topicSlug)
	}
	if queryStr != "" {
		like := "%" + strings.ToLower(queryStr) + "%"
		q = q.Where("LOWER(articles.title) LIKE ? OR LOWER(articles.subtitle) LIKE ? OR LOWER(articles.excerpt) LIKE ?", like, like, like)
	}
	if strings.ToLower(c.Query("featured")) == "true" {
		q = q.Where("articles.is_featured = true")
	}

	if tab == "following" && me != nil {
		q = q.Joins("JOIN follows f ON f.following_id = articles.author_id AND f.follower_id = ?", me.ID)
	} else if tab == "circles" && me != nil {
		q = q.Joins("JOIN circle_members cm ON cm.circle_id = articles.circle_id AND cm.user_id = ?", me.ID)
	}

	q.Order("articles.is_featured DESC, articles.published_at DESC").Limit(50).Find(&articles)

	// Preference-weighted curation for authenticated users on the "for_you" tab
	if tab == "for_you" && me != nil && len(articles) > 1 {
		prefTopics := map[uuid.UUID]bool{}
		var uts []models.UserTopic
		h.DB.Where("user_id = ?", me.ID).Find(&uts)
		for _, ut := range uts {
			prefTopics[ut.TopicID] = true
		}

		followedAuthors := map[uuid.UUID]bool{}
		var follows []models.Follow
		h.DB.Where("follower_id = ?", me.ID).Find(&follows)
		for _, f := range follows {
			followedAuthors[f.FollowingID] = true
		}

		joinedCircles := map[uuid.UUID]bool{}
		var memberships []models.CircleMember
		h.DB.Where("user_id = ?", me.ID).Find(&memberships)
		for _, m := range memberships {
			joinedCircles[m.CircleID] = true
		}

		scoreOf := func(a models.Article) float64 {
			score := 0.0
			for _, t := range a.Topics {
				if prefTopics[t.ID] {
					score += 40.0
				}
			}
			if followedAuthors[a.AuthorID] {
				score += 35.0
			}
			if a.CircleID != nil && joinedCircles[*a.CircleID] {
				score += 25.0
			}
			if a.IsFeatured {
				score += 30.0
			}
			score += float64(a.ReactionsCount)*0.4 + float64(a.PDFDownloadsCount)*0.8
			if a.PublishedAt != nil {
				ageHours := time.Since(*a.PublishedAt).Hours()
				if ageHours < 168 {
					score += (168.0 - ageHours) * 0.15
				}
			}
			return score
		}

		sort.SliceStable(articles, func(i, j int) bool {
			return scoreOf(articles[i]) > scoreOf(articles[j])
		})
	}

	bm, rc := h.userArticleFlags(me)
	out := make([]ArticleCardDTO, 0, len(articles))
	for _, a := range articles {
		out = append(out, h.toDTO(a, me, false, bm, rc))
	}
	c.JSON(http.StatusOK, gin.H{"articles": out, "tab": tab})
}

func (h *ArticleHandler) GetBySlug(c *gin.Context) {
	me := middleware.GetUser(c)
	slug := c.Param("id")

	var article models.Article
	if err := h.DB.Preload("Author.Roles").Preload("Topics").Where("slug = ?", slug).First(&article).Error; err != nil {
		// Also allow lookup by UUID (handy for studio editing)
		if uid, parseErr := uuid.Parse(slug); parseErr == nil {
			if err2 := h.DB.Preload("Author.Roles").Preload("Topics").First(&article, "id = ?", uid).Error; err2 != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
				return
			}
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}
	}

	if article.Status != "published" {
		if me == nil || (me.ID != article.AuthorID && !middleware.HasRole(c, models.RoleAdmin)) {
			c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}
	} else {
		h.DB.Model(&models.Article{}).Where("id = ?", article.ID).UpdateColumn("views_count", gorm.Expr("views_count + 1"))
		article.ViewsCount++
	}

	var circle *models.Circle
	if article.CircleID != nil {
		var ci models.Circle
		if err := h.DB.Preload("Channels").First(&ci, "id = ?", *article.CircleID).Error; err == nil {
			circle = &ci
		}
	}

	isFollowingAuthor := false
	isCircleMember := false
	var highlights []models.Highlight
	if me != nil {
		var cnt int64
		h.DB.Model(&models.Follow{}).Where("follower_id = ? AND following_id = ?", me.ID, article.AuthorID).Count(&cnt)
		isFollowingAuthor = cnt > 0
		if article.CircleID != nil {
			var mcnt int64
			h.DB.Model(&models.CircleMember{}).Where("circle_id = ? AND user_id = ?", *article.CircleID, me.ID).Count(&mcnt)
			isCircleMember = mcnt > 0
		}
		h.DB.Where("article_id = ? AND (user_id = ? OR is_public = true)", article.ID, me.ID).
			Order("created_at DESC").Find(&highlights)
	} else {
		h.DB.Where("article_id = ? AND is_public = true", article.ID).Order("created_at DESC").Find(&highlights)
	}

	bm, rc := h.userArticleFlags(me)
	dto := h.toDTO(article, me, true, bm, rc)

	writerPlan := GetOrDefaultWriterPlan(h.DB, article.Author)
	var readerSub *models.WriterSubscription
	if me != nil {
		var sub models.WriterSubscription
		if err := h.DB.Where("writer_id = ? AND subscriber_id = ? AND status = ?", article.AuthorID, me.ID, "active").First(&sub).Error; err == nil {
			readerSub = &sub
		}
	}

	// Substack-style soft preview paywall for paid-audience stories
	if article.Audience == "paid" {
		hasAccess := false
		if me != nil {
			if me.ID == article.AuthorID || middleware.HasRole(c, models.RoleAdmin) {
				hasAccess = true
			} else if HasPaidSubscription(h.DB, me.ID, article.AuthorID) {
				hasAccess = true
			}
		}
		if !hasAccess {
			dto.IsPaywalled = true
			prevJSON, prevHTML := BuildPreviewContent(article.ContentJSON, article.ContentHTML)
			dto.ContentJSON = datatypes.JSON(prevJSON)
			dto.ContentHTML = prevHTML
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"article":             dto,
		"circle":              circle,
		"is_following_author": isFollowingAuthor,
		"is_circle_member":    isCircleMember,
		"highlights":          highlights,
		"writer_plan":         writerPlan,
		"reader_subscription": readerSub,
	})
}

type upsertArticleReq struct {
	Title             string          `json:"title"`
	Subtitle          string          `json:"subtitle"`
	Category          string          `json:"category"`
	CoverImageURL     string          `json:"cover_image_url"`
	ContentJSON       json.RawMessage `json:"content_json"`
	ContentHTML       string          `json:"content_html"`
	Excerpt           string          `json:"excerpt"`
	Status            string          `json:"status"` // draft | scheduled | published
	Audience          string          `json:"audience"`
	DefaultTemplateID *string         `json:"default_template_id"`
	CircleID          *string         `json:"circle_id"`
	TopicIDs          []string        `json:"topic_ids"`
	ScheduledAt       *time.Time      `json:"scheduled_at"`
	ShareToCircle     bool            `json:"share_to_circle"`
}

func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	me := middleware.GetUser(c)
	var req upsertArticleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article payload"})
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Untitled draft"
	}
	contentJSON := req.ContentJSON
	if len(contentJSON) == 0 {
		contentJSON = json.RawMessage(`{"type":"doc","content":[{"type":"paragraph"}]}`)
	}

	readMins, excerpt := EstimateReadingTimeAndExcerpt(contentJSON, req.Excerpt)

	baseSlug := Slugify(title)
	slug := baseSlug
	var exists int64
	h.DB.Model(&models.Article{}).Where("slug = ?", slug).Count(&exists)
	if exists > 0 {
		slug = fmt.Sprintf("%s-%s", baseSlug, uuid.NewString()[:6])
	}

	status := "draft"
	var pubAt *time.Time
	if req.Status == "published" {
		status = "published"
		now := time.Now()
		pubAt = &now
	} else if req.Status == "scheduled" && req.ScheduledAt != nil {
		status = "scheduled"
	}

	category := strings.ToUpper(strings.TrimSpace(req.Category))
	if category == "" {
		category = "ESSAY"
	}
	audience := strings.ToLower(strings.TrimSpace(req.Audience))
	if audience != "circle" && audience != "paid" {
		audience = "free"
	}

	art := models.Article{
		AuthorID:        me.ID,
		Slug:            slug,
		Title:           title,
		Subtitle:        strings.TrimSpace(req.Subtitle),
		Category:        category,
		CoverImageURL:   strings.TrimSpace(req.CoverImageURL),
		ContentJSON:     datatypes.JSON(contentJSON),
		ContentHTML:     req.ContentHTML,
		Excerpt:         excerpt,
		ReadingTimeMins: readMins,
		Status:          status,
		Audience:        audience,
		ScheduledAt:     req.ScheduledAt,
		PublishedAt:     pubAt,
	}
	if req.DefaultTemplateID != nil && *req.DefaultTemplateID != "" {
		if uid, err := uuid.Parse(*req.DefaultTemplateID); err == nil {
			art.DefaultTemplateID = &uid
		}
	}
	if req.CircleID != nil && *req.CircleID != "" {
		if uid, err := uuid.Parse(*req.CircleID); err == nil {
			art.CircleID = &uid
		}
	}

	if err := h.DB.Create(&art).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create article"})
		return
	}

	if len(req.TopicIDs) > 0 {
		var topics []models.Topic
		h.DB.Where("id IN ?", req.TopicIDs).Find(&topics)
		_ = h.DB.Model(&art).Association("Topics").Replace(topics)
	}

	// Optional: share directly to circle's first channel as a discussion thread when published
	if status == "published" && req.ShareToCircle && art.CircleID != nil {
		var ch models.Channel
		if err := h.DB.Where("circle_id = ?", *art.CircleID).Order("position ASC").First(&ch).Error; err == nil {
			h.DB.Create(&models.DiscussionThread{
				ChannelID:       ch.ID,
				AuthorID:        me.ID,
				LinkedArticleID: &art.ID,
				Title:           "New essay: " + art.Title,
				Body:            art.Excerpt,
			})
		}
	}

	h.DB.Preload("Author.Roles").Preload("Topics").First(&art, "id = ?", art.ID)
	bm, rc := h.userArticleFlags(me)
	c.JSON(http.StatusCreated, gin.H{"article": h.toDTO(art, me, true, bm, rc)})
}

func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	me := middleware.GetUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	var art models.Article
	if err := h.DB.First(&art, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
		return
	}
	if art.AuthorID != me.ID && !middleware.HasRole(c, models.RoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to edit this article"})
		return
	}

	var req upsertArticleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid update payload"})
		return
	}

	if strings.TrimSpace(req.Title) != "" {
		art.Title = strings.TrimSpace(req.Title)
	}
	art.Subtitle = strings.TrimSpace(req.Subtitle)
	if strings.TrimSpace(req.Category) != "" {
		art.Category = strings.ToUpper(strings.TrimSpace(req.Category))
	}
	art.CoverImageURL = strings.TrimSpace(req.CoverImageURL)
	if len(req.ContentJSON) > 0 {
		art.ContentJSON = datatypes.JSON(req.ContentJSON)
		mins, excerpt := EstimateReadingTimeAndExcerpt(req.ContentJSON, req.Excerpt)
		art.ReadingTimeMins = mins
		art.Excerpt = excerpt
	}
	if req.ContentHTML != "" {
		art.ContentHTML = req.ContentHTML
	}
	if req.Audience == "circle" || req.Audience == "free" || req.Audience == "paid" {
		art.Audience = req.Audience
	}
	if req.DefaultTemplateID != nil {
		if *req.DefaultTemplateID == "" {
			art.DefaultTemplateID = nil
		} else if uid, err := uuid.Parse(*req.DefaultTemplateID); err == nil {
			art.DefaultTemplateID = &uid
		}
	}
	if req.CircleID != nil {
		if *req.CircleID == "" {
			art.CircleID = nil
		} else if uid, err := uuid.Parse(*req.CircleID); err == nil {
			art.CircleID = &uid
		}
	}
	wasPublished := art.Status == "published"
	if req.Status == "published" {
		art.Status = "published"
		if art.PublishedAt == nil {
			now := time.Now()
			art.PublishedAt = &now
		}
	} else if req.Status == "scheduled" && req.ScheduledAt != nil {
		art.Status = "scheduled"
		art.ScheduledAt = req.ScheduledAt
	} else if req.Status == "draft" {
		art.Status = "draft"
	}

	if err := h.DB.Save(&art).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update article"})
		return
	}
	if req.TopicIDs != nil {
		var topics []models.Topic
		if len(req.TopicIDs) > 0 {
			h.DB.Where("id IN ?", req.TopicIDs).Find(&topics)
		}
		_ = h.DB.Model(&art).Association("Topics").Replace(topics)
	}
	if !wasPublished && art.Status == "published" && req.ShareToCircle && art.CircleID != nil {
		var ch models.Channel
		if err := h.DB.Where("circle_id = ?", *art.CircleID).Order("position ASC").First(&ch).Error; err == nil {
			h.DB.Create(&models.DiscussionThread{
				ChannelID:       ch.ID,
				AuthorID:        me.ID,
				LinkedArticleID: &art.ID,
				Title:           "New essay: " + art.Title,
				Body:            art.Excerpt,
			})
		}
	}

	h.DB.Preload("Author.Roles").Preload("Topics").First(&art, "id = ?", art.ID)
	bm, rc := h.userArticleFlags(me)
	c.JSON(http.StatusOK, gin.H{"article": h.toDTO(art, me, true, bm, rc)})
}

// UpdateAudience lets a writer (or admin) toggle any post's paywall status in one click: free | paid | circle.
func (h *ArticleHandler) UpdateAudience(c *gin.Context) {
	me := middleware.GetUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	var art models.Article
	if err := h.DB.First(&art, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
		return
	}
	if art.AuthorID != me.ID && !middleware.HasRole(c, models.RoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to update this post's paywall"})
		return
	}
	var req struct {
		Audience string `json:"audience" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "audience is required (free, paid, or circle)"})
		return
	}
	aud := strings.ToLower(strings.TrimSpace(req.Audience))
	if aud != "free" && aud != "paid" && aud != "circle" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "audience must be free, paid, or circle"})
		return
	}

	if err := h.DB.Model(&art).Update("audience", aud).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update paywall status"})
		return
	}
	art.Audience = aud

	// Auto-enable the author's subscription plan if they put a post behind the paywall for the first time
	if aud == "paid" {
		var plan models.WriterSubscriptionPlan
		if err := h.DB.Where("writer_id = ?", art.AuthorID).First(&plan).Error; err != nil {
			var author models.User
			h.DB.First(&author, "id = ?", art.AuthorID)
			plan = GetOrDefaultWriterPlan(h.DB, author)
			plan.Enabled = true
			h.DB.Create(&plan)
		} else if !plan.Enabled {
			h.DB.Model(&plan).Update("enabled", true)
		}
	}

	h.DB.Preload("Author.Roles").Preload("Topics").First(&art, "id = ?", art.ID)
	bm, rc := h.userArticleFlags(me)
	c.JSON(http.StatusOK, gin.H{"article": h.toDTO(art, me, false, bm, rc)})
}

func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	me := middleware.GetUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	var art models.Article
	if err := h.DB.First(&art, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
		return
	}
	if art.AuthorID != me.ID && !middleware.HasRole(c, models.RoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	h.DB.Delete(&art)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *ArticleHandler) ToggleReaction(c *gin.Context) {
	me := middleware.GetUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	var existing models.Reaction
	if err := h.DB.Where("user_id = ? AND article_id = ?", me.ID, id).First(&existing).Error; err == nil {
		h.DB.Delete(&existing)
		h.DB.Model(&models.Article{}).Where("id = ?", id).UpdateColumn("reactions_count", gorm.Expr("GREATEST(reactions_count - 1, 0)"))
		c.JSON(http.StatusOK, gin.H{"reacted": false})
		return
	}
	h.DB.Create(&models.Reaction{UserID: me.ID, ArticleID: id})
	h.DB.Model(&models.Article{}).Where("id = ?", id).UpdateColumn("reactions_count", gorm.Expr("reactions_count + 1"))
	c.JSON(http.StatusOK, gin.H{"reacted": true})
}

func (h *ArticleHandler) ToggleBookmark(c *gin.Context) {
	me := middleware.GetUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	var existing models.Bookmark
	if err := h.DB.Where("user_id = ? AND article_id = ?", me.ID, id).First(&existing).Error; err == nil {
		h.DB.Delete(&existing)
		c.JSON(http.StatusOK, gin.H{"bookmarked": false})
		return
	}
	h.DB.Create(&models.Bookmark{UserID: me.ID, ArticleID: id})
	c.JSON(http.StatusOK, gin.H{"bookmarked": true})
}

func (h *ArticleHandler) ListMyBookmarks(c *gin.Context) {
	me := middleware.GetUser(c)
	var bms []models.Bookmark
	h.DB.Preload("Article.Author.Roles").Preload("Article.Topics").
		Where("user_id = ?", me.ID).Order("created_at DESC").Find(&bms)

	bmMap, rcMap := h.userArticleFlags(me)
	out := make([]ArticleCardDTO, 0, len(bms))
	for _, b := range bms {
		if b.Article.ID != uuid.Nil {
			out = append(out, h.toDTO(b.Article, me, true, bmMap, rcMap))
		}
	}
	c.JSON(http.StatusOK, gin.H{"articles": out})
}

func (h *ArticleHandler) CreateHighlight(c *gin.Context) {
	me := middleware.GetUser(c)
	artID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	var req struct {
		SelectedText string `json:"selected_text" binding:"required,min=3,max=1200"`
		Note         string `json:"note"`
		Color        string `json:"color"`
		IsPublic     bool   `json:"is_public"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "highlight text is required"})
		return
	}
	hl := models.Highlight{
		UserID:       me.ID,
		ArticleID:    artID,
		SelectedText: strings.TrimSpace(req.SelectedText),
		Note:         strings.TrimSpace(req.Note),
		Color:        defaultOr(req.Color, "clay"),
		IsPublic:     req.IsPublic,
	}
	h.DB.Create(&hl)
	c.JSON(http.StatusCreated, gin.H{"highlight": hl})
}

func (h *ArticleHandler) DeleteHighlight(c *gin.Context) {
	me := middleware.GetUser(c)
	hid, err := uuid.Parse(c.Param("hid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid highlight id"})
		return
	}
	h.DB.Where("id = ? AND user_id = ?", hid, me.ID).Delete(&models.Highlight{})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func defaultOr(v, fb string) string {
	if strings.TrimSpace(v) == "" {
		return fb
	}
	return strings.TrimSpace(v)
}
