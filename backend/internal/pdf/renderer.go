package pdf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/skip2/go-qrcode"
	"github.com/tibeb/backend/assets"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/storage"
)

type TemplateConfig struct {
	HeadingFont       string  `json:"heading_font"`       // Fraunces | EditorialSerif | CleanSans
	BodyFont          string  `json:"body_font"`          // EditorialSerif | CleanSans | ClassicSerif
	BodySize          float64 `json:"body_size"`          // 9..14 pt
	LineHeight        float64 `json:"line_height"`        // 1.3..1.9
	AccentColor       string  `json:"accent_color"`       // hex e.g. #B55029
	BackgroundColor   string  `json:"background_color"`   // hex e.g. #FFFFFF or #FAF6EE
	InkColor          string  `json:"ink_color"`          // hex e.g. #1E1914
	PageSize          string  `json:"page_size"`          // A4 | Letter | A5
	Columns           int     `json:"columns"`            // 1 | 2
	MarginMM          float64 `json:"margin_mm"`          // 14..32
	CoverPage         bool    `json:"cover_page"`         // full cover page
	TibebBorderBand   bool    `json:"tibeb_border_band"`  // woven diamond band at top
	PageNumbers       bool    `json:"page_numbers"`       // footer "Tibeb · page N"
	QRLink            bool    `json:"qr_link"`            // QR code linking back to post
	IncludeImages     bool    `json:"include_images"`     // render inline/cover images
	IncludeHighlights bool    `json:"include_highlights"` // append reader highlights
	IncludeTOC        bool    `json:"include_toc"`        // table of contents for multi-article digests
	MastheadTitle     string  `json:"masthead_title"`     // custom masthead e.g. "Tibeb Edition"
	FooterLabel       string  `json:"footer_label"`       // custom footer label e.g. "Tibeb"
}

var hexColorRe = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func DefaultManuscriptConfig() TemplateConfig {
	return TemplateConfig{
		HeadingFont:       "Fraunces",
		BodyFont:          "EditorialSerif",
		BodySize:          11,
		LineHeight:        1.55,
		AccentColor:       "#B55029",
		BackgroundColor:   "#FFFFFF",
		InkColor:          "#1E1914",
		PageSize:          "A4",
		Columns:           1,
		MarginMM:          22,
		CoverPage:         true,
		TibebBorderBand:   true,
		PageNumbers:       true,
		QRLink:            true,
		IncludeImages:     true,
		IncludeHighlights: true,
		IncludeTOC:        true,
		MastheadTitle:     "Tibeb · Digital Edition",
		FooterLabel:       "Tibeb",
	}
}

func DefaultZineConfig() TemplateConfig {
	return TemplateConfig{
		HeadingFont:       "Fraunces",
		BodyFont:          "CleanSans",
		BodySize:          10,
		LineHeight:        1.48,
		AccentColor:       "#252E5B",
		BackgroundColor:   "#FAF6EE",
		InkColor:          "#1E1914",
		PageSize:          "A5",
		Columns:           1,
		MarginMM:          16,
		CoverPage:         true,
		TibebBorderBand:   true,
		PageNumbers:       true,
		QRLink:            true,
		IncludeImages:     true,
		IncludeHighlights: true,
		IncludeTOC:        true,
		MastheadTitle:     "Tibeb Zine",
		FooterLabel:       "Tibeb Zine",
	}
}

func DefaultPlainLetterConfig() TemplateConfig {
	return TemplateConfig{
		HeadingFont:       "EditorialSerif",
		BodyFont:          "EditorialSerif",
		BodySize:          11,
		LineHeight:        1.6,
		AccentColor:       "#1E1914",
		BackgroundColor:   "#FFFFFF",
		InkColor:          "#1E1914",
		PageSize:          "Letter",
		Columns:           1,
		MarginMM:          25,
		CoverPage:         false,
		TibebBorderBand:   false,
		PageNumbers:       true,
		QRLink:            false,
		IncludeImages:     true,
		IncludeHighlights: false,
		IncludeTOC:        false,
		MastheadTitle:     "Tibeb Letter",
		FooterLabel:       "Tibeb",
	}
}

