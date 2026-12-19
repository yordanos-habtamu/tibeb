package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/payments"
	"github.com/tibeb/backend/internal/services"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type PaymentHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func (h *PaymentHandler) logAudit(c *gin.Context, action, targetType, targetID, targetLabel, details string) {
	admin := middleware.GetUser(c)
	if admin == nil {
		return
	}
	h.DB.Create(&models.AdminAuditLog{
		AdminID:     admin.ID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		TargetLabel: targetLabel,
		Details:     details,
	})
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b))
}

func (h *PaymentHandler) toAdminGatewayDTO(g models.PaymentGateway) gin.H {
	sec, _ := payments.DecryptSecrets(h.Cfg.PaymentEncryptionKey, g.EncryptedSecrets)
	var currencies []string
	_ = json.Unmarshal(g.SupportedCurrenciesJSON, &currencies)
	pub := payments.ParsePublicConfig(g.PublicConfigJSON)

	return gin.H{
		"id":                    g.ID.String(),
		"code":                  g.Code,
		"provider_type":         g.ProviderType,
		"display_name":          g.DisplayName,
		"description":           g.Description,
		"badge_text":            g.BadgeText,
		"accent_color":          g.AccentColor,
		"logo_url":              g.LogoURL,
		"enabled":               g.Enabled,
		"mode":                  g.Mode,
		"sort_order":            g.SortOrder,
		"supports_checkout":     g.SupportsCheckout,
		"supports_payouts":      g.SupportsPayouts,
		"supports_native_split": g.SupportsNativeSplit,
		"supported_currencies":  currencies,
		"public_config":         pub,
		"webhook_url":           fmt.Sprintf("%s/api/v1/payments/webhooks/%s", h.Cfg.BackendURL, g.Code),
		"secrets_status": gin.H{
			"has_secret_key":      sec.SecretKey != "",
			"secret_key_masked":   payments.MaskSecret(sec.SecretKey),
			"has_webhook_secret":  sec.WebhookSecret != "",
			"webhook_masked":      payments.MaskSecret(sec.WebhookSecret),
			"has_client_secret":   sec.ClientSecret != "",
			"client_secret_masked": payments.MaskSecret(sec.ClientSecret),
			"has_payout_api_key":  sec.PayoutAPIKey != "",
			"payout_key_masked":   payments.MaskSecret(sec.PayoutAPIKey),
		},
		"last_tested_at":   g.LastTestedAt,
		"last_test_status": g.LastTestStatus,
		"created_at":       g.CreatedAt,
		"updated_at":       g.UpdatedAt,
	}
}

// ============================================================================
// PUBLIC / READER CHECKOUT & WEBHOOKS
// ============================================================================

// ListPublicMethods returns all Admin-enabled checkout gateways (zero secrets) + paywall rules & FX rates.
func (h *PaymentHandler) ListPublicMethods(c *gin.Context) {
	settings := services.GetOrInitPaymentSettings(h.DB)
	var gateways []models.PaymentGateway
	h.DB.Where("enabled = true AND supports_checkout = true").Order("sort_order ASC, created_at ASC").Find(&gateways)

	methods := make([]gin.H, 0, len(gateways))
	for _, g := range gateways {
		var currencies []string
		_ = json.Unmarshal(g.SupportedCurrenciesJSON, &currencies)
		pub := payments.ParsePublicConfig(g.PublicConfigJSON)
		// Only expose safe reader-facing fields (never secrets or internal custom URLs)
		safePub := gin.H{}
		if g.ProviderType == "manual_bank" {
			safePub = gin.H{
				"bank_name":           pub.BankName,
				"account_name":        pub.AccountName,
				"account_number":      pub.AccountNumber,
				"mobile_money_number": pub.MobileMoneyNumber,
				"instructions":        pub.Instructions,
			}
		} else if pub.PublicKey != "" {
			safePub = gin.H{"public_key": pub.PublicKey}
		}
		methods = append(methods, gin.H{
			"id":                   g.ID.String(),
			"code":                 g.Code,
			"provider_type":        g.ProviderType,
			"display_name":         g.DisplayName,
			"description":          g.Description,
			"badge_text":           g.BadgeText,
			"accent_color":         g.AccentColor,
			"mode":                 g.Mode,
			"supported_currencies": currencies,
			"public_config":        safePub,
		})
	}

	rates := map[string]float64{}
	_ = json.Unmarshal(settings.ExchangeRatesJSON, &rates)

	c.JSON(http.StatusOK, gin.H{
		"methods": methods,
		"settings": gin.H{
			"platform_fee_percent": float64(settings.PlatformFeeBps) / 100.0,
			"writer_share_percent": float64(10000-settings.PlatformFeeBps) / 100.0,
			"default_currency":     settings.DefaultCurrency,
			"exchange_rates":       rates,
			"paywall_headline":     settings.PaywallHeadline,
			"paywall_footer_note":  settings.PaywallFooterNote,
			"allow_free_tier":      settings.AllowFreeTier,
			"allow_founding_tier":  settings.AllowFoundingTier,
		},
	})
}

