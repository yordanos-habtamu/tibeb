package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/auth"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB          *gorm.DB
	Cfg         *config.Config
	GoogleOAuth *oauth2.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	var oauthCfg *oauth2.Config
	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		oauthCfg = &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		}
	}
	return &AuthHandler{DB: db, Cfg: cfg, GoogleOAuth: oauthCfg}
}

func (h *AuthHandler) issueSession(c *gin.Context, user *models.User, familyID uuid.UUID) (string, error) {
	if err := h.DB.Preload("Roles").First(user, "id = ?", user.ID).Error; err != nil {
		return "", err
	}
	roles := middleware.ResolveUserRoles(h.Cfg, user)
	accessToken, err := auth.GenerateAccessToken(h.Cfg.JWTSecret, user.ID, user.Username, roles)
	if err != nil {
		return "", err
	}
	rawRefresh, refreshHash, err := auth.GenerateOpaqueToken(32)
	if err != nil {
		return "", err
	}
	if familyID == uuid.Nil {
		familyID = uuid.New()
	}
	sess := models.Session{
		UserID:           user.ID,
		FamilyID:         familyID,
		RefreshTokenHash: refreshHash,
		UserAgent:        c.Request.UserAgent(),
		IPAddress:        c.ClientIP(),
		ExpiresAt:        time.Now().Add(30 * 24 * time.Hour),
		LastActiveAt:     time.Now(),
	}
	if err := h.DB.Create(&sess).Error; err != nil {
		return "", err
	}
	setAuthCookies(c, h.Cfg, accessToken, rawRefresh)
	return accessToken, nil
}

