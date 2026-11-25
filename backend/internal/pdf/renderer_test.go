package pdf

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/tibeb/backend/internal/models"
)

func TestRenderSingleAndDigestPDF(t *testing.T) {
	renderer := NewRenderer(nil)

	doc, _ := json.Marshal(map[string]interface{}{
		"type": "doc",
		"content": []map[string]interface{}{
			{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Three rounds, no shortcuts. The beans are washed, roasted, ground and brewed in front of you."}}},
			{"type": "heading", "attrs": map[string]interface{}{"level": 2}, "content": []map[string]interface{}{{"type": "text", "text": "Slow Writing"}}},
			{"type": "blockquote", "content": []map[string]interface{}{{"type": "paragraph", "content": []map[string]interface{}{{"type": "text", "text": "Read it aloud, then cut the first line."}}}}},
			{"type": "codeBlock", "content": []map[string]interface{}{{"type": "text", "text": "fmt.Println(\"Tibeb\")"}}},
		},
	})

	configs := []struct {
		name string
		cfg  TemplateConfig
	}{
		{"Manuscript", DefaultManuscriptConfig()},
		{"Zine", DefaultZineConfig()},
		{"PlainLetter", DefaultPlainLetterConfig()},
		{"TwoColumnCustom", TemplateConfig{
			HeadingFont:     "Fraunces",
			BodyFont:        "EditorialSerif",
			BodySize:        10,
			LineHeight:      1.5,
			AccentColor:     "#6D3354",
			BackgroundColor: "#FAF6EE",
			InkColor:        "#1E1914",
			PageSize:        "A4",
			Columns:         2,
			MarginMM:        18,
			CoverPage:       true,
			TibebBorderBand: true,
			PageNumbers:     true,
			QRLink:          true,
			IncludeTOC:      true,
		}},
	}

	for _, tc := range configs {
		t.Run(tc.name, func(t *testing.T) {
			out, err := renderer.Render(RenderRequest{
				IssueTitle:  "Sunday Slow Reading",
				IssueNote:   "Curated digital edition",
				Config:      tc.cfg,
				FrontendURL: "https://tibeb.app",
				Articles: []RenderArticle{
					{
						Title:           "What the coffee ceremony taught me about slow writing",
						Subtitle:        "Three rounds, no shortcuts.",
						Category:        "ESSAY",
						AuthorName:      "Hanna B.",
						PublishedAt:     time.Now(),
						ReadingTimeMins: 7,
						ContentJSON:     doc,
						ArticleURL:      "https://tibeb.app/articles/what-the-coffee-ceremony-taught-me-about-slow-writing",
						Highlights: []models.Highlight{
							{SelectedText: "Three rounds, no shortcuts.", Note: "Great opening rhythm."},
						},
					},
				},
			})
			if err != nil {
				t.Fatalf("render failed: %v", err)
			}
			if !bytes.HasPrefix(out, []byte("%PDF-")) {
				t.Fatalf("output does not have PDF magic header")
			}
			if len(out) < 5000 {
				t.Fatalf("unexpectedly small PDF output: %d bytes", len(out))
			}
		})
	}
}