// Sanitize enforces strict SSTI-safe allowlists and bounds on user-created PDF templates.
func SanitizeConfig(in TemplateConfig) TemplateConfig {
	out := DefaultManuscriptConfig()

	switch in.HeadingFont {
	case "Fraunces", "EditorialSerif", "CleanSans", "ClassicSerif":
		out.HeadingFont = in.HeadingFont
	}
	switch in.BodyFont {
	case "EditorialSerif", "CleanSans", "ClassicSerif":
		out.BodyFont = in.BodyFont
	}
	if in.BodySize >= 9 && in.BodySize <= 14 {
		out.BodySize = in.BodySize
	}
	if in.LineHeight >= 1.25 && in.LineHeight <= 2.0 {
		out.LineHeight = in.LineHeight
	}
	if hexColorRe.MatchString(in.AccentColor) {
		out.AccentColor = strings.ToUpper(in.AccentColor)
	}
	if hexColorRe.MatchString(in.BackgroundColor) {
		out.BackgroundColor = strings.ToUpper(in.BackgroundColor)
	}
	if hexColorRe.MatchString(in.InkColor) {
		out.InkColor = strings.ToUpper(in.InkColor)
	}
	switch in.PageSize {
	case "A4", "Letter", "A5":
		out.PageSize = in.PageSize
	}
	if in.Columns == 2 {
		out.Columns = 2
	} else {
		out.Columns = 1
	}
	if in.MarginMM >= 12 && in.MarginMM <= 34 {
		out.MarginMM = in.MarginMM
	}
	out.CoverPage = in.CoverPage
	out.TibebBorderBand = in.TibebBorderBand
	out.PageNumbers = in.PageNumbers
	out.QRLink = in.QRLink
	out.IncludeImages = in.IncludeImages
	out.IncludeHighlights = in.IncludeHighlights
	out.IncludeTOC = in.IncludeTOC

	masthead := strings.TrimSpace(in.MastheadTitle)
	if len(masthead) > 64 {
		masthead = masthead[:64]
	}
	if masthead != "" {
		out.MastheadTitle = masthead
	}
	footer := strings.TrimSpace(in.FooterLabel)
	if len(footer) > 40 {
		footer = footer[:40]
	}
	if footer != "" {
		out.FooterLabel = footer
	}
	return out
}

type RenderArticle struct {
	Title           string
	Subtitle        string
	Category        string
	AuthorName      string
	PublishedAt     time.Time
	ReadingTimeMins int
	CoverImageURL   string
	ContentJSON     []byte
	ArticleURL      string
	Highlights      []models.Highlight
}

type RenderRequest struct {
	IssueTitle  string
	IssueNote   string
	Config      TemplateConfig
	Articles    []RenderArticle
	FrontendURL string
}

type Renderer struct {
	storage *storage.Service
}

func NewRenderer(st *storage.Service) *Renderer {
	return &Renderer{storage: st}
}

// TipTap ProseMirror JSON node structure
type tipTapNode struct {
	Type    string                 `json:"type"`
	Attrs   map[string]interface{} `json:"attrs"`
	Text    string                 `json:"text"`
	Marks   []tipTapMark           `json:"marks"`
	Content []tipTapNode           `json:"content"`
}

type tipTapMark struct {
	Type  string                 `json:"type"`
	Attrs map[string]interface{} `json:"attrs"`
}

