package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"gorm.io/gorm"
)

type UserDTO struct {
	ID                  string    `json:"id"`
	Username            string    `json:"username"`
	Email               string    `json:"email,omitempty"`
	DisplayName         string    `json:"display_name"`
	Bio                 string    `json:"bio"`
	AvatarURL           string    `json:"avatar_url"`
	Roles               []string  `json:"roles"`
	IsAdmin             bool      `json:"is_admin"`
	EmailVerified       bool      `json:"email_verified"`
	OnboardingCompleted bool      `json:"onboarding_completed"`
	IsSuspended         bool      `json:"is_suspended"`
	SuspendedReason     string    `json:"suspended_reason,omitempty"`
	DefaultTemplateID   *string   `json:"default_template_id"`
	CreatedAt           time.Time `json:"created_at"`
}

func ToUserDTO(cfg *config.Config, u *models.User, includePrivate bool) UserDTO {
	roles := middleware.ResolveUserRoles(cfg, u)
	isAdmin := false
	for _, r := range roles {
		if r == models.RoleAdmin {
			isAdmin = true
		}
	}
	var tplID *string
	if u.DefaultTemplateID != nil {
		s := u.DefaultTemplateID.String()
		tplID = &s
	}
	dto := UserDTO{
		ID:                  u.ID.String(),
		Username:            u.Username,
		DisplayName:         u.DisplayName,
		Bio:                 u.Bio,
		AvatarURL:           u.AvatarURL,
		Roles:               roles,
		IsAdmin:             isAdmin,
		EmailVerified:       u.EmailVerifiedAt != nil,
		OnboardingCompleted: u.OnboardingCompleted,
		IsSuspended:         u.IsSuspended,
		DefaultTemplateID:   tplID,
		CreatedAt:           u.CreatedAt,
	}
	if includePrivate {
		dto.Email = u.Email
		dto.SuspendedReason = u.SuspendedReason
	}
	return dto
}

func sameSiteMode(s string) http.SameSite {
	switch strings.ToLower(s) {
	case "none":
		return http.SameSiteNoneMode
	case "strict":
		return http.SameSiteStrictMode
	default:
		return http.SameSiteLaxMode
	}
}

func setAuthCookies(c *gin.Context, cfg *config.Config, accessToken, refreshToken string) {
	c.SetSameSite(sameSiteMode(cfg.CookieSameSite))
	c.SetCookie("tibeb_access", accessToken, 15*60, "/", "", cfg.CookieSecure, true)
	c.SetCookie("tibeb_refresh", refreshToken, 30*24*3600, "/", "", cfg.CookieSecure, true)
}

func clearAuthCookies(c *gin.Context, cfg *config.Config) {
	c.SetSameSite(sameSiteMode(cfg.CookieSameSite))
	c.SetCookie("tibeb_access", "", -1, "/", "", cfg.CookieSecure, true)
	c.SetCookie("tibeb_refresh", "", -1, "/", "", cfg.CookieSecure, true)
}

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnumRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "untitled"
	}
	if len(s) > 80 {
		s = strings.Trim(s[:80], "-")
	}
	return s
}

func EstimateReadingTimeAndExcerpt(contentJSON []byte, fallbackExcerpt string) (int, string) {
	var raw map[string]interface{}
	if err := json.Unmarshal(contentJSON, &raw); err != nil {
		return 1, fallbackExcerpt
	}
	var words []string
	var walk func(node interface{})
	walk = func(node interface{}) {
		switch v := node.(type) {
		case map[string]interface{}:
			if t, ok := v["text"].(string); ok && t != "" {
				words = append(words, strings.Fields(t)...)
			}
			if children, ok := v["content"].([]interface{}); ok {
				for _, ch := range children {
					walk(ch)
				}
			}
		case []interface{}:
			for _, item := range v {
				walk(item)
			}
		}
	}
	walk(raw)
	mins := len(words) / 210
	if mins < 1 {
		mins = 1
	}
	excerpt := strings.TrimSpace(fallbackExcerpt)
	if excerpt == "" && len(words) > 0 {
		n := 28
		if len(words) < n {
			n = len(words)
		}
		excerpt = strings.Join(words[:n], " ")
		if len(words) > n {
			excerpt += "…"
		}
	}
	return mins, excerpt
}

// HasPaidSubscription returns true if readerID has an active monthly/annual/founding subscription to writerID.
func HasPaidSubscription(db *gorm.DB, readerID, writerID uuid.UUID) bool {
	if readerID == uuid.Nil || writerID == uuid.Nil {
		return false
	}
	if readerID == writerID {
		return true
	}
	var cnt int64
	db.Model(&models.WriterSubscription{}).
		Where("writer_id = ? AND subscriber_id = ? AND status = ? AND tier IN ?",
			writerID, readerID, "active", []string{"monthly", "annual", "founding"}).
		Count(&cnt)
	return cnt > 0
}

// GetOrDefaultWriterPlan fetches the writer's subscription plan or returns a clean default struct.
func GetOrDefaultWriterPlan(db *gorm.DB, writer models.User) models.WriterSubscriptionPlan {
	var plan models.WriterSubscriptionPlan
	if err := db.Where("writer_id = ?", writer.ID).First(&plan).Error; err == nil {
		return plan
	}
	return models.WriterSubscriptionPlan{
		WriterID:           writer.ID,
		Enabled:            false,
		Tagline:            "Support " + writer.DisplayName + "'s independent writing on Tibeb.",
		BenefitsText:       "Full archive access, subscriber-only essays, and print-ready PDF editions.",
		MonthlyPriceCents:  500,
		AnnualPriceCents:   5000,
		FoundingPriceCents: 15000,
		Currency:           "USD",
	}
}

// BuildPreviewContent returns a Substack-style soft preview (first ~2 blocks / paragraphs) for paywalled posts.
func BuildPreviewContent(contentJSON []byte, contentHTML string) ([]byte, string) {
	previewJSON := contentJSON
	var doc map[string]interface{}
	if err := json.Unmarshal(contentJSON, &doc); err == nil {
		if blocks, ok := doc["content"].([]interface{}); ok && len(blocks) > 2 {
			doc["content"] = blocks[:2]
			if b, err := json.Marshal(doc); err == nil {
				previewJSON = b
			}
		}
	}

	previewHTML := contentHTML
	if previewHTML != "" {
		// Keep up to the first 2 closing </p> tags for a crisp teaser fade
		idx := strings.Index(previewHTML, "</p>")
		if idx != -1 {
			second := strings.Index(previewHTML[idx+4:], "</p>")
			if second != -1 {
				previewHTML = previewHTML[:idx+4+second+4]
			} else {
				previewHTML = previewHTML[:idx+4]
			}
		} else if len(previewHTML) > 360 {
			previewHTML = previewHTML[:360] + "…"
		}
	}
	return previewJSON, previewHTML
}

// ComputeAnnualizedCents converts a subscription tier & price into Substack-style annualized run rate (ARR).
func ComputeAnnualizedCents(tier string, priceCents int) int {
	switch tier {
	case "monthly":
		return priceCents * 12
	case "annual", "founding":
		return priceCents
	default:
		return 0
	}
}

// ComputeMonthlyCents converts a subscription tier & price into Monthly Recurring Revenue (MRR).
func ComputeMonthlyCents(tier string, priceCents int) int {
	switch tier {
	case "monthly":
		return priceCents
	case "annual", "founding":
		return priceCents / 12
	default:
		return 0
	}
}