type registerReq struct {
	DisplayName string `json:"display_name" binding:"required,min=2,max=100"`
	Username    string `json:"username" binding:"required,min=2,max=40"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8,max=128"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please provide a valid name, username, email, and password (8+ chars)."})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	username := Slugify(req.Username)
	if len(username) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username must contain at least 2 letters or numbers."})
		return
	}

	var count int64
	h.DB.Model(&models.User{}).Where("email = ? OR username = ?", email, username).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "An account with this email or username already exists."})
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to secure password"})
		return
	}

	user := models.User{
		Username:            username,
		Email:               email,
		PasswordHash:        &hash,
		DisplayName:         strings.TrimSpace(req.DisplayName),
		OnboardingCompleted: false,
	}
	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
		return
	}
	// Everyone begins with reader role; onboarding lets them add writer & curator too
	h.DB.Create(&models.UserRole{UserID: user.ID, Role: models.RoleReader})

	// Create 6-digit email verification code
	code, codeHash, _ := auth.GenerateSixDigitCode()
	h.DB.Create(&models.VerificationToken{
		UserID:    user.ID,
		Purpose:   "verify_email",
		TokenHash: codeHash,
		ExpiresAt: time.Now().Add(30 * time.Minute),
	})
	log.Printf("[auth] verification code for %s: %s", email, code)

	accessToken, err := h.issueSession(c, &user, uuid.Nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "session creation failed"})
		return
	}

	resp := gin.H{
		"user":         ToUserDTO(h.Cfg, &user, true),
		"access_token": accessToken,
	}
	// In non-production mode without SMTP/Resend, return dev_verification_code so testing works smoothly
	if h.Cfg.Env != "production" || h.Cfg.ResendAPIKey == "" {
		resp["dev_verification_code"] = code
	}
	c.JSON(http.StatusCreated, resp)
}

type loginReq struct {
	// Accept either "identifier" (username or email) or legacy "email" field
	Identifier string `json:"identifier"`
	Email      string `json:"email"`
	Password   string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email/username and password are required."})
		return
	}
	raw := req.Identifier
	if raw == "" {
		raw = req.Email
	}
	identifier := strings.ToLower(strings.TrimSpace(raw))
	if identifier == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email/username and password are required."})
		return
	}
	var user models.User
	if err := h.DB.Preload("Roles").Where("email = ? OR username = ?", identifier, identifier).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials."})
		return
	}
	if user.PasswordHash == nil || !auth.VerifyPassword(req.Password, *user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials."})
		return
	}
	if user.IsSuspended && !h.Cfg.IsAdminUsername(user.Username) {
		msg := "Your account has been suspended."
		if user.SuspendedReason != "" {
			msg = msg + " Reason: " + user.SuspendedReason
		}
		c.JSON(http.StatusForbidden, gin.H{"error": msg})
		return
	}

	accessToken, err := h.issueSession(c, &user, uuid.Nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not establish session"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user":         ToUserDTO(h.Cfg, &user, true),
		"access_token": accessToken,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	rawRefresh, err := c.Cookie("tibeb_refresh")
	if err != nil || rawRefresh == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing refresh token"})
		return
	}
	hash := auth.HashToken(rawRefresh)
	var sess models.Session
	if err := h.DB.Where("refresh_token_hash = ?", hash).First(&sess).Error; err != nil {
		clearAuthCookies(c, h.Cfg)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	// Reuse detection: if token was already revoked, revoke entire family!
	if sess.RevokedAt != nil {
		now := time.Now()
		h.DB.Model(&models.Session{}).Where("family_id = ?", sess.FamilyID).Update("revoked_at", now)
		clearAuthCookies(c, h.Cfg)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "session reuse detected; please sign in again"})
		return
	}
	if time.Now().After(sess.ExpiresAt) {
		clearAuthCookies(c, h.Cfg)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "session expired"})
		return
	}

	now := time.Now()
	h.DB.Model(&sess).Update("revoked_at", now)

	var user models.User
	if err := h.DB.Preload("Roles").First(&user, "id = ?", sess.UserID).Error; err != nil {
		clearAuthCookies(c, h.Cfg)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}
	if user.IsSuspended && !h.Cfg.IsAdminUsername(user.Username) {
		clearAuthCookies(c, h.Cfg)
		c.JSON(http.StatusForbidden, gin.H{"error": "account suspended"})
		return
	}

	accessToken, err := h.issueSession(c, &user, sess.FamilyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token rotation failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user":         ToUserDTO(h.Cfg, &user, true),
		"access_token": accessToken,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	if rawRefresh, err := c.Cookie("tibeb_refresh"); err == nil && rawRefresh != "" {
		now := time.Now()
		h.DB.Model(&models.Session{}).Where("refresh_token_hash = ?", auth.HashToken(rawRefresh)).Update("revoked_at", now)
	}
	clearAuthCookies(c, h.Cfg)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	user := middleware.GetUser(c)
	var body struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Verification code is required."})
		return
	}
	var vt models.VerificationToken
	err := h.DB.Where("user_id = ? AND purpose = ? AND token_hash = ? AND used_at IS NULL AND expires_at > ?",
		user.ID, "verify_email", auth.HashToken(strings.TrimSpace(body.Code)), time.Now()).
		First(&vt).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired verification code."})
		return
	}
	now := time.Now()
	h.DB.Model(&vt).Update("used_at", now)
	h.DB.Model(user).Update("email_verified_at", now)
	user.EmailVerifiedAt = &now
	c.JSON(http.StatusOK, gin.H{"user": ToUserDTO(h.Cfg, user, true)})
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Valid email required."})
		return
	}
	var user models.User
	if err := h.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(body.Email))).First(&user).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "If an account exists for that email, reset instructions have been issued."})
		return
	}
	code, hash, _ := auth.GenerateSixDigitCode()
	h.DB.Create(&models.VerificationToken{
		UserID:    user.ID,
		Purpose:   "reset_password",
		TokenHash: hash,
		ExpiresAt: time.Now().Add(30 * time.Minute),
	})
	log.Printf("[auth] password reset code for %s: %s", user.Email, code)
	resp := gin.H{"message": "If an account exists for that email, reset instructions have been issued."}
	if h.Cfg.Env != "production" || h.Cfg.ResendAPIKey == "" {
		resp["dev_reset_code"] = code
	}
	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var body struct {
		Email       string `json:"email" binding:"required,email"`
		Code        string `json:"code" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email, reset code, and new password (8+ chars) are required."})
		return
	}
	var user models.User
	if err := h.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(body.Email))).First(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reset code."})
		return
	}
	var vt models.VerificationToken
	if err := h.DB.Where("user_id = ? AND purpose = ? AND token_hash = ? AND used_at IS NULL AND expires_at > ?",
		user.ID, "reset_password", auth.HashToken(strings.TrimSpace(body.Code)), time.Now()).
		First(&vt).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired reset code."})
		return
	}
	hash, err := auth.HashPassword(body.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}
	now := time.Now()
	h.DB.Model(&vt).Update("used_at", now)
	h.DB.Model(&user).Update("password_hash", hash)
	h.DB.Model(&models.Session{}).Where("user_id = ?", user.ID).Update("revoked_at", now)
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "Password updated. You can now sign in."})
}

