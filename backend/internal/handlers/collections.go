package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"gorm.io/gorm"
)

type CollectionHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func (h *CollectionHandler) ListCollections(c *gin.Context) {
	me := middleware.GetUser(c)
	mineOnly := c.Query("mine") == "true"

	var cols []models.CuratedCollection
	q := h.DB.Preload("Curator.Roles").Preload("Items", func(db *gorm.DB) *gorm.DB {
		return db.Order("position ASC")
	}).Preload("Items.Article.Author.Roles")

	if mineOnly && me != nil {
		q = q.Where("curator_id = ?", me.ID)
	} else {
		q = q.Where("is_public = true")
	}
	q.Order("created_at DESC").Find(&cols)

	out := make([]gin.H, 0, len(cols))
	for _, col := range cols {
		items := make([]gin.H, 0, len(col.Items))
		for _, it := range col.Items {
			items = append(items, gin.H{
				"article_id":   it.ArticleID,
				"position":     it.Position,
				"curator_note": it.CuratorNote,
				"article": gin.H{
					"id":                it.Article.ID,
					"slug":              it.Article.Slug,
					"title":             it.Article.Title,
					"excerpt":           it.Article.Excerpt,
					"category":          it.Article.Category,
					"reading_time_mins": it.Article.ReadingTimeMins,
					"author":            ToUserDTO(h.Cfg, &it.Article.Author, false),
				},
			})
		}
		out = append(out, gin.H{
			"id":          col.ID,
			"slug":        col.Slug,
			"title":       col.Title,
			"description": col.Description,
			"is_public":   col.IsPublic,
			"created_at":  col.CreatedAt,
			"curator":     ToUserDTO(h.Cfg, &col.Curator, false),
			"items":       items,
		})
	}
	c.JSON(http.StatusOK, gin.H{"collections": out})
}

func (h *CollectionHandler) CreateCollection(c *gin.Context) {
	me := middleware.GetUser(c)
	var req struct {
		Title       string   `json:"title" binding:"required,min=2,max=160"`
		Description string   `json:"description"`
		IsPublic    *bool    `json:"is_public"`
		ArticleIDs  []string `json:"article_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "collection title is required"})
		return
	}
	slug := Slugify(req.Title)
	var cnt int64
	h.DB.Model(&models.CuratedCollection{}).Where("slug = ?", slug).Count(&cnt)
	if cnt > 0 {
		slug = fmt.Sprintf("%s-%s", slug, uuid.NewString()[:5])
	}
	isPub := true
	if req.IsPublic != nil {
		isPub = *req.IsPublic
	}
	col := models.CuratedCollection{
		CuratorID:   me.ID,
		Slug:        slug,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		IsPublic:    isPub,
	}
	if err := h.DB.Create(&col).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create collection"})
		return
	}
	for idx, aid := range req.ArticleIDs {
		if uid, err := uuid.Parse(aid); err == nil {
			h.DB.FirstOrCreate(&models.CollectionItem{
				CollectionID: col.ID,
				ArticleID:    uid,
				Position:     idx,
			})
		}
	}
	c.JSON(http.StatusCreated, gin.H{"collection": col})
}

func (h *CollectionHandler) AddItem(c *gin.Context) {
	me := middleware.GetUser(c)
	cid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid collection id"})
		return
	}
	var col models.CuratedCollection
	if err := h.DB.First(&col, "id = ?", cid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "collection not found"})
		return
	}
	if col.CuratorID != me.ID && !middleware.HasRole(c, models.RoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	var req struct {
		ArticleID   string `json:"article_id" binding:"required"`
		CuratorNote string `json:"curator_note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "article_id required"})
		return
	}
	aid, err := uuid.Parse(req.ArticleID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article_id"})
		return
	}
	var count int64
	h.DB.Model(&models.CollectionItem{}).Where("collection_id = ?", col.ID).Count(&count)
	item := models.CollectionItem{
		CollectionID: col.ID,
		ArticleID:    aid,
		Position:     int(count),
		CuratorNote:  strings.TrimSpace(req.CuratorNote),
	}
	h.DB.Save(&item)
	c.JSON(http.StatusCreated, gin.H{"item": item})
}

func (h *CollectionHandler) RemoveItem(c *gin.Context) {
	me := middleware.GetUser(c)
	cid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid collection id"})
		return
	}
	var col models.CuratedCollection
	if err := h.DB.First(&col, "id = ?", cid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "collection not found"})
		return
	}
	if col.CuratorID != me.ID && !middleware.HasRole(c, models.RoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	aid, err := uuid.Parse(c.Param("articleId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	h.DB.Where("collection_id = ? AND article_id = ?", cid, aid).Delete(&models.CollectionItem{})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *CollectionHandler) DeleteCollection(c *gin.Context) {
	me := middleware.GetUser(c)
	cid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid collection id"})
		return
	}
	var col models.CuratedCollection
	if err := h.DB.First(&col, "id = ?", cid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "collection not found"})
		return
	}
	if col.CuratorID != me.ID && !middleware.HasRole(c, models.RoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	h.DB.Delete(&col)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
