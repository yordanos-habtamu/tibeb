package handlers

import (
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/storage"
	"gorm.io/gorm"
)

type MediaHandler struct {
	Storage *storage.Service
	Cfg     *config.Config
}

func (h *MediaHandler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing file upload"})
		return
	}
	defer file.Close()

	if header.Size > 8<<20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image must be 8MB or smaller"})
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, 8<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read file"})
		return
	}
	contentType := http.DetectContentType(data)
	url, err := h.Storage.UploadImage(c.Request.Context(), data, contentType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.HasPrefix(url, "/uploads/") {
		url = h.Cfg.BackendURL + url
	}
	c.JSON(http.StatusCreated, gin.H{"url": url, "content_type": contentType, "size": len(data)})
}

func (h *MediaHandler) Presign(c *gin.Context) {
	var req struct {
		ContentType string `json:"content_type" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content_type required"})
		return
	}
	uploadURL, publicURL, key, err := h.Storage.PresignPutURL(c.Request.Context(), req.ContentType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"upload_url": uploadURL,
		"public_url": publicURL,
		"key":        key,
		"mode":       map[bool]string{true: "r2_presigned", false: "multipart_direct"}[h.Cfg.HasR2()],
	})
}

type AdminHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func (h *AdminHandler) Stats(c *gin.Context) {
	var users, articles, circles, threads, exports, templates int64
	h.DB.Model(&models.User{}).Count(&users)
	h.DB.Model(&models.Article{}).Count(&articles)
	h.DB.Model(&models.Circle{}).Count(&circles)
	h.DB.Model(&models.DiscussionThread{}).Count(&threads)
	h.DB.Model(&models.NewsletterExport{}).Count(&exports)
	h.DB.Model(&models.PDFTemplate{}).Count(&templates)

	c.JSON(http.StatusOK, gin.H{
		"stats": gin.H{
			"users":     users,
			"articles":  articles,
			"circles":   circles,
			"threads":   threads,
			"exports":   exports,
			"templates": templates,
		},
	})
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	var users []models.User
	h.DB.Preload("Roles").Order("created_at DESC").Limit(100).Find(&users)
	out := make([]UserDTO, 0, len(users))
	for i := range users {
		out = append(out, ToUserDTO(h.Cfg, &users[i], true))
	}
	c.JSON(http.StatusOK, gin.H{"users": out})
}

func (h *AdminHandler) UpdateUserRoles(c *gin.Context) {
	uid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	var req struct {
		Roles []string `json:"roles" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "roles required"})
		return
	}
	roleSet := map[string]bool{models.RoleReader: true}
	for _, r := range req.Roles {
		r = strings.ToLower(strings.TrimSpace(r))
		if r == models.RoleReader || r == models.RoleWriter || r == models.RoleCurator {
			roleSet[r] = true
		}
	}
	h.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("user_id = ?", uid).Delete(&models.UserRole{})
		for r := range roleSet {
			tx.Create(&models.UserRole{UserID: uid, Role: r})
		}
		return nil
	})
	var user models.User
	h.DB.Preload("Roles").First(&user, "id = ?", uid)
	c.JSON(http.StatusOK, gin.H{"user": ToUserDTO(h.Cfg, &user, true)})
}

func (h *AdminHandler) DeleteArticle(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	h.DB.Delete(&models.Article{}, "id = ?", id)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) DeleteThread(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	h.DB.Delete(&models.DiscussionThread{}, "id = ?", id)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
