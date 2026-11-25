package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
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
		DefaultTemplateID:   tplID,
		CreatedAt:           u.CreatedAt,
	}
	if includePrivate {
		dto.Email = u.Email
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
