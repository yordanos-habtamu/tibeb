package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	Env                  string
	DatabaseURL          string
	DatabaseURLUnpooled  string
	JWTSecret            string
	PaymentEncryptionKey string
	FrontendURL          string
	BackendURL           string
	AdminUsernames       map[string]bool
	GoogleClientID       string
	GoogleClientSecret   string
	GoogleRedirectURL    string
	R2Endpoint           string
	R2AccessKeyID        string
	R2SecretAccessKey    string
	R2Bucket             string
	R2PublicURL          string
	ChapaSecretKey       string
	ChapaPublicKey       string
	ChapaWebhookSecret   string
	ResendAPIKey         string
	EmailFrom            string
	CookieSecure         bool
	CookieSameSite       string
	UploadDir            string
}

func Load() *Config {
	_ = godotenv.Load()

	adminMap := make(map[string]bool)
	rawAdmins := os.Getenv("ADMIN_USERNAMES")
	if rawAdmins == "" {
		rawAdmins = os.Getenv("ADMIN_USERNAME")
	}
	for _, u := range strings.Split(rawAdmins, ",") {
		trimmed := strings.ToLower(strings.TrimSpace(u))
		if trimmed != "" {
			adminMap[trimmed] = true
		}
	}

	env := getEnv("APP_ENV", "development")
	cookieSecure := strings.ToLower(getEnv("COOKIE_SECURE", "")) == "true" || env == "production"
	cookieSameSite := getEnv("COOKIE_SAMESITE", "lax")

	backendURL := normalizeURL(getEnv("BACKEND_URL", getEnv("RENDER_EXTERNAL_URL", "http://localhost:8080")))
	frontendURL := normalizeURL(getEnv("FRONTEND_URL", "http://localhost:3000"))
	// Default callback goes through the frontend's /api/v1 proxy so HttpOnly auth cookies stay first-party
	googleRedirect := getEnv("GOOGLE_REDIRECT_URL", frontendURL+"/api/v1/auth/google/callback")

	jwtSecret := getEnv("JWT_SECRET", "tibeb-dev-secret-change-me-in-production-32bytes")
	return &Config{
		Port:                 getEnv("PORT", "8080"),
		Env:                  env,
		DatabaseURL:          getEnv("DATABASE_URL", "postgres://creed47@localhost:5433/tibeb?sslmode=disable"),
		DatabaseURLUnpooled:  getEnv("DATABASE_URL_UNPOOLED", ""),
		JWTSecret:            jwtSecret,
		PaymentEncryptionKey: getEnv("PAYMENT_ENCRYPTION_KEY", jwtSecret),
		FrontendURL:          frontendURL,
		BackendURL:           backendURL,
		AdminUsernames:       adminMap,
		GoogleClientID:       os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:   os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:    googleRedirect,
		R2Endpoint:           os.Getenv("R2_ENDPOINT"),
		R2AccessKeyID:        os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey:    os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2Bucket:             os.Getenv("R2_BUCKET"),
		R2PublicURL:          strings.TrimRight(os.Getenv("R2_PUBLIC_URL"), "/"),
		ChapaSecretKey:       strings.TrimSpace(os.Getenv("CHAPA_SECRET_KEY")),
		ChapaPublicKey:       strings.TrimSpace(os.Getenv("CHAPA_PUBLIC_KEY")),
		ChapaWebhookSecret:   strings.TrimSpace(os.Getenv("CHAPA_WEBHOOK_SECRET")),
		ResendAPIKey:         os.Getenv("RESEND_API_KEY"),
		EmailFrom:            getEnv("EMAIL_FROM", "Tibeb <tibeb.notify@gmail.com>"),
		CookieSecure:         cookieSecure,
		CookieSameSite:       cookieSameSite,
		UploadDir:            getEnv("UPLOAD_DIR", "./uploads"),
	}
}

func normalizeURL(raw string) string {
	u := strings.TrimRight(strings.TrimSpace(raw), "/")
	if u == "" {
		return ""
	}
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return "https://" + u
	}
	return u
}

func (c *Config) IsAdminUsername(username string) bool {
	if username == "" {
		return false
	}
	return c.AdminUsernames[strings.ToLower(strings.TrimSpace(username))]
}

func (c *Config) HasR2() bool {
	return c.R2Endpoint != "" && c.R2AccessKeyID != "" && c.R2SecretAccessKey != "" && c.R2Bucket != ""
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
