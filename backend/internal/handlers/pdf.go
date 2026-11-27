package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/pdf"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type PDFHandler struct {
	DB       *gorm.DB
	Cfg      *config.Config
	Renderer *pdf.Renderer
}

func (h *PDFHandler) ListTemplates(c *gin.Context) {
	me := middleware.GetUser(c)
	var templates []models.PDFTemplate
	if me != nil {
		h.DB.Preload("Owner").
			Where("is_system_preset = true OR owner_id = ? OR is_public = true", me.ID).
			Order("is_system_preset DESC, created_at ASC").Find(&templates)
	} else {
		h.DB.Preload("Owner").
			Where("is_system_preset = true OR is_public = true").
			Order("is_system_preset DESC, created_at ASC").Find(&templates)
	}
	c.JSON(http.StatusOK, gin.H{"templates": templates})
}

type templateUpsertReq struct {
	Name        string             `json:"name" binding:"required,min=2,max=100"`
	Description string             `json:"description"`
	IsPublic    bool               `json:"is_public"`
	Config      pdf.TemplateConfig `json:"config"`
}

func (h *PDFHandler) CreateTemplate(c *gin.Context) {
	me := middleware.GetUser(c)
	var req templateUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "template name and config are required"})
		return
	}
	cleanCfg := pdf.SanitizeConfig(req.Config)
	cfgBytes, _ := json.Marshal(cleanCfg)

	tpl := models.PDFTemplate{
		OwnerID:        &me.ID,
		Name:           strings.TrimSpace(req.Name),
		Slug:           Slugify(req.Name) + "-" + uuid.NewString()[:5],
		Description:    strings.TrimSpace(req.Description),
		IsSystemPreset: false,
		IsPublic:       req.IsPublic,
		ConfigJSON:     datatypes.JSON(cfgBytes),
	}
	if err := h.DB.Create(&tpl).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save template"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"template": tpl})
}

func (h *PDFHandler) UpdateTemplate(c *gin.Context) {
	me := middleware.GetUser(c)
	tid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template id"})
		return
	}
	var tpl models.PDFTemplate
	if err := h.DB.First(&tpl, "id = ?", tid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
		return
	}
	if tpl.IsSystemPreset || tpl.OwnerID == nil || (*tpl.OwnerID != me.ID && !middleware.HasRole(c, models.RoleAdmin)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "cannot modify this template; clone it instead"})
		return
	}
	var req templateUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template payload"})
		return
	}
	cleanCfg := pdf.SanitizeConfig(req.Config)
	cfgBytes, _ := json.Marshal(cleanCfg)

	tpl.Name = strings.TrimSpace(req.Name)
	tpl.Description = strings.TrimSpace(req.Description)
	tpl.IsPublic = req.IsPublic
	tpl.ConfigJSON = datatypes.JSON(cfgBytes)
	h.DB.Save(&tpl)
	c.JSON(http.StatusOK, gin.H{"template": tpl})
}

func (h *PDFHandler) CloneTemplate(c *gin.Context) {
	me := middleware.GetUser(c)
	tid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template id"})
		return
	}
	var src models.PDFTemplate
	if err := h.DB.First(&src, "id = ?", tid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
		return
	}
	cloned := models.PDFTemplate{
		OwnerID:        &me.ID,
		Name:           src.Name + " (Custom)",
		Slug:           Slugify(src.Name) + "-" + uuid.NewString()[:5],
		Description:    src.Description,
		IsSystemPreset: false,
		IsPublic:       false,
		ConfigJSON:     src.ConfigJSON,
	}
	h.DB.Create(&cloned)
	c.JSON(http.StatusCreated, gin.H{"template": cloned})
}