// StartCheckout creates a PaymentCheckout and routes it through the selected Admin-configured PaymentGateway.
func (h *PaymentHandler) StartCheckout(c *gin.Context) {
	me := middleware.GetUser(c)
	var req struct {
		WriterUsername   string  `json:"writer_username" binding:"required"`
		Tier             string  `json:"tier" binding:"required"` // free | monthly | annual | founding
		GatewayID        string  `json:"gateway_id"`
		GatewayCode      string  `json:"gateway_code"`
		Currency         string  `json:"currency"`
		SourceArticleID  *string `json:"source_article_id"`
		ReturnPath       string  `json:"return_path"`
		ManualReference  string  `json:"manual_reference"`
		ManualReceiptURL string  `json:"manual_receipt_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "writer_username and tier are required"})
		return
	}

	username := strings.ToLower(strings.TrimSpace(req.WriterUsername))
	var writer models.User
	if err := h.DB.Preload("Roles").Where("username = ?", username).First(&writer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "writer not found"})
		return
	}
	if writer.ID == me.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "you cannot subscribe to yourself"})
		return
	}

	tier := strings.ToLower(strings.TrimSpace(req.Tier))
	if tier != "free" && tier != "monthly" && tier != "annual" && tier != "founding" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tier"})
		return
	}

	var srcArtID *uuid.UUID
	if req.SourceArticleID != nil && *req.SourceArticleID != "" {
		if uid, err := uuid.Parse(*req.SourceArticleID); err == nil {
			srcArtID = &uid
		}
	}

	// Free tier requires no payment gateway
	if tier == "free" {
		now := time.Now()
		var sub models.WriterSubscription
		if err := h.DB.Where("writer_id = ? AND subscriber_id = ?", writer.ID, me.ID).First(&sub).Error; err != nil {
			sub = models.WriterSubscription{
				WriterID:        writer.ID,
				SubscriberID:    me.ID,
				Tier:            "free",
				Status:          "active",
				PriceCents:      0,
				SourceArticleID: srcArtID,
				StartedAt:       now,
			}
			h.DB.Create(&sub)
		} else {
			sub.Tier = "free"
			sub.Status = "active"
			sub.PriceCents = 0
			sub.CanceledAt = nil
			h.DB.Save(&sub)
		}
		h.DB.FirstOrCreate(&models.Follow{FollowerID: me.ID, FollowingID: writer.ID})
		c.JSON(http.StatusOK, gin.H{
			"status":       "succeeded",
			"subscription": sub,
			"message":      "Subscribed to " + writer.DisplayName + " (Free)",
		})
		return
	}

	// Resolve enabled checkout gateway
	var gw models.PaymentGateway
	if req.GatewayID != "" {
		if gid, err := uuid.Parse(req.GatewayID); err == nil {
			h.DB.Where("id = ? AND enabled = true AND supports_checkout = true", gid).First(&gw)
		}
	}
	if gw.ID == uuid.Nil && req.GatewayCode != "" {
		h.DB.Where("code = ? AND enabled = true AND supports_checkout = true", req.GatewayCode).First(&gw)
	}
	if gw.ID == uuid.Nil {
		// Fallback to first enabled checkout gateway
		if err := h.DB.Where("enabled = true AND supports_checkout = true").Order("sort_order ASC").First(&gw).Error; err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no payment methods are currently enabled by the platform admin"})
			return
		}
	}

	plan := GetOrDefaultWriterPlan(h.DB, writer)
	usdCents := plan.MonthlyPriceCents
	switch tier {
	case "monthly":
		if usdCents <= 0 {
			usdCents = 500
		}
	case "annual":
		usdCents = plan.AnnualPriceCents
		if usdCents <= 0 {
			usdCents = 5000
		}
	case "founding":
		usdCents = plan.FoundingPriceCents
		if usdCents <= 0 {
			usdCents = 15000
		}
	}

	settings := services.GetOrInitPaymentSettings(h.DB)
	var supportedCurrencies []string
	_ = json.Unmarshal(gw.SupportedCurrenciesJSON, &supportedCurrencies)
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		if len(supportedCurrencies) > 0 {
			currency = supportedCurrencies[0]
		} else {
			currency = settings.DefaultCurrency
		}
	}
	amountMinor := services.ConvertFromUSDCents(usdCents, currency, settings.ExchangeRatesJSON)
	feeUSD, _ := services.ComputeFeeSplit(usdCents, settings.PlatformFeeBps, settings.FlatFeeCents)
	feeMinor := services.ConvertFromUSDCents(feeUSD, currency, settings.ExchangeRatesJSON)

	// Check if writer has a connected account/subaccount for native split
	var writerAcct models.WriterPayoutAccount
	writerSubacct, writerConnectAcct := "", ""
	if err := h.DB.Where("writer_id = ?", writer.ID).First(&writerAcct).Error; err == nil && gw.SupportsNativeSplit {
		if gw.ProviderType == "stripe" && writerAcct.PayoutMethod == "stripe_connect" {
			writerConnectAcct = writerAcct.ProviderAccountID
		} else if writerAcct.ProviderAccountID != "" {
			writerSubacct = writerAcct.ProviderAccountID
		}
	}

	// Strictly <= 20 chars so Chapa v2 merchant_reference validation always passes
	ref := fmt.Sprintf("TIB-%d-%s", time.Now().Unix()%100000000, randomHex(2))
	returnPath := strings.TrimSpace(req.ReturnPath)
	if returnPath == "" || !strings.HasPrefix(returnPath, "/") {
		returnPath = "/u/" + writer.Username
	}
	returnURL := fmt.Sprintf("%s/payments/callback?ref=%s&next=%s", h.Cfg.FrontendURL, url.QueryEscape(ref), url.QueryEscape(returnPath))
	cancelURL := fmt.Sprintf("%s%s", h.Cfg.FrontendURL, returnPath)
	webhookURL := fmt.Sprintf("%s/api/v1/payments/webhooks/%s", h.Cfg.BackendURL, gw.Code)

	secrets, _ := payments.DecryptSecrets(h.Cfg.PaymentEncryptionKey, gw.EncryptedSecrets)
	rt := payments.GatewayRuntime{
		Code:        gw.Code,
		Provider:    gw.ProviderType,
		DisplayName: gw.DisplayName,
		Mode:        gw.Mode,
		Public:      payments.ParsePublicConfig(gw.PublicConfigJSON),
		Secrets:     secrets,
	}
	prov, err := payments.GetProvider(gw.ProviderType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if gw.ProviderType == "manual_bank" && strings.TrimSpace(req.ManualReference) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "please enter your bank or mobile transfer reference number"})
		return
	}

	resp, err := prov.CreateCheckout(c.Request.Context(), rt, payments.CheckoutRequest{
		Reference:              ref,
		Title:                  fmt.Sprintf("%s (%s)", writer.DisplayName, strings.Title(tier)),
		Description:            fmt.Sprintf("Tibeb %s subscription to %s", tier, writer.DisplayName),
		Currency:               currency,
		AmountMinor:            amountMinor,
		PlatformFeeMinor:       feeMinor,
		CustomerEmail:          me.Email,
		CustomerName:           me.DisplayName,
		ReturnURL:              returnURL,
		CancelURL:              cancelURL,
		WebhookURL:             webhookURL,
		WriterSubaccountID:     writerSubacct,
		WriterConnectAccountID: writerConnectAcct,
		PlatformFeeBps:         settings.PlatformFeeBps,
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	gwID := gw.ID
	initialStatus := "pending"
	if resp.RequiresReview {
		initialStatus = "pending_review"
	}
	splitMode := resp.SplitMode
	if splitMode == "" {
		splitMode = "platform_collect"
	}

	checkout := models.PaymentCheckout{
		Reference:        ref,
		GatewayID:        &gwID,
		GatewayCode:      gw.Code,
		GatewayName:      gw.DisplayName,
		ProviderType:     gw.ProviderType,
		WriterID:         writer.ID,
		SubscriberID:     me.ID,
		SourceArticleID:  srcArtID,
		Tier:             tier,
		Currency:         currency,
		AmountMinor:      amountMinor,
		AmountUSDCents:   usdCents,
		PlatformFeeBps:   settings.PlatformFeeBps,
		FlatFeeCents:     settings.FlatFeeCents,
		SplitMode:        splitMode,
		Status:           initialStatus,
		ProviderRef:      resp.ProviderRef,
		CheckoutURL:      resp.CheckoutURL,
		ManualReference:  strings.TrimSpace(req.ManualReference),
		ManualReceiptURL: strings.TrimSpace(req.ManualReceiptURL),
	}
	if err := h.DB.Create(&checkout).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not initialize checkout"})
		return
	}

	if resp.InstantSuccess {
		fulfilled, sub, txn, err := services.FulfillCheckout(c.Request.Context(), h.DB, h.Cfg, ref, resp.ProviderRef)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to complete subscription"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":       "succeeded",
			"checkout":     fulfilled,
			"subscription": sub,
			"transaction":  txn,
			"message":      "Subscription activated!",
		})
		return
	}

	if resp.RequiresReview {
		c.JSON(http.StatusAccepted, gin.H{
			"status":       "pending_review",
			"checkout":     checkout,
			"instructions": resp.Instructions,
			"message":      "Transfer submitted! Your subscription unlocks as soon as the admin approves your payment.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "pending",
		"checkout_url": resp.CheckoutURL,
		"reference":    ref,
		"checkout":     checkout,
	})
}

// VerifyCheckout checks a checkout by reference (called from /payments/callback after provider redirect).
func (h *PaymentHandler) VerifyCheckout(c *gin.Context) {
	ref := strings.TrimSpace(c.Param("reference"))
	var checkout models.PaymentCheckout
	if err := h.DB.Where("reference = ?", ref).First(&checkout).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "checkout not found"})
		return
	}
	if checkout.Status == "succeeded" || checkout.Status == "pending_review" {
		c.JSON(http.StatusOK, gin.H{"checkout": checkout, "status": checkout.Status})
		return
	}

	var gw models.PaymentGateway
	if err := h.DB.Where("code = ?", checkout.GatewayCode).First(&gw).Error; err == nil {
		secrets, _ := payments.DecryptSecrets(h.Cfg.PaymentEncryptionKey, gw.EncryptedSecrets)
		rt := payments.GatewayRuntime{
			Code:        gw.Code,
			Provider:    gw.ProviderType,
			DisplayName: gw.DisplayName,
			Mode:        gw.Mode,
			Public:      payments.ParsePublicConfig(gw.PublicConfigJSON),
			Secrets:     secrets,
		}
		if prov, err := payments.GetProvider(gw.ProviderType); err == nil {
			if vr, err := prov.VerifyPayment(c.Request.Context(), rt, checkout.Reference, checkout.ProviderRef); err == nil {
				if vr.Paid {
					fulfilled, _, _, err := services.FulfillCheckout(c.Request.Context(), h.DB, h.Cfg, checkout.Reference, vr.ProviderRef)
					if err == nil {
						c.JSON(http.StatusOK, gin.H{"checkout": fulfilled, "status": "succeeded"})
						return
					}
				} else if vr.Status == "failed" || vr.Status == "canceled" {
					checkout.Status = vr.Status
					h.DB.Save(&checkout)
					c.JSON(http.StatusOK, gin.H{"checkout": checkout, "status": checkout.Status})
					return
				}
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"checkout": checkout, "status": checkout.Status})
}

// HandleWebhook receives signed webhooks from any configured payment provider.
func (h *PaymentHandler) HandleWebhook(c *gin.Context) {
	code := strings.ToLower(strings.TrimSpace(c.Param("code")))
	rawBody, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read webhook body"})
		return
	}

	var gw models.PaymentGateway
	if err := h.DB.Where("code = ?", code).First(&gw).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown payment gateway"})
		return
	}

	secrets, _ := payments.DecryptSecrets(h.Cfg.PaymentEncryptionKey, gw.EncryptedSecrets)
	rt := payments.GatewayRuntime{
		Code:        gw.Code,
		Provider:    gw.ProviderType,
		DisplayName: gw.DisplayName,
		Mode:        gw.Mode,
		Public:      payments.ParsePublicConfig(gw.PublicConfigJSON),
		Secrets:     secrets,
	}
	prov, err := payments.GetProvider(gw.ProviderType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ev, parseErr := prov.ParseWebhook(c.Request.Context(), rt, rawBody, c.Request.Header)
	logEntry := models.PaymentWebhookEvent{
		GatewayCode:    gw.Code,
		EventType:      ev.EventType,
		ProviderRef:    ev.ProviderRef,
		SignatureValid: ev.SignatureValid,
		PayloadJSON:    datatypes.JSON(rawBody),
		Status:         "received",
	}

	if parseErr != nil {
		logEntry.Status = "error"
		logEntry.ErrorMessage = parseErr.Error()
		h.DB.Create(&logEntry)
		c.JSON(http.StatusBadRequest, gin.H{"error": parseErr.Error()})
		return
	}

	if !ev.SignatureValid && gw.ProviderType != "sandbox" {
		logEntry.Status = "rejected"
		logEntry.ErrorMessage = "invalid webhook signature"
		h.DB.Create(&logEntry)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid webhook signature"})
		return
	}

	if ev.EventType == "payment.succeeded" && ev.Reference != "" {
		if _, _, _, err := services.FulfillCheckout(c.Request.Context(), h.DB, h.Cfg, ev.Reference, ev.ProviderRef); err != nil {
			logEntry.Status = "error"
			logEntry.ErrorMessage = err.Error()
		} else {
			logEntry.Status = "processed"
		}
	} else if ev.EventType == "payment.failed" && ev.Reference != "" {
		h.DB.Model(&models.PaymentCheckout{}).Where("reference = ? AND status = ?", ev.Reference, "pending").Update("status", "failed")
		logEntry.Status = "processed"
	} else {
		logEntry.Status = "ignored"
	}

	h.DB.Create(&logEntry)
	c.JSON(http.StatusOK, gin.H{"ok": true, "status": logEntry.Status})
}

// ============================================================================
// WRITER AUTOMATED PAYOUT ACCOUNT (/studio/payout-account)
// ============================================================================

func (h *PaymentHandler) GetMyPayoutAccount(c *gin.Context) {
	me := middleware.GetUser(c)
	settings := services.GetOrInitPaymentSettings(h.DB)
	var acct models.WriterPayoutAccount
	if err := h.DB.Where("writer_id = ?", me.ID).First(&acct).Error; err != nil {
		acct = models.WriterPayoutAccount{
			WriterID:          me.ID,
			PayoutMethod:      "sandbox",
			AccountHolderName: me.DisplayName,
			Currency:          "USD",
			AutoPayoutEnabled: true,
			Verified:          true,
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"payout_account": acct,
		"platform_rules": gin.H{
			"auto_payout_enabled": settings.AutoPayoutEnabled,
			"payout_cadence":      settings.PayoutCadence,
			"payout_hold_days":    settings.PayoutHoldDays,
			"min_payout_cents":    settings.MinPayoutCents,
		},
	})
}

func (h *PaymentHandler) UpdateMyPayoutAccount(c *gin.Context) {
	me := middleware.GetUser(c)
	var req struct {
		PayoutMethod      string `json:"payout_method" binding:"required"`
		ProviderAccountID string `json:"provider_account_id"`
		BankCode          string `json:"bank_code"`
		BankName          string `json:"bank_name"`
		AccountHolderName string `json:"account_holder_name"`
		AccountNumber     string `json:"account_number"` // optional; encrypted at rest
		Currency          string `json:"currency"`
		AutoPayoutEnabled bool   `json:"auto_payout_enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payout_method is required"})
		return
	}
	method := strings.ToLower(strings.TrimSpace(req.PayoutMethod))
	var acct models.WriterPayoutAccount
	err := h.DB.Where("writer_id = ?", me.ID).First(&acct).Error
	acct.WriterID = me.ID
	acct.PayoutMethod = method
	acct.ProviderAccountID = strings.TrimSpace(req.ProviderAccountID)
	acct.BankCode = strings.TrimSpace(req.BankCode)
	acct.BankName = strings.TrimSpace(req.BankName)
	acct.AccountHolderName = strings.TrimSpace(req.AccountHolderName)
	if acct.AccountHolderName == "" {
		acct.AccountHolderName = me.DisplayName
	}
	if strings.TrimSpace(req.Currency) != "" {
		acct.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))
	} else if acct.Currency == "" {
		acct.Currency = "USD"
	}
	acct.AutoPayoutEnabled = req.AutoPayoutEnabled
	acct.Verified = true

	if num := strings.TrimSpace(req.AccountNumber); num != "" {
		enc, encErr := payments.EncryptString(h.Cfg.PaymentEncryptionKey, num)
		if encErr == nil {
			acct.EncryptedAccountDetails = enc
		}
		acct.AccountNumberMasked = payments.MaskSecret(num)
	}

	if err != nil {
		h.DB.Create(&acct)
	} else {
		h.DB.Save(&acct)
	}
	c.JSON(http.StatusOK, gin.H{"payout_account": acct})
}