func (r *Renderer) Render(req RenderRequest) ([]byte, error) {
	cfg := SanitizeConfig(req.Config)

	pageSize := "A4"
	switch cfg.PageSize {
	case "Letter":
		pageSize = "Letter"
	case "A5":
		pageSize = "A5"
	}

	pdf := fpdf.New("P", "mm", pageSize, "")
	pdf.SetCreator("Tibeb Digital Press", true)
	pdf.SetTitle(req.IssueTitle, true)
	pdf.SetAutoPageBreak(true, cfg.MarginMM+8)

	if err := registerEmbeddedFonts(pdf); err != nil {
		return nil, err
	}

	accentR, accentG, accentB := parseHex(cfg.AccentColor)
	bgR, bgG, bgB := parseHex(cfg.BackgroundColor)
	inkR, inkG, inkB := parseHex(cfg.InkColor)
	indigoR, indigoG, indigoB := 37, 46, 91

	headingFamily := mapFontFamily(cfg.HeadingFont)
	bodyFamily := mapFontFamily(cfg.BodyFont)

	pageW, pageH := pdf.GetPageSize()
	contentW := pageW - 2*cfg.MarginMM
	isCoverPage := false
	colIdx := 0
	colStartY := cfg.MarginMM + 10

	// Multi-column helpers
	colGap := 7.0
	colW := contentW
	if cfg.Columns == 2 {
		colW = (contentW - colGap) / 2.0
	}

	setCol := func(idx int) {
		colIdx = idx
		x := cfg.MarginMM + float64(idx)*(colW+colGap)
		pdf.SetLeftMargin(x)
		pdf.SetRightMargin(pageW - (x + colW))
		pdf.SetX(x)
	}

	resetFullWidth := func() {
		colIdx = 0
		pdf.SetLeftMargin(cfg.MarginMM)
		pdf.SetRightMargin(cfg.MarginMM)
		pdf.SetX(cfg.MarginMM)
	}

	pdf.SetAcceptPageBreakFunc(func() bool {
		if cfg.Columns == 2 && !isCoverPage {
			if colIdx == 0 {
				setCol(1)
				pdf.SetY(colStartY)
				return false
			}
			setCol(0)
			colStartY = cfg.MarginMM + 10
			return true
		}
		return true
	})

	pdf.SetHeaderFuncMode(func() {
		// Fill custom paper tint if not pure white
		if bgR != 255 || bgG != 255 || bgB != 255 {
			pdf.SetFillColor(bgR, bgG, bgB)
			pdf.Rect(0, 0, pageW, pageH, "F")
		}
		if cfg.TibebBorderBand {
			drawTibebBand(pdf, cfg.MarginMM, 10, contentW, 4.2, accentR, accentG, accentB, indigoR, indigoG, indigoB)
		}
		if !isCoverPage && pdf.PageNo() > 1 {
			pdf.SetY(16)
			pdf.SetFont("CleanSans", "", 7.5)
			pdf.SetTextColor(120, 110, 98)
			pdf.SetX(cfg.MarginMM)
			pdf.CellFormat(contentW, 4, strings.ToUpper(cfg.MastheadTitle), "", 0, "R", false, 0, "")
		}
		pdf.SetY(cfg.MarginMM)
		colStartY = cfg.MarginMM
	}, true)

	pdf.SetFooterFunc(func() {
		if !cfg.PageNumbers || isCoverPage {
			return
		}
		pdf.SetY(-14)
		// Tiny one-color nested diamond mark on left + label & page number
		drawMiniDiamondMark(pdf, cfg.MarginMM+3, pageH-12, 2.2, inkR, inkG, inkB, bgR, bgG, bgB)
		pdf.SetFont("CleanSans", "", 8)
		pdf.SetTextColor(112, 102, 92)
		pdf.SetX(cfg.MarginMM)
		pdf.CellFormat(contentW, 5, fmt.Sprintf("%s  ·  page %d", cfg.FooterLabel, pdf.PageNo()), "", 0, "C", false, 0, "")
	})

	// 1. Optional Cover Page
	if cfg.CoverPage && len(req.Articles) > 0 {
		isCoverPage = true
		resetFullWidth()
		pdf.AddPage()

		// Decorative top space
		pdf.SetY(cfg.MarginMM + 12)
		pdf.SetFont("CleanSans", "B", 8.5)
		pdf.SetTextColor(accentR, accentG, accentB)
		coverTag := strings.ToUpper(cfg.MastheadTitle)
		if len(req.Articles) == 1 && req.Articles[0].Category != "" {
			coverTag = fmt.Sprintf("%s  ·  %d MIN READ", strings.ToUpper(req.Articles[0].Category), req.Articles[0].ReadingTimeMins)
		} else if len(req.Articles) > 1 {
			coverTag = fmt.Sprintf("CURATED EDITION  ·  %d ESSAYS", len(req.Articles))
		}
		pdf.MultiCell(contentW, 5, coverTag, "", "L", false)
		pdf.Ln(6)

		// Title
		coverTitle := req.IssueTitle
		if coverTitle == "" {
			coverTitle = req.Articles[0].Title
		}
		pdf.SetFont(headingFamily, "B", 26)
		pdf.SetTextColor(inkR, inkG, inkB)
		pdf.MultiCell(contentW, 11.5, coverTitle, "", "L", false)
		pdf.Ln(4)

		// Subtitle / Author / Issue Note
		pdf.SetFont(bodyFamily, "I", 12)
		pdf.SetTextColor(92, 83, 73)
		if len(req.Articles) == 1 {
			if req.Articles[0].Subtitle != "" {
				pdf.MultiCell(contentW, 6.5, req.Articles[0].Subtitle, "", "L", false)
				pdf.Ln(4)
			}
			pdf.SetFont("CleanSans", "", 10)
			pdf.SetTextColor(inkR, inkG, inkB)
			pdf.CellFormat(contentW, 6, fmt.Sprintf("By %s  ·  %s", req.Articles[0].AuthorName, req.Articles[0].PublishedAt.Format("January 2, 2006")), "", 1, "L", false, 0, "")
		} else {
			if req.IssueNote != "" {
				pdf.MultiCell(contentW, 6.5, req.IssueNote, "", "L", false)
				pdf.Ln(4)
			}
			pdf.SetFont("CleanSans", "", 10)
			pdf.SetTextColor(inkR, inkG, inkB)
			pdf.CellFormat(contentW, 6, fmt.Sprintf("Compiled on %s", time.Now().Format("January 2, 2006")), "", 1, "L", false, 0, "")
		}

		// Accent hairline divider
		pdf.Ln(6)
		pdf.SetDrawColor(accentR, accentG, accentB)
		pdf.SetLineWidth(0.7)
		pdf.Line(cfg.MarginMM, pdf.GetY(), cfg.MarginMM+36, pdf.GetY())
		pdf.Ln(8)

		// Optional Cover Image (for single article)
		if cfg.IncludeImages && len(req.Articles) == 1 && req.Articles[0].CoverImageURL != "" {
			r.drawImageIfAvailable(pdf, req.Articles[0].CoverImageURL, cfg.MarginMM, pdf.GetY(), contentW, 85)
		}

		// Multi-article Table of Contents right on cover or next block
		if len(req.Articles) > 1 && cfg.IncludeTOC {
			pdf.SetFont("CleanSans", "B", 8.5)
			pdf.SetTextColor(accentR, accentG, accentB)
			pdf.CellFormat(contentW, 6, "IN THIS EDITION", "", 1, "L", false, 0, "")
			pdf.Ln(2)
			for idx, art := range req.Articles {
				pdf.SetFont(headingFamily, "B", 11.5)
				pdf.SetTextColor(inkR, inkG, inkB)
				pdf.MultiCell(contentW, 6, fmt.Sprintf("%02d.  %s", idx+1, art.Title), "", "L", false)
				pdf.SetFont("CleanSans", "", 8.5)
				pdf.SetTextColor(96, 86, 76)
				pdf.CellFormat(contentW, 5, fmt.Sprintf("      %s  ·  %d min read", art.AuthorName, art.ReadingTimeMins), "", 1, "L", false, 0, "")
				pdf.Ln(2)
			}
		}

		// Cover footer with nested Tibeb mark + optional QR code
		footerY := pageH - cfg.MarginMM - 18
		if cfg.QRLink && req.Articles[0].ArticleURL != "" {
			r.drawQRBlock(pdf, req.Articles[0].ArticleURL, pageW-cfg.MarginMM-22, footerY-4, 22, inkR, inkG, inkB)
		}
		drawBrandMark(pdf, cfg.MarginMM+6, footerY+8, 5.5, accentR, accentG, accentB, bgR, bgG, bgB, indigoR, indigoG, indigoB)
		pdf.SetXY(cfg.MarginMM+15, footerY+4)
		pdf.SetFont(headingFamily, "B", 13)
		pdf.SetTextColor(inkR, inkG, inkB)
		pdf.CellFormat(60, 6, "Tibeb", "", 1, "L", false, 0, "")
		pdf.SetXY(cfg.MarginMM+15, footerY+10)
		pdf.SetFont("CleanSans", "", 8)
		pdf.SetTextColor(110, 100, 90)
		pdf.CellFormat(80, 4, "Write it well. Gather around it.", "", 0, "L", false, 0, "")

		isCoverPage = false
	}

	// 2. Render each Article
	lineH := cfg.BodySize * 0.3527 * cfg.LineHeight
	for idx, art := range req.Articles {
		resetFullWidth()
		pdf.AddPage()
		pdf.SetY(cfg.MarginMM + 4)

		// Article header (full-width spanning above columns)
		pdf.SetFont("CleanSans", "B", 8)
		pdf.SetTextColor(accentR, accentG, accentB)
		metaLabel := fmt.Sprintf("%s  ·  %d MIN READ", strings.ToUpper(defaultStr(art.Category, "ESSAY")), art.ReadingTimeMins)
		if len(req.Articles) > 1 {
			metaLabel = fmt.Sprintf("ESSAY %02d  ·  %s", idx+1, metaLabel)
		}
		pdf.CellFormat(contentW, 5, metaLabel, "", 1, "L", false, 0, "")
		pdf.Ln(1.5)

		pdf.SetFont(headingFamily, "B", 20)
		pdf.SetTextColor(inkR, inkG, inkB)
		pdf.MultiCell(contentW, 9, art.Title, "", "L", false)
		if art.Subtitle != "" {
			pdf.Ln(1)
			pdf.SetFont(bodyFamily, "I", cfg.BodySize+0.5)
			pdf.SetTextColor(96, 86, 76)
			pdf.MultiCell(contentW, lineH, art.Subtitle, "", "L", false)
		}
		pdf.Ln(2)
		pdf.SetFont("CleanSans", "", 8.5)
		pdf.SetTextColor(96, 86, 76)
		pdf.CellFormat(contentW, 5, fmt.Sprintf("%s  ·  %s", art.AuthorName, art.PublishedAt.Format("Jan 2, 2006")), "", 1, "L", false, 0, "")

		// Divider
		pdf.Ln(3)
		pdf.SetDrawColor(215, 204, 188)
		pdf.SetLineWidth(0.35)
		pdf.Line(cfg.MarginMM, pdf.GetY(), cfg.MarginMM+contentW, pdf.GetY())
		pdf.Ln(6)

		if cfg.IncludeImages && !cfg.CoverPage && art.CoverImageURL != "" {
			r.drawImageIfAvailable(pdf, art.CoverImageURL, cfg.MarginMM, pdf.GetY(), contentW, 75)
			pdf.Ln(4)
		}

		colStartY = pdf.GetY()
		if cfg.Columns == 2 {
			setCol(0)
		}

		// Walk TipTap JSON blocks
		var doc tipTapNode
		if err := json.Unmarshal(art.ContentJSON, &doc); err == nil && len(doc.Content) > 0 {
			for _, node := range doc.Content {
				r.renderBlock(pdf, node, cfg, headingFamily, bodyFamily, lineH, colW, inkR, inkG, inkB, accentR, accentG, accentB)
			}
		} else {
			pdf.SetFont(bodyFamily, "", cfg.BodySize)
			pdf.SetTextColor(inkR, inkG, inkB)
			pdf.MultiCell(colW, lineH, "Empty article.", "", "L", false)
		}

		// Reader personal highlights appendix
		if cfg.IncludeHighlights && len(art.Highlights) > 0 {
			resetFullWidth()
			pdf.Ln(6)
			pdf.SetDrawColor(accentR, accentG, accentB)
			pdf.SetLineWidth(0.4)
			pdf.Line(cfg.MarginMM, pdf.GetY(), cfg.MarginMM+contentW, pdf.GetY())
			pdf.Ln(4)
			pdf.SetFont("CleanSans", "B", 8.5)
			pdf.SetTextColor(accentR, accentG, accentB)
			pdf.CellFormat(contentW, 5, "YOUR HIGHLIGHTS & NOTES", "", 1, "L", false, 0, "")
			pdf.Ln(2)
			for _, hl := range art.Highlights {
				y0 := pdf.GetY()
				pdf.SetFont(bodyFamily, "I", cfg.BodySize-0.5)
				pdf.SetTextColor(inkR, inkG, inkB)
				pdf.SetX(cfg.MarginMM + 5)
				pdf.MultiCell(contentW-5, lineH, fmt.Sprintf("“%s”", hl.SelectedText), "", "L", false)
				if hl.Note != "" {
					pdf.SetFont("CleanSans", "", 8.5)
					pdf.SetTextColor(96, 86, 76)
					pdf.SetX(cfg.MarginMM + 5)
					pdf.MultiCell(contentW-5, 4.5, "Note: "+hl.Note, "", "L", false)
				}
				y1 := pdf.GetY()
				pdf.SetDrawColor(accentR, accentG, accentB)
				pdf.SetLineWidth(0.9)
				pdf.Line(cfg.MarginMM+1.5, y0+0.5, cfg.MarginMM+1.5, y1-0.5)
				pdf.Ln(3)
			}
		}

		// Optional inline QR footer at end of article if no cover page or multi-article
		if cfg.QRLink && art.ArticleURL != "" && (!cfg.CoverPage || len(req.Articles) > 1) {
			resetFullWidth()
			if pdf.GetY() > pageH-cfg.MarginMM-30 {
				pdf.AddPage()
			}
			pdf.Ln(6)
			y := pdf.GetY()
			pdf.SetDrawColor(220, 210, 196)
			pdf.SetLineWidth(0.3)
			pdf.RoundedRect(cfg.MarginMM, y, contentW, 24, 2, "1234", "D")
			r.drawQRBlock(pdf, art.ArticleURL, cfg.MarginMM+3, y+2, 20, inkR, inkG, inkB)
			pdf.SetXY(cfg.MarginMM+26, y+6)
			pdf.SetFont("CleanSans", "B", 8.5)
			pdf.SetTextColor(inkR, inkG, inkB)
			pdf.CellFormat(contentW-30, 5, "Read & join the discussion on Tibeb", "", 1, "L", false, 0, "")
			pdf.SetXY(cfg.MarginMM+26, y+12)
			pdf.SetFont("CleanSans", "", 7.5)
			pdf.SetTextColor(accentR, accentG, accentB)
			pdf.CellFormat(contentW-30, 5, art.ArticleURL, "", 1, "L", false, 0, art.ArticleURL)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r *Renderer) renderBlock(
	pdf *fpdf.Fpdf,
	node tipTapNode,
	cfg TemplateConfig,
	headingFamily, bodyFamily string,
	lineH, colW float64,
	inkR, inkG, inkB, accentR, accentG, accentB int,
) {
	switch node.Type {
	case "heading":
		level := 2
		if lv, ok := node.Attrs["level"].(float64); ok {
			level = int(lv)
		}
		size := 15.0
		if level == 1 {
			size = 17.5
		} else if level >= 3 {
			size = 12.5
		}
		pdf.Ln(3)
		pdf.SetFont(headingFamily, "B", size)
		pdf.SetTextColor(inkR, inkG, inkB)
		pdf.MultiCell(colW, size*0.44, extractPlainText(node), "", "L", false)
		pdf.Ln(2)

	case "paragraph":
		txt := extractPlainText(node)
		if strings.TrimSpace(txt) == "" {
			pdf.Ln(2.5)
			return
		}
		pdf.SetFont(bodyFamily, "", cfg.BodySize)
		pdf.SetTextColor(inkR, inkG, inkB)
		pdf.MultiCell(colW, lineH, txt, "", "L", false)
		pdf.Ln(2.8)

	case "blockquote":
		txt := extractPlainText(node)
		if strings.TrimSpace(txt) == "" {
			return
		}
		pdf.Ln(2)
		startX := pdf.GetX()
		startY := pdf.GetY()
		pdf.SetFont(bodyFamily, "I", cfg.BodySize+0.5)
		pdf.SetTextColor(75, 67, 58)
		pdf.SetX(startX + 5)
		pdf.MultiCell(colW-5, lineH*1.05, txt, "", "L", false)
		endY := pdf.GetY()
		if endY > startY {
			pdf.SetDrawColor(accentR, accentG, accentB)
			pdf.SetLineWidth(1.0)
			pdf.Line(startX+1.2, startY+0.5, startX+1.2, endY-0.5)
		}
		pdf.SetX(startX)
		pdf.Ln(3.5)

	case "codeBlock":
		txt := extractPlainText(node)
		if strings.TrimSpace(txt) == "" {
			return
		}
		pdf.Ln(2)
		startX := pdf.GetX()
		pdf.SetFillColor(242, 236, 224)
		pdf.SetTextColor(35, 30, 25)
		pdf.SetFont("Mono", "", cfg.BodySize-1.5)
		pdf.MultiCell(colW, lineH*0.88, txt, "", "L", true)
		pdf.SetX(startX)
		pdf.Ln(3.5)

	case "bulletList":
		for _, item := range node.Content {
			txt := strings.TrimSpace(extractPlainText(item))
			if txt == "" {
				continue
			}
			pdf.SetFont(bodyFamily, "", cfg.BodySize)
			pdf.SetTextColor(inkR, inkG, inkB)
			pdf.MultiCell(colW, lineH, "•  "+txt, "", "L", false)
			pdf.Ln(1.2)
		}
		pdf.Ln(2)

	case "orderedList":
		for i, item := range node.Content {
			txt := strings.TrimSpace(extractPlainText(item))
			if txt == "" {
				continue
			}
			pdf.SetFont(bodyFamily, "", cfg.BodySize)
			pdf.SetTextColor(inkR, inkG, inkB)
			pdf.MultiCell(colW, lineH, fmt.Sprintf("%d.  %s", i+1, txt), "", "L", false)
			pdf.Ln(1.2)
		}
		pdf.Ln(2)

	case "horizontalRule":
		pdf.Ln(3)
		x := pdf.GetX()
		y := pdf.GetY()
		pdf.SetDrawColor(210, 200, 185)
		pdf.SetLineWidth(0.35)
		pdf.Line(x+colW*0.25, y, x+colW*0.75, y)
		pdf.Ln(4)

	case "image":
		if !cfg.IncludeImages {
			return
		}
		src, _ := node.Attrs["src"].(string)
		if src != "" {
			r.drawImageIfAvailable(pdf, src, pdf.GetX(), pdf.GetY(), colW, 70)
			if alt, _ := node.Attrs["alt"].(string); alt != "" {
				pdf.SetFont("CleanSans", "I", 8)
				pdf.SetTextColor(115, 105, 95)
				pdf.MultiCell(colW, 4, alt, "", "C", false)
			}
			pdf.Ln(3)
		}
	}
}

func (r *Renderer) drawImageIfAvailable(pdf *fpdf.Fpdf, src string, x, y, maxW, maxH float64) {
	var imgBytes []byte
	var imgType string

	if strings.HasPrefix(src, "/uploads/") && r.storage != nil {
		b, err := r.storage.ReadLocalFile(src)
		if err != nil {
			return
		}
		imgBytes = b
	} else if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Get(src)
		if err != nil || resp.StatusCode != 200 {
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if err != nil {
			return
		}
		imgBytes = b
	} else {
		return
	}

	ct := http.DetectContentType(imgBytes)
	switch ct {
	case "image/jpeg":
		imgType = "JPG"
	case "image/png":
		imgType = "PNG"
	case "image/gif":
		imgType = "GIF"
	default:
		return
	}

	name := fmt.Sprintf("img_%d", time.Now().UnixNano())
	opts := fpdf.ImageOptions{ImageType: imgType, ReadDpi: true}
	info := pdf.RegisterImageOptionsReader(name, opts, bytes.NewReader(imgBytes))
	if info == nil || info.Width() <= 0 || info.Height() <= 0 {
		return
	}
	aspect := info.Height() / info.Width()
	drawW := maxW
	drawH := drawW * aspect
	if drawH > maxH {
		drawH = maxH
		drawW = drawH / aspect
	}
	_, pageH := pdf.GetPageSize()
	if y+drawH > pageH-22 {
		pdf.AddPage()
		y = pdf.GetY()
	}
	pdf.ImageOptions(name, x, y, drawW, drawH, false, opts, 0, "")
	pdf.SetY(y + drawH + 3)
}

func (r *Renderer) drawQRBlock(pdf *fpdf.Fpdf, url string, x, y, size float64, rCol, gCol, bCol int) {
	pngBytes, err := qrcode.Encode(url, qrcode.Medium, 256)
	if err != nil {
		return
	}
	name := fmt.Sprintf("qr_%d", time.Now().UnixNano())
	opts := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
	pdf.RegisterImageOptionsReader(name, opts, bytes.NewReader(pngBytes))
	pdf.ImageOptions(name, x, y, size, size, false, opts, 0, url)
}

// Draws the iconic woven Ethiopian Tibeb diamond border band in pure vector geometry!
func drawTibebBand(pdf *fpdf.Fpdf, x, y, w, h float64, ar, ag, ab, ir, ig, ib int) {
	// Deep indigo woven background strip
	pdf.SetFillColor(ir, ig, ib)
	pdf.Rect(x, y, w, h, "F")

	// Clay diamond motifs repeated across the full band width
	step := h * 1.15
	cy := y + h/2.0
	halfH := h * 0.44
	halfW := step * 0.44

	pdf.SetFillColor(ar, ag, ab)
	for cx := x + step/2.0; cx <= x+w-step/2.0; cx += step {
		pts := []fpdf.PointType{
			{X: cx, Y: cy - halfH},
			{X: cx + halfW, Y: cy},
			{X: cx, Y: cy + halfH},
			{X: cx - halfW, Y: cy},
		}
		pdf.Polygon(pts, "F")
	}
}

func drawBrandMark(pdf *fpdf.Fpdf, cx, cy, r float64, ar, ag, ab, pr, pg, pb, ir, ig, ib int) {
	drawDiamond := func(rad float64, rr, gg, bb int) {
		pdf.SetFillColor(rr, gg, bb)
		pdf.Polygon([]fpdf.PointType{
			{X: cx, Y: cy - rad},
			{X: cx + rad, Y: cy},
			{X: cx, Y: cy + rad},
			{X: cx - rad, Y: cy},
		}, "F")
	}
	drawDiamond(r, ar, ag, ab)
	drawDiamond(r*0.62, pr, pg, pb)
	drawDiamond(r*0.30, ir, ig, ib)
}

func drawMiniDiamondMark(pdf *fpdf.Fpdf, cx, cy, r float64, inkR, inkG, inkB, bgR, bgG, bgB int) {
	drawBrandMark(pdf, cx, cy, r, inkR, inkG, inkB, bgR, bgG, bgB, inkR, inkG, inkB)
}

func registerEmbeddedFonts(pdf *fpdf.Fpdf) error {
	load := func(family, style, filename string) error {
		b, err := assets.FontsFS.ReadFile("fonts/" + filename)
		if err != nil {
			return fmt.Errorf("missing font %s: %w", filename, err)
		}
		pdf.AddUTF8FontFromBytes(family, style, b)
		return nil
	}
	fonts := [][3]string{
		{"EditorialSerif", "", "GenBkBasR.ttf"},
		{"EditorialSerif", "B", "GenBkBasB.ttf"},
		{"EditorialSerif", "I", "GenBkBasI.ttf"},
		{"EditorialSerif", "BI", "GenBkBasBI.ttf"},
		{"ClassicSerif", "", "DejaVuSerif.ttf"},
		{"ClassicSerif", "B", "DejaVuSerif-Bold.ttf"},
		{"ClassicSerif", "I", "DejaVuSerif-Italic.ttf"},
		{"CleanSans", "", "DejaVuSans.ttf"},
		{"CleanSans", "B", "DejaVuSans-Bold.ttf"},
		{"CleanSans", "I", "DejaVuSans-Oblique.ttf"},
		{"Mono", "", "DejaVuSansMono.ttf"},
		{"Mono", "B", "DejaVuSansMono-Bold.ttf"},
	}
	for _, f := range fonts {
		if err := load(f[0], f[1], f[2]); err != nil {
			return err
		}
	}
	return nil
}

func mapFontFamily(name string) string {
	switch name {
	case "CleanSans":
		return "CleanSans"
	case "ClassicSerif":
		return "ClassicSerif"
	default:
		return "EditorialSerif"
	}
}

func extractPlainText(n tipTapNode) string {
	if n.Text != "" {
		return n.Text
	}
	var b strings.Builder
	for i, child := range n.Content {
		if child.Type == "hardBreak" {
			b.WriteString("\n")
			continue
		}
		if i > 0 && (child.Type == "paragraph" || child.Type == "heading") {
			b.WriteString("\n")
		}
		b.WriteString(extractPlainText(child))
	}
	return b.String()
}

func parseHex(hexStr string) (int, int, int) {
	s := strings.TrimPrefix(hexStr, "#")
	if len(s) != 6 {
		return 30, 25, 20
	}
	r, _ := strconv.ParseInt(s[0:2], 16, 64)
	g, _ := strconv.ParseInt(s[2:4], 16, 64)
	b, _ := strconv.ParseInt(s[4:6], 16, 64)
	return int(r), int(g), int(b)
}

func defaultStr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