func (h *PDFHandler) DeleteTemplate(c *gin.Context) {
	me := middleware.GetUser(c)
	tid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template id"})
		return
	}
	var tpl models.PDFTemplate
	if err := h.DB.First(&tpl, "id = ?", tid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
		return
	}
	if tpl.IsSystemPreset || tpl.OwnerID == nil || (*tpl.OwnerID != me.ID && !middleware.HasRole(c, models.RoleAdmin)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	h.DB.Delete(&tpl)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// PreviewTemplate generates an instant live test PDF from an unsaved TemplateConfig (for PDF Template Studio)
func (h *PDFHandler) PreviewTemplate(c *gin.Context) {
	var req struct {
		Config pdf.TemplateConfig `json:"config"`
		Title  string             `json:"title"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid preview config"})
		return
	}
	cfg := pdf.SanitizeConfig(req.Config)

	sampleDoc, _ := json.Marshal(map[string]interface{}{
		"type": "doc",
		"content": []map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Three rounds, no shortcuts. The beans are washed, roasted, ground and brewed in front of you, and nobody is allowed to hurry the jebena."}}},
			{"type": "heading", "attrs": map[string]interface{}{"level": 2}, "content": []map[string]interface{}{{"type": "text", "text": "A page designed to be kept"}}},
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "This live test PDF reflects your exact margins, column count, typography, accent colour, woven Tibeb border band, and QR link settings. Save this template once and apply it to any single essay or bundled digital newsletter."}}},
			{"type": "blockquote", "content": []map[string]interface{}{{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Write it well. Gather around it."}}}}},
		},
	})
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "What the coffee ceremony taught me about slow writing"
	}

	pdfBytes, err := h.Renderer.Render(pdf.RenderRequest{
		IssueTitle:  title,
		Config:      cfg,
		FrontendURL: h.Cfg.FrontendURL,
		Articles: []pdf.RenderArticle{
			{
				Title:           title,
				Subtitle:        "Live test edition generated from your Tibeb PDF Template Studio.",
				Category:        "ESSAY",
				AuthorName:      "Hanna B.",
				PublishedAt:     time.Now(),
				ReadingTimeMins: 7,
				ContentJSON:     sampleDoc,
				ArticleURL:      h.Cfg.FrontendURL + "/articles/what-the-coffee-ceremony-taught-me-about-slow-writing",
			},
		},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to render test PDF: " + err.Error()})
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", `attachment; filename="tibeb-template-preview.pdf"`)
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

type exportNewsletterReq struct {
	Title           string              `json:"title"`
	IssueNote       string              `json:"issue_note"`
	ArticleIDs      []string            `json:"article_ids" binding:"required,min=1,max=25"`
	TemplateID      *string             `json:"template_id"`
	ConfigOverrides *pdf.TemplateConfig `json:"config_overrides"`
	IncludeCover    *bool               `json:"include_cover"`
}

// ExportNewsletter generates and streams a real PDF (single article OR multi-article custom digest)
// and records the export in newsletter_exports if the user is authenticated.
func (h *PDFHandler) ExportNewsletter(c *gin.Context) {
	me := middleware.GetUser(c)
	var req exportNewsletterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "select at least one article to export"})
		return
	}

	// Resolve template config
	cfg := pdf.DefaultManuscriptConfig()
	tplName := "Manuscript"
	var tplUUID *uuid.UUID

	if req.TemplateID != nil && *req.TemplateID != "" {
		if uid, err := uuid.Parse(*req.TemplateID); err == nil {
			var tpl models.PDFTemplate
			if err := h.DB.First(&tpl, "id = ?", uid).Error; err == nil {
				var parsed pdf.TemplateConfig
				if err := json.Unmarshal(tpl.ConfigJSON, &parsed); err == nil {
					cfg = pdf.SanitizeConfig(parsed)
					tplName = tpl.Name
					tplUUID = &tpl.ID
					h.DB.Model(&models.PDFTemplate{}).Where("id = ?", tpl.ID).UpdateColumn("usage_count", gorm.Expr("usage_count + 1"))
				}
			}
		}
	}
	if req.ConfigOverrides != nil {
		cfg = pdf.SanitizeConfig(*req.ConfigOverrides)
	}
	if req.IncludeCover != nil {
		cfg.CoverPage = *req.IncludeCover
	}

	// Fetch articles preserving requested order
	ids := make([]uuid.UUID, 0, len(req.ArticleIDs))
	for _, s := range req.ArticleIDs {
		if uid, err := uuid.Parse(s); err == nil {
			ids = append(ids, uid)
		}
	}
	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no valid article IDs provided"})
		return
	}

	var found []models.Article
	h.DB.Preload("Author").Where("id IN ?", ids).Find(&found)
	byID := map[uuid.UUID]models.Article{}
	for _, a := range found {
		byID[a.ID] = a
	}

	renderArticles := make([]pdf.RenderArticle, 0, len(ids))
	for _, id := range ids {
		art, ok := byID[id]
		if !ok {
			continue
		}
		if art.Audience == "paid" {
			allowed := false
			if me != nil {
				if me.ID == art.AuthorID || middleware.HasRole(c, models.RoleAdmin) || HasPaidSubscription(h.DB, me.ID, art.AuthorID) {
					allowed = true
				}
			}
			if !allowed {
				c.JSON(http.StatusPaymentRequired, gin.H{
					"error": fmt.Sprintf("'%s' is a paid subscriber essay. Subscribe to %s to export it as PDF.", art.Title, art.Author.DisplayName),
				})
				return
			}
		}
		var hls []models.Highlight
		if me != nil && cfg.IncludeHighlights {
			h.DB.Where("article_id = ? AND user_id = ?", art.ID, me.ID).Order("created_at ASC").Find(&hls)
		}
		pub := art.CreatedAt
		if art.PublishedAt != nil {
			pub = *art.PublishedAt
		}
		renderArticles = append(renderArticles, pdf.RenderArticle{
			Title:           art.Title,
			Subtitle:        art.Subtitle,
			Category:        art.Category,
			AuthorName:      art.Author.DisplayName,
			PublishedAt:     pub,
			ReadingTimeMins: art.ReadingTimeMins,
			CoverImageURL:   art.CoverImageURL,
			ContentJSON:     art.ContentJSON,
			ArticleURL:      fmt.Sprintf("%s/articles/%s", h.Cfg.FrontendURL, art.Slug),
			Highlights:      hls,
		})
		h.DB.Model(&models.Article{}).Where("id = ?", art.ID).UpdateColumn("pdf_downloads_count", gorm.Expr("pdf_downloads_count + 1"))
	}
	if len(renderArticles) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "requested articles were not found"})
		return
	}

	issueTitle := strings.TrimSpace(req.Title)
	if issueTitle == "" {
		if len(renderArticles) == 1 {
			issueTitle = renderArticles[0].Title
		} else {
			issueTitle = fmt.Sprintf("Tibeb Digest · %s", time.Now().Format("Jan 2, 2006"))
		}
	}

	pdfBytes, err := h.Renderer.Render(pdf.RenderRequest{
		IssueTitle:  issueTitle,
		IssueNote:   strings.TrimSpace(req.IssueNote),
		Config:      cfg,
		Articles:    renderArticles,
		FrontendURL: h.Cfg.FrontendURL,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "PDF generation failed: " + err.Error()})
		return
	}

	// Record export history for signed-in users
	if me != nil {
		artIDsJSON, _ := json.Marshal(req.ArticleIDs)
		cfgSnap, _ := json.Marshal(cfg)
		h.DB.Create(&models.NewsletterExport{
			UserID:           me.ID,
			TemplateID:       tplUUID,
			TemplateName:     tplName,
			Title:            issueTitle,
			ArticleIDsJSON:   datatypes.JSON(artIDsJSON),
			TemplateSnapshot: datatypes.JSON(cfgSnap),
			FileSizeBytes:    len(pdfBytes),
		})
	}

	filename := Slugify(issueTitle) + ".pdf"
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *PDFHandler) ListHistory(c *gin.Context) {
	me := middleware.GetUser(c)
	var exports []models.NewsletterExport
	h.DB.Where("user_id = ?", me.ID).Order("created_at DESC").Limit(30).Find(&exports)
	c.JSON(http.StatusOK, gin.H{"exports": exports})
}

func (h *PDFHandler) RedownloadExport(c *gin.Context) {
	me := middleware.GetUser(c)
	eid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid export id"})
		return
	}
	var exp models.NewsletterExport
	if err := h.DB.Where("id = ? AND user_id = ?", eid, me.ID).First(&exp).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "export not found"})
		return
	}
	var artIDs []string
	_ = json.Unmarshal(exp.ArticleIDsJSON, &artIDs)
	var cfg pdf.TemplateConfig
	_ = json.Unmarshal(exp.TemplateSnapshot, &cfg)

	ids := make([]uuid.UUID, 0, len(artIDs))
	for _, s := range artIDs {
		if uid, err := uuid.Parse(s); err == nil {
			ids = append(ids, uid)
		}
	}
	var found []models.Article
	h.DB.Preload("Author").Where("id IN ?", ids).Find(&found)
	byID := map[uuid.UUID]models.Article{}
	for _, a := range found {
		byID[a.ID] = a
	}
	renderArticles := make([]pdf.RenderArticle, 0, len(ids))
	for _, id := range ids {
		art, ok := byID[id]
		if !ok {
			continue
		}
		pub := art.CreatedAt
		if art.PublishedAt != nil {
			pub = *art.PublishedAt
		}
		renderArticles = append(renderArticles, pdf.RenderArticle{
			Title:           art.Title,
			Subtitle:        art.Subtitle,
			Category:        art.Category,
			AuthorName:      art.Author.DisplayName,
			PublishedAt:     pub,
			ReadingTimeMins: art.ReadingTimeMins,
			CoverImageURL:   art.CoverImageURL,
			ContentJSON:     art.ContentJSON,
			ArticleURL:      fmt.Sprintf("%s/articles/%s", h.Cfg.FrontendURL, art.Slug),
		})
	}
	pdfBytes, err := h.Renderer.Render(pdf.RenderRequest{
		IssueTitle:  exp.Title,
		Config:      pdf.SanitizeConfig(cfg),
		Articles:    renderArticles,
		FrontendURL: h.Cfg.FrontendURL,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to regenerate PDF"})
		return
	}
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.pdf"`, Slugify(exp.Title)))
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
