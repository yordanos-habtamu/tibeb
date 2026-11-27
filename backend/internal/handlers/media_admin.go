package handlers

import (
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/storage"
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