// ============================================================================
// ADMIN PAYMENT GATEWAYS CRUD, SETTINGS, MANUAL APPROVALS & AUTO-PAYOUT CONTROL
// ============================================================================

func (h *PaymentHandler) GetSettings(c *gin.Context) {
	s := services.GetOrInitPaymentSettings(h.DB)
	rates := map[string]float64{}
	_ = json.Unmarshal(s.ExchangeRatesJSON, &rates)
	c.JSON(http.StatusOK, gin.H{
		"settings":       s,
		"exchange_rates": rates,
	})
}

func (h *PaymentHandler) UpdateSettings(c *gin.Context) {
	s := services.GetOrInitPaymentSettings(h.DB)
	var req struct {
		PlatformFeeBps          *int               `json:"platform_fee_bps"`
		FlatFeeCents            *int               `json:"flat_fee_cents"`
		DefaultCurrency         *string            `json:"default_currency"`
		ExchangeRates           map[string]float64 `json:"exchange_rates"`
		AutoPayoutEnabled       *bool              `json:"auto_payout_enabled"`
		PayoutCadence           *string            `json:"payout_cadence"`
		PayoutHoldDays          *int               `json:"payout_hold_days"`
		MinPayoutCents          *int               `json:"min_payout_cents"`
		PlatformTreasuryName    *string            `json:"platform_treasury_name"`
		PlatformTreasuryMethod  *string            `json:"platform_treasury_method"`
		PlatformTreasuryAccount *string            `json:"platform_treasury_account"`
		AutoSweepPlatformFees   *bool              `json:"auto_sweep_platform_fees"`
		PaywallHeadline         *string            `json:"paywall_headline"`
		PaywallFooterNote       *string            `json:"paywall_footer_note"`
		AllowFreeTier           *bool              `json:"allow_free_tier"`
		AllowFoundingTier       *bool              `json:"allow_founding_tier"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid settings payload"})
		return
	}
	if req.PlatformFeeBps != nil && *req.PlatformFeeBps >= 0 && *req.PlatformFeeBps <= 5000 {
		s.PlatformFeeBps = *req.PlatformFeeBps
	}
	if req.FlatFeeCents != nil && *req.FlatFeeCents >= 0 {
		s.FlatFeeCents = *req.FlatFeeCents
	}
	if req.DefaultCurrency != nil && strings.TrimSpace(*req.DefaultCurrency) != "" {
		s.DefaultCurrency = strings.ToUpper(strings.TrimSpace(*req.DefaultCurrency))
	}
	if len(req.ExchangeRates) > 0 {
		if b, err := json.Marshal(req.ExchangeRates); err == nil {
			s.ExchangeRatesJSON = datatypes.JSON(b)
		}
	}
	if req.AutoPayoutEnabled != nil {
		s.AutoPayoutEnabled = *req.AutoPayoutEnabled
	}
	if req.PayoutCadence != nil {
		cad := strings.ToLower(strings.TrimSpace(*req.PayoutCadence))
		if cad == "instant" || cad == "daily" || cad == "weekly" || cad == "monthly" {
			s.PayoutCadence = cad
		}
	}
	if req.PayoutHoldDays != nil && *req.PayoutHoldDays >= 0 && *req.PayoutHoldDays <= 30 {
		s.PayoutHoldDays = *req.PayoutHoldDays
	}
	if req.MinPayoutCents != nil && *req.MinPayoutCents >= 0 {
		s.MinPayoutCents = *req.MinPayoutCents
	}
	if req.PlatformTreasuryName != nil {
		s.PlatformTreasuryName = strings.TrimSpace(*req.PlatformTreasuryName)
	}
	if req.PlatformTreasuryMethod != nil {
		s.PlatformTreasuryMethod = strings.TrimSpace(*req.PlatformTreasuryMethod)
	}
	if req.PlatformTreasuryAccount != nil {
		s.PlatformTreasuryAccount = strings.TrimSpace(*req.PlatformTreasuryAccount)
	}
	if req.AutoSweepPlatformFees != nil {
		s.AutoSweepPlatformFees = *req.AutoSweepPlatformFees
	}
	if req.PaywallHeadline != nil {
		s.PaywallHeadline = strings.TrimSpace(*req.PaywallHeadline)
	}
	if req.PaywallFooterNote != nil {
		s.PaywallFooterNote = strings.TrimSpace(*req.PaywallFooterNote)
	}
	if req.AllowFreeTier != nil {
		s.AllowFreeTier = *req.AllowFreeTier
	}
	if req.AllowFoundingTier != nil {
		s.AllowFoundingTier = *req.AllowFoundingTier
	}

	h.DB.Save(&s)
	h.logAudit(c, "payments.settings_updated", "payment_settings", "1", "Global Payment Gate",
		fmt.Sprintf("Platform fee=%.2f%%, auto_payout=%v (%s)", float64(s.PlatformFeeBps)/100.0, s.AutoPayoutEnabled, s.PayoutCadence))

	rates := map[string]float64{}
	_ = json.Unmarshal(s.ExchangeRatesJSON, &rates)
	c.JSON(http.StatusOK, gin.H{"settings": s, "exchange_rates": rates})
}

func (h *PaymentHandler) AdminListGateways(c *gin.Context) {
	var gateways []models.PaymentGateway
	h.DB.Order("sort_order ASC, created_at ASC").Find(&gateways)
	out := make([]gin.H, 0, len(gateways))
	for _, g := range gateways {
		out = append(out, h.toAdminGatewayDTO(g))
	}
	c.JSON(http.StatusOK, gin.H{
		"gateways":       out,
		"provider_types": payments.SupportedProviderTypes(),
	})
}

type adminGatewayUpsertReq struct {
	Code                string                       `json:"code"`
	ProviderType        string                       `json:"provider_type"`
	DisplayName         string                       `json:"display_name"`
	Description         string                       `json:"description"`
	BadgeText           string                       `json:"badge_text"`
	AccentColor         string                       `json:"accent_color"`
	LogoURL             string                       `json:"logo_url"`
	Enabled             *bool                        `json:"enabled"`
	Mode                string                       `json:"mode"` // test | live
	SortOrder           *int                         `json:"sort_order"`
	SupportsCheckout    *bool                        `json:"supports_checkout"`
	SupportsPayouts     *bool                        `json:"supports_payouts"`
	SupportsNativeSplit *bool                        `json:"supports_native_split"`
	SupportedCurrencies []string                     `json:"supported_currencies"`
	PublicConfig        *payments.GatewayPublicConfig `json:"public_config"`
	Secrets             *payments.GatewaySecrets     `json:"secrets"`
	ClearSecrets        bool                         `json:"clear_secrets"`
}

func (h *PaymentHandler) AdminCreateGateway(c *gin.Context) {
	var req adminGatewayUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid gateway payload"})
		return
	}
	ptype := strings.ToLower(strings.TrimSpace(req.ProviderType))
	if _, err := payments.GetProvider(ptype); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = strings.Title(strings.ReplaceAll(ptype, "_", " "))
	}
	code := Slugify(req.Code)
	if req.Code == "" {
		code = Slugify(displayName)
	}
	var exists int64
	h.DB.Model(&models.PaymentGateway{}).Where("code = ?", code).Count(&exists)
	if exists > 0 {
		code = code + "-" + strings.ToLower(randomHex(2))
	}

	currencies := req.SupportedCurrencies
	if len(currencies) == 0 {
		if ptype == "chapa" {
			currencies = []string{"ETB", "USD"}
		} else {
			currencies = []string{"USD"}
		}
	}
	curBytes, _ := json.Marshal(currencies)

	pub := payments.GatewayPublicConfig{}
	if req.PublicConfig != nil {
		pub = *req.PublicConfig
	}
	pubBytes, _ := json.Marshal(pub)

	encSecrets := ""
	if req.Secrets != nil {
		var err error
		encSecrets, err = payments.EncryptSecrets(h.Cfg.PaymentEncryptionKey, *req.Secrets)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encrypt gateway keys"})
			return
		}
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode != "live" {
		mode = "test"
	}
	enabled := false
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	sortOrder := 20
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	suppCheckout := true
	if req.SupportsCheckout != nil {
		suppCheckout = *req.SupportsCheckout
	}
	suppPayouts := ptype == "stripe" || ptype == "chapa" || ptype == "paypal" || ptype == "flutterwave" || ptype == "paystack" || ptype == "sandbox"
	if req.SupportsPayouts != nil {
		suppPayouts = *req.SupportsPayouts
	}
	suppSplit := ptype == "stripe" || ptype == "chapa" || ptype == "flutterwave" || ptype == "paystack" || ptype == "sandbox"
	if req.SupportsNativeSplit != nil {
		suppSplit = *req.SupportsNativeSplit
	}

	accent := strings.TrimSpace(req.AccentColor)
	if accent == "" {
		accent = "#252E5B"
	}

	gw := models.PaymentGateway{
		Code:                    code,
		ProviderType:            ptype,
		DisplayName:             displayName,
		Description:             strings.TrimSpace(req.Description),
		BadgeText:               strings.TrimSpace(req.BadgeText),
		AccentColor:             accent,
		LogoURL:                 strings.TrimSpace(req.LogoURL),
		Enabled:                 enabled,
		Mode:                    mode,
		SortOrder:               sortOrder,
		SupportsCheckout:        suppCheckout,
		SupportsPayouts:         suppPayouts,
		SupportsNativeSplit:     suppSplit,
		SupportedCurrenciesJSON: datatypes.JSON(curBytes),
		PublicConfigJSON:        datatypes.JSON(pubBytes),
		EncryptedSecrets:        encSecrets,
	}
	if err := h.DB.Create(&gw).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create payment method"})
		return
	}
	h.logAudit(c, "payment_gateway.created", "payment_gateway", gw.ID.String(), gw.DisplayName,
		fmt.Sprintf("type=%s mode=%s enabled=%v", gw.ProviderType, gw.Mode, gw.Enabled))
	c.JSON(http.StatusCreated, gin.H{"gateway": h.toAdminGatewayDTO(gw)})
}

func (h *PaymentHandler) AdminUpdateGateway(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid gateway id"})
		return
	}
	var gw models.PaymentGateway
	if err := h.DB.First(&gw, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "payment gateway not found"})
		return
	}

	var req adminGatewayUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid update payload"})
		return
	}

	if strings.TrimSpace(req.DisplayName) != "" {
		gw.DisplayName = strings.TrimSpace(req.DisplayName)
	}
	if req.Description != "" || req.PublicConfig != nil {
		gw.Description = strings.TrimSpace(req.Description)
	}
	if req.BadgeText != "" || req.PublicConfig != nil {
		gw.BadgeText = strings.TrimSpace(req.BadgeText)
	}
	if strings.TrimSpace(req.AccentColor) != "" {
		gw.AccentColor = strings.TrimSpace(req.AccentColor)
	}
	if req.Enabled != nil {
		gw.Enabled = *req.Enabled
	}
	if req.Mode == "live" || req.Mode == "test" {
		gw.Mode = req.Mode
	}
	if req.SortOrder != nil {
		gw.SortOrder = *req.SortOrder
	}
	if req.SupportsCheckout != nil {
		gw.SupportsCheckout = *req.SupportsCheckout
	}
	if req.SupportsPayouts != nil {
		gw.SupportsPayouts = *req.SupportsPayouts
	}
	if req.SupportsNativeSplit != nil {
		gw.SupportsNativeSplit = *req.SupportsNativeSplit
	}
	if len(req.SupportedCurrencies) > 0 {
		if b, err := json.Marshal(req.SupportedCurrencies); err == nil {
			gw.SupportedCurrenciesJSON = datatypes.JSON(b)
		}
	}
	if req.PublicConfig != nil {
		if b, err := json.Marshal(*req.PublicConfig); err == nil {
			gw.PublicConfigJSON = datatypes.JSON(b)
		}
	}

	// Merge or replace encrypted API keys (blank input preserves existing secret unless ClearSecrets is true!)
	if req.ClearSecrets {
		gw.EncryptedSecrets = ""
	} else if req.Secrets != nil {
		existing, _ := payments.DecryptSecrets(h.Cfg.PaymentEncryptionKey, gw.EncryptedSecrets)
		if strings.TrimSpace(req.Secrets.SecretKey) != "" {
			existing.SecretKey = strings.TrimSpace(req.Secrets.SecretKey)
		}
		if strings.TrimSpace(req.Secrets.WebhookSecret) != "" {
			existing.WebhookSecret = strings.TrimSpace(req.Secrets.WebhookSecret)
		}
		if strings.TrimSpace(req.Secrets.ClientSecret) != "" {
			existing.ClientSecret = strings.TrimSpace(req.Secrets.ClientSecret)
		}
		if strings.TrimSpace(req.Secrets.PayoutAPIKey) != "" {
			existing.PayoutAPIKey = strings.TrimSpace(req.Secrets.PayoutAPIKey)
		}
		if strings.TrimSpace(req.Secrets.EncryptionKey) != "" {
			existing.EncryptionKey = strings.TrimSpace(req.Secrets.EncryptionKey)
		}
		enc, err := payments.EncryptSecrets(h.Cfg.PaymentEncryptionKey, existing)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encrypt updated keys"})
			return
		}
		gw.EncryptedSecrets = enc
	}

	h.DB.Save(&gw)
	h.logAudit(c, "payment_gateway.updated", "payment_gateway", gw.ID.String(), gw.DisplayName,
		fmt.Sprintf("mode=%s enabled=%v payouts=%v", gw.Mode, gw.Enabled, gw.SupportsPayouts))
	c.JSON(http.StatusOK, gin.H{"gateway": h.toAdminGatewayDTO(gw)})
}

func (h *PaymentHandler) AdminDeleteGateway(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid gateway id"})
		return
	}
	var gw models.PaymentGateway
	if err := h.DB.First(&gw, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "gateway not found"})
		return
	}
	// Preserve historical checkout records by detaching FK safely
	h.DB.Model(&models.PaymentCheckout{}).Where("gateway_id = ?", id).Update("gateway_id", nil)
	h.DB.Delete(&gw)
	h.logAudit(c, "payment_gateway.deleted", "payment_gateway", id.String(), gw.DisplayName,
		fmt.Sprintf("Removed payment method (%s)", gw.Code))
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *PaymentHandler) AdminTestGateway(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid gateway id"})
		return
	}
	var gw models.PaymentGateway
	if err := h.DB.First(&gw, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "gateway not found"})
		return
	}
	secrets, _ := payments.DecryptSecrets(h.Cfg.PaymentEncryptionKey, gw.EncryptedSecrets)
	rt := payments.GatewayRuntime{
		Code:        gw.Code,
		Provider:    gw.ProviderType,
		DisplayName: gw.DisplayName,
		Mode:        gw.Mode,
		Public:      payments.ParsePublicConfig(gw.PublicConfigJSON),
		Secrets:     secrets,
	}
	prov, err := payments.GetProvider(gw.ProviderType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	now := time.Now()
	msg, testErr := prov.TestConnection(c.Request.Context(), rt)
	gw.LastTestedAt = &now
	if testErr != nil {
		gw.LastTestStatus = "Failed: " + testErr.Error()
		h.DB.Save(&gw)
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": gw.LastTestStatus, "gateway": h.toAdminGatewayDTO(gw)})
		return
	}
	gw.LastTestStatus = "OK: " + msg
	h.DB.Save(&gw)
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": gw.LastTestStatus, "gateway": h.toAdminGatewayDTO(gw)})
}

func (h *PaymentHandler) AdminListPendingCheckouts(c *gin.Context) {
	var checkouts []models.PaymentCheckout
	h.DB.Preload("Writer.Roles").Preload("Subscriber.Roles").
		Where("status = ?", "pending_review").Order("created_at DESC").Find(&checkouts)

	out := make([]gin.H, 0, len(checkouts))
	for i := range checkouts {
		ch := checkouts[i]
		out = append(out, gin.H{
			"id":                 ch.ID.String(),
			"reference":          ch.Reference,
			"gateway_code":       ch.GatewayCode,
			"gateway_name":       ch.GatewayName,
			"tier":               ch.Tier,
			"currency":           ch.Currency,
			"amount_minor":       ch.AmountMinor,
			"amount_usd_cents":   ch.AmountUSDCents,
			"manual_reference":   ch.ManualReference,
			"manual_receipt_url": ch.ManualReceiptURL,
			"status":             ch.Status,
			"writer":             ToUserDTO(h.Cfg, &ch.Writer, false),
			"subscriber":         ToUserDTO(h.Cfg, &ch.Subscriber, true),
			"created_at":         ch.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"pending": out})
}

func (h *PaymentHandler) AdminApproveCheckout(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid checkout id"})
		return
	}
	var ch models.PaymentCheckout
	if err := h.DB.First(&ch, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "checkout not found"})
		return
	}
	admin := middleware.GetUser(c)
	if admin != nil {
		h.DB.Model(&ch).Updates(map[string]interface{}{"reviewed_by": admin.ID, "review_note": "Approved by admin"})
	}
	fulfilled, _, _, err := services.FulfillCheckout(c.Request.Context(), h.DB, h.Cfg, ch.Reference, ch.ManualReference)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.logAudit(c, "payment.manual_approved", "payment_checkout", ch.ID.String(), ch.Reference,
		fmt.Sprintf("Approved %s transfer (%s)", ch.GatewayName, ch.ManualReference))
	c.JSON(http.StatusOK, gin.H{"checkout": fulfilled})
}

func (h *PaymentHandler) AdminRejectCheckout(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid checkout id"})
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	var ch models.PaymentCheckout
	if err := h.DB.First(&ch, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "checkout not found"})
		return
	}
	admin := middleware.GetUser(c)
	updates := map[string]interface{}{
		"status":      "failed",
		"review_note": strings.TrimSpace(req.Reason),
	}
	if admin != nil {
		updates["reviewed_by"] = admin.ID
	}
	h.DB.Model(&ch).Updates(updates)
	h.logAudit(c, "payment.manual_rejected", "payment_checkout", ch.ID.String(), ch.Reference, req.Reason)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *PaymentHandler) AdminRunPayoutSweep(c *gin.Context) {
	summary, err := services.RunPayoutSweep(c.Request.Context(), h.DB, h.Cfg, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.logAudit(c, "payouts.auto_sweep_triggered", "payout_worker", "sweep", "Automated Payout Sweep",
		fmt.Sprintf("Paid %d writers ($%.2f), platform swept $%.2f",
			summary.WritersPaid, float64(summary.WriterTotalCents)/100.0, float64(summary.PlatformSweptCents)/100.0))
	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

func (h *PaymentHandler) AdminRetryPayout(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payout id"})
		return
	}
	var po models.WriterPayout
	if err := h.DB.First(&po, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "payout not found"})
		return
	}
	// Mark old failed row deleted/superseded so RunPayoutSweep re-attempts cleanly
	h.DB.Delete(&po)
	summary, err := services.RunPayoutSweep(c.Request.Context(), h.DB, h.Cfg, &po.WriterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.logAudit(c, "payout.retried", "writer_payout", id.String(), po.WriterID.String(), "Retried failed writer payout")
	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

// AdminPlatformRevenue returns OUR platform payout/treasury ledger + automated writer payout history.
func (h *PaymentHandler) AdminPlatformRevenue(c *gin.Context) {
	settings := services.GetOrInitPaymentSettings(h.DB)

	var totalGross, totalFees, totalWriterNet int64
	h.DB.Model(&models.SubscriptionTransaction{}).Where("status = ?", "succeeded").
		Select("COALESCE(SUM(gross_cents),0)").Scan(&totalGross)
	h.DB.Model(&models.SubscriptionTransaction{}).Where("status = ?", "succeeded").
		Select("COALESCE(SUM(platform_fee_cents),0)").Scan(&totalFees)
	h.DB.Model(&models.SubscriptionTransaction{}).Where("status = ?", "succeeded").
		Select("COALESCE(SUM(writer_net_cents),0)").Scan(&totalWriterNet)

	var platformSettled int64
	h.DB.Model(&models.PlatformSettlement{}).Where("status = ?", "settled").
		Select("COALESCE(SUM(amount_cents),0)").Scan(&platformSettled)
	platformAvailable := int(totalFees - platformSettled)
	if platformAvailable < 0 {
		platformAvailable = 0
	}

	var writerPaid, writerFailedCnt int64
	h.DB.Model(&models.WriterPayout{}).Where("status = ?", "paid").
		Select("COALESCE(SUM(amount_cents),0)").Scan(&writerPaid)
	h.DB.Model(&models.WriterPayout{}).Where("status = ?", "failed").Count(&writerFailedCnt)

	var settlements []models.PlatformSettlement
	h.DB.Order("created_at DESC").Limit(40).Find(&settlements)

	var writerPayouts []models.WriterPayout
	h.DB.Preload("Writer.Roles").Order("created_at DESC").Limit(50).Find(&writerPayouts)
	wpOut := make([]gin.H, 0, len(writerPayouts))
	for i := range writerPayouts {
		p := writerPayouts[i]
		wpOut = append(wpOut, gin.H{
			"id":                   p.ID.String(),
			"writer":               ToUserDTO(h.Cfg, &p.Writer, false),
			"amount_cents":         p.AmountCents,
			"mode":                 p.Mode,
			"gateway_code":         p.GatewayCode,
			"destination_summary":  p.DestinationSummary,
			"provider_transfer_id": p.ProviderTransferID,
			"status":               p.Status,
			"failure_reason":       p.FailureReason,
			"period_label":         p.PeriodLabel,
			"paid_at":              p.PaidAt,
			"created_at":           p.CreatedAt,
		})
	}

	// Revenue breakdown by gateway
	var byGateway []struct {
		GatewayCode string `json:"gateway_code"`
		GatewayName string `json:"gateway_name"`
		TxCount     int    `json:"tx_count"`
		GrossCents  int    `json:"gross_cents"`
		FeeCents    int    `json:"fee_cents"`
		NetCents    int    `json:"net_cents"`
	}
	h.DB.Model(&models.SubscriptionTransaction{}).
		Select("gateway_code, MAX(gateway_name) as gateway_name, COUNT(*) as tx_count, COALESCE(SUM(gross_cents),0) as gross_cents, COALESCE(SUM(platform_fee_cents),0) as fee_cents, COALESCE(SUM(writer_net_cents),0) as net_cents").
		Where("status = ?", "succeeded").
		Group("gateway_code").Scan(&byGateway)

	c.JSON(http.StatusOK, gin.H{
		"summary": gin.H{
			"total_gross_cents":        totalGross,
			"platform_fees_earned":     totalFees,
			"platform_settled_cents":   platformSettled,
			"platform_available_cents": platformAvailable,
			"writer_net_earned_cents":  totalWriterNet,
			"writer_paid_out_cents":    writerPaid,
			"writer_pending_cents":     maxInt(0, int(totalWriterNet-writerPaid)),
			"writer_failed_payouts":    writerFailedCnt,
			"treasury_name":            settings.PlatformTreasuryName,
			"treasury_account":         settings.PlatformTreasuryAccount,
			"auto_payout_enabled":      settings.AutoPayoutEnabled,
			"payout_cadence":           settings.PayoutCadence,
		},
		"by_gateway":     byGateway,
		"settlements":    settlements,
		"writer_payouts": wpOut,
	})
}

func (h *PaymentHandler) AdminSweepPlatformRevenue(c *gin.Context) {
	swept, st := services.SweepPlatformFees(h.DB, "manual_sweep")
	if swept <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no unsettled platform fee balance to sweep"})
		return
	}
	h.logAudit(c, "platform.revenue_swept", "platform_settlement", st.ID.String(), st.DestinationLabel,
		fmt.Sprintf("Swept $%.2f platform fees to treasury", float64(swept)/100.0))
	c.JSON(http.StatusOK, gin.H{"swept_cents": swept, "settlement": st})
}

func (h *PaymentHandler) AdminListWebhooks(c *gin.Context) {
	var events []models.PaymentWebhookEvent
	h.DB.Order("received_at DESC").Limit(50).Find(&events)
	c.JSON(http.StatusOK, gin.H{"webhooks": events})
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