func (h *AuthHandler) ListSessions(c *gin.Context) {
	user := middleware.GetUser(c)
	var sessions []models.Session
	h.DB.Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", user.ID, time.Now()).
		Order("last_active_at DESC").Find(&sessions)
	c.JSON(http.StatusOK, gin.H{"sessions": sessions})
}

func (h *AuthHandler) RevokeSession(c *gin.Context) {
	user := middleware.GetUser(c)
	sid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session id"})
		return
	}
	now := time.Now()
	res := h.DB.Model(&models.Session{}).Where("id = ? AND user_id = ?", sid, user.ID).Update("revoked_at", now)
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	if h.GoogleOAuth == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Google sign-in is not configured yet. Set GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET in backend .env.",
		})
		return
	}
	state, _, _ := auth.GenerateOpaqueToken(16)
	c.SetSameSite(sameSiteMode(h.Cfg.CookieSameSite))
	c.SetCookie("tibeb_oauth_state", state, 600, "/", "", h.Cfg.CookieSecure, true)
	url := h.GoogleOAuth.AuthCodeURL(state, oauth2.AccessTypeOnline)
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	if h.GoogleOAuth == nil {
		c.Redirect(http.StatusTemporaryRedirect, h.Cfg.FrontendURL+"/login?error=google_not_configured")
		return
	}
	savedState, err := c.Cookie("tibeb_oauth_state")
	if err != nil || savedState == "" || savedState != c.Query("state") {
		c.Redirect(http.StatusTemporaryRedirect, h.Cfg.FrontendURL+"/login?error=invalid_oauth_state")
		return
	}
	code := c.Query("code")
	tok, err := h.GoogleOAuth.Exchange(context.Background(), code)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.Cfg.FrontendURL+"/login?error=oauth_exchange_failed")
		return
	}
	client := h.GoogleOAuth.Client(context.Background(), tok)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil || resp.StatusCode != 200 {
		c.Redirect(http.StatusTemporaryRedirect, h.Cfg.FrontendURL+"/login?error=google_profile_failed")
		return
	}
	defer resp.Body.Close()

	var profile struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil || profile.Email == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.Cfg.FrontendURL+"/login?error=google_profile_invalid")
		return
	}

	email := strings.ToLower(strings.TrimSpace(profile.Email))
	var user models.User
	var oa models.OAuthAccount
	if err := h.DB.Where("provider = ? AND provider_user_id = ?", "google", profile.ID).First(&oa).Error; err == nil {
		h.DB.Preload("Roles").First(&user, "id = ?", oa.UserID)
	} else if err := h.DB.Preload("Roles").Where("email = ?", email).First(&user).Error; err == nil {
		// Link Google to existing email account
		h.DB.Create(&models.OAuthAccount{UserID: user.ID, Provider: "google", ProviderUserID: profile.ID})
		if user.EmailVerifiedAt == nil {
			now := time.Now()
			h.DB.Model(&user).Update("email_verified_at", now)
		}
	} else {
		now := time.Now()
		baseUsername := Slugify(strings.Split(email, "@")[0])
		username := baseUsername
		var cnt int64
		h.DB.Model(&models.User{}).Where("username = ?", username).Count(&cnt)
		if cnt > 0 {
			username = fmt.Sprintf("%s-%s", baseUsername, uuid.NewString()[:4])
		}
		display := profile.Name
		if display == "" {
			display = username
		}
		user = models.User{
			Username:            username,
			Email:               email,
			DisplayName:         display,
			AvatarURL:           profile.Picture,
			EmailVerifiedAt:     &now,
			OnboardingCompleted: false,
		}
		h.DB.Create(&user)
		h.DB.Create(&models.UserRole{UserID: user.ID, Role: models.RoleReader})
		h.DB.Create(&models.OAuthAccount{UserID: user.ID, Provider: "google", ProviderUserID: profile.ID})
	}

	if _, err := h.issueSession(c, &user, uuid.Nil); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.Cfg.FrontendURL+"/login?error=session_failed")
		return
	}
	if !user.OnboardingCompleted {
		c.Redirect(http.StatusTemporaryRedirect, h.Cfg.FrontendURL+"/onboarding")
		return
	}
	c.Redirect(http.StatusTemporaryRedirect, h.Cfg.FrontendURL+"/feed")
}
