package handlers

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/services"
	"gorm.io/gorm"
)

type SubscriptionHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func (h *SubscriptionHandler) GetWriterPlan(c *gin.Context) {
	username := strings.ToLower(strings.TrimSpace(c.Param("username")))
	var writer models.User
	if err := h.DB.Preload("Roles").Where("username = ?", username).First(&writer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "writer not found"})
		return
	}

	plan := GetOrDefaultWriterPlan(h.DB, writer)
	var totalSubs, paidSubs int64
	h.DB.Model(&models.WriterSubscription{}).
		Where("writer_id = ? AND status = ?", writer.ID, "active").
		Count(&totalSubs)
	h.DB.Model(&models.WriterSubscription{}).
		Where("writer_id = ? AND status = ? AND tier IN ?", writer.ID, "active", []string{"monthly", "annual", "founding"}).
		Count(&paidSubs)

	var mySub *models.WriterSubscription
	if me := middleware.GetUser(c); me != nil {
		var sub models.WriterSubscription
		if err := h.DB.Where("writer_id = ? AND subscriber_id = ? AND status = ?", writer.ID, me.ID, "active").First(&sub).Error; err == nil {
			mySub = &sub
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"writer":             ToUserDTO(h.Cfg, &writer, false),
		"plan":               plan,
		"total_subscribers":  totalSubs,
		"paid_subscribers":   paidSubs,
		"subscription":       mySub,
	})
}

func (h *SubscriptionHandler) SubscribeToWriter(c *gin.Context) {
	me := middleware.GetUser(c)
	username := strings.ToLower(strings.TrimSpace(c.Param("username")))

	var writer models.User
	if err := h.DB.Preload("Roles").Where("username = ?", username).First(&writer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "writer not found"})
		return
	}
	if writer.ID == me.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "you cannot subscribe to yourself"})
		return
	}

	var req struct {
		Tier            string  `json:"tier" binding:"required"` // free | monthly | annual | founding
		SourceArticleID *string `json:"source_article_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "subscription tier is required"})
		return
	}

	tier := strings.ToLower(strings.TrimSpace(req.Tier))
	if tier != "free" && tier != "monthly" && tier != "annual" && tier != "founding" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tier: choose free, monthly, annual, or founding"})
		return
	}

	plan := GetOrDefaultWriterPlan(h.DB, writer)
	priceCents := 0
	var periodEnd *time.Time
	now := time.Now()
	switch tier {
	case "monthly":
		priceCents = plan.MonthlyPriceCents
		if priceCents <= 0 {
			priceCents = 500
		}
		pe := now.AddDate(0, 1, 0)
		periodEnd = &pe
	case "annual":
		priceCents = plan.AnnualPriceCents
		if priceCents <= 0 {
			priceCents = 5000
		}
		pe := now.AddDate(1, 0, 0)
		periodEnd = &pe
	case "founding":
		priceCents = plan.FoundingPriceCents
		if priceCents <= 0 {
			priceCents = 15000
		}
		pe := now.AddDate(1, 0, 0)
		periodEnd = &pe
	}

	if priceCents > 0 {
		var sandboxGW models.PaymentGateway
		if err := h.DB.Where("code = ? AND enabled = true", "sandbox").First(&sandboxGW).Error; err != nil {
			c.JSON(http.StatusPaymentRequired, gin.H{
				"error": "Paid subscriptions must be completed via an active payment gateway (/api/v1/payments/checkout).",
			})
			return
		}
	}

	var srcArticleUUID *uuid.UUID
	if req.SourceArticleID != nil && *req.SourceArticleID != "" {
		if uid, err := uuid.Parse(*req.SourceArticleID); err == nil {
			srcArticleUUID = &uid
		}
	}

	var sub models.WriterSubscription
	var txn *models.SubscriptionTransaction

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Where("writer_id = ? AND subscriber_id = ?", writer.ID, me.ID).First(&sub).Error
		if err != nil {
			sub = models.WriterSubscription{
				WriterID:         writer.ID,
				SubscriberID:     me.ID,
				Tier:             tier,
				Status:           "active",
				PriceCents:       priceCents,
				SourceArticleID:  srcArticleUUID,
				StartedAt:        now,
				CurrentPeriodEnd: periodEnd,
			}
			if err := tx.Create(&sub).Error; err != nil {
				return err
			}
		} else {
			sub.Tier = tier
			sub.Status = "active"
			sub.PriceCents = priceCents
			sub.CanceledAt = nil
			sub.CurrentPeriodEnd = periodEnd
			if srcArticleUUID != nil && sub.SourceArticleID == nil {
				sub.SourceArticleID = srcArticleUUID
			}
			if err := tx.Save(&sub).Error; err != nil {
				return err
			}
		}

		// Record transaction for paid tiers using Admin-configured platform fee settings
		if priceCents > 0 {
			settings := services.GetOrInitPaymentSettings(tx)
			fee, net := services.ComputeFeeSplit(priceCents, settings.PlatformFeeBps, settings.FlatFeeCents)
			cleared := now.AddDate(0, 0, settings.PayoutHoldDays)
			t := models.SubscriptionTransaction{
				SubscriptionID:   sub.ID,
				WriterID:         writer.ID,
				SubscriberID:     me.ID,
				ArticleID:        srcArticleUUID,
				Tier:             tier,
				GatewayCode:      "sandbox",
				GatewayName:      "Sandbox Demo",
				Currency:         "USD",
				SplitMode:        "platform_collect",
				GrossCents:       priceCents,
				PlatformFeeCents: fee,
				WriterNetCents:   net,
				Status:           "succeeded",
				ClearedAt:        &cleared,
				CreatedAt:        now,
			}
			if err := tx.Create(&t).Error; err != nil {
				return err
			}
			txn = &t
		}

		// Auto-follow the writer so their stories appear in Following feed
		tx.FirstOrCreate(&models.Follow{FollowerID: me.ID, FollowingID: writer.ID})
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not activate subscription"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subscription": sub,
		"transaction":  txn,
		"message":      "Subscribed to " + writer.DisplayName,
	})
}

func (h *SubscriptionHandler) UnsubscribeFromWriter(c *gin.Context) {
	me := middleware.GetUser(c)
	username := strings.ToLower(strings.TrimSpace(c.Param("username")))

	var writer models.User
	if err := h.DB.Where("username = ?", username).First(&writer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "writer not found"})
		return
	}

	now := time.Now()
	h.DB.Model(&models.WriterSubscription{}).
		Where("writer_id = ? AND subscriber_id = ? AND status = ?", writer.ID, me.ID, "active").
		Updates(map[string]interface{}{
			"status":      "canceled",
			"canceled_at": &now,
		})

	c.JSON(http.StatusOK, gin.H{"ok": true, "status": "canceled"})
}

func (h *SubscriptionHandler) UpdateWriterPlan(c *gin.Context) {
	me := middleware.GetUser(c)
	var req struct {
		Enabled            bool   `json:"enabled"`
		Tagline            string `json:"tagline"`
		BenefitsText       string `json:"benefits_text"`
		MonthlyPriceCents  int    `json:"monthly_price_cents"`
		AnnualPriceCents   int    `json:"annual_price_cents"`
		FoundingPriceCents int    `json:"founding_price_cents"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid plan settings"})
		return
	}
	if req.MonthlyPriceCents < 100 {
		req.MonthlyPriceCents = 500
	}
	if req.AnnualPriceCents < 500 {
		req.AnnualPriceCents = req.MonthlyPriceCents * 10
	}
	if req.FoundingPriceCents < req.AnnualPriceCents {
		req.FoundingPriceCents = req.AnnualPriceCents * 2
	}

	var plan models.WriterSubscriptionPlan
	err := h.DB.Where("writer_id = ?", me.ID).First(&plan).Error
	plan.WriterID = me.ID
	plan.Enabled = req.Enabled
	plan.Tagline = strings.TrimSpace(req.Tagline)
	plan.BenefitsText = strings.TrimSpace(req.BenefitsText)
	plan.MonthlyPriceCents = req.MonthlyPriceCents
	plan.AnnualPriceCents = req.AnnualPriceCents
	plan.FoundingPriceCents = req.FoundingPriceCents
	plan.Currency = "USD"

	if err != nil {
		h.DB.Create(&plan)
	} else {
		h.DB.Save(&plan)
	}
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

func (h *SubscriptionHandler) GetWriterAnalytics(c *gin.Context) {
	me := middleware.GetUser(c)
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	if days != 7 && days != 30 && days != 90 {
		days = 30
	}
	payload := BuildWriterAnalyticsPayload(h.DB, h.Cfg, me.ID, days)
	c.JSON(http.StatusOK, payload)
}

func (h *SubscriptionHandler) GetWriterEarnings(c *gin.Context) {
	me := middleware.GetUser(c)
	payload := BuildWriterEarningsPayload(h.DB, h.Cfg, me.ID)
	c.JSON(http.StatusOK, payload)
}

// BuildWriterAnalyticsPayload computes Substack-style analytics for any writerID (used by Studio & Admin).
func BuildWriterAnalyticsPayload(db *gorm.DB, cfg *config.Config, writerID uuid.UUID, days int) gin.H {
	var articles []models.Article
	db.Preload("Topics").Where("author_id = ?", writerID).Order("COALESCE(published_at, created_at) DESC").Find(&articles)

	var subs []models.WriterSubscription
	db.Preload("Subscriber.Roles").Preload("SourceArticle").
		Where("writer_id = ?", writerID).Order("started_at DESC").Find(&subs)

	var txns []models.SubscriptionTransaction
	db.Where("writer_id = ? AND status = ?", writerID, "succeeded").Order("created_at DESC").Find(&txns)

	// Comment counts per article
	articleIDs := make([]uuid.UUID, 0, len(articles))
	for _, a := range articles {
		articleIDs = append(articleIDs, a.ID)
	}
	commentCounts := map[uuid.UUID]int{}
	if len(articleIDs) > 0 {
		var rows []struct {
			ArticleID uuid.UUID
			Cnt       int
		}
		db.Model(&models.Comment{}).
			Select("article_id, COUNT(*) as cnt").
			Where("article_id IN ? AND deleted_at IS NULL", articleIDs).
			Group("article_id").Scan(&rows)
		for _, r := range rows {
			commentCounts[r.ArticleID] = r.Cnt
		}
	}

	// Attribution maps: articleID -> free signups, paid conversions, revenue cents
	artFreeSignups := map[uuid.UUID]int{}
	artPaidConv := map[uuid.UUID]int{}
	artRevenue := map[uuid.UUID]int{}
	subLTV := map[uuid.UUID]int{}

	for _, t := range txns {
		subLTV[t.SubscriberID] += t.GrossCents
		if t.ArticleID != nil {
			artRevenue[*t.ArticleID] += t.GrossCents
		}
	}

	freeSubs, paidSubs, foundingSubs, canceledSubs := 0, 0, 0, 0
	mrrCents, arrCents := 0, 0
	subscriberRows := make([]gin.H, 0, len(subs))

	for i := range subs {
		s := subs[i]
		if s.SourceArticleID != nil {
			if s.Tier == "free" {
				artFreeSignups[*s.SourceArticleID]++
			} else {
				artPaidConv[*s.SourceArticleID]++
			}
		}
		if s.Status == "canceled" {
			canceledSubs++
		} else {
			if s.Tier == "free" {
				freeSubs++
			} else {
				paidSubs++
				if s.Tier == "founding" {
					foundingSubs++
				}
				mrrCents += ComputeMonthlyCents(s.Tier, s.PriceCents)
				arrCents += ComputeAnnualizedCents(s.Tier, s.PriceCents)
			}
		}
		srcTitle := ""
		if s.SourceArticle != nil {
			srcTitle = s.SourceArticle.Title
		}
		subscriberRows = append(subscriberRows, gin.H{
			"id":                   s.ID.String(),
			"user":                 ToUserDTO(cfg, &s.Subscriber, true),
			"tier":                 s.Tier,
			"status":               s.Status,
			"price_cents":          s.PriceCents,
			"ltv_cents":            subLTV[s.SubscriberID],
			"started_at":           s.StartedAt,
			"canceled_at":          s.CanceledAt,
			"source_article_title": srcTitle,
		})
	}

	totalActiveSubs := freeSubs + paidSubs
	conversionRate := 0.0
	if totalActiveSubs > 0 {
		conversionRate = math.Round((float64(paidSubs)/float64(totalActiveSubs))*1000) / 10
	}

	totalViews, totalReactions, totalPDFDownloads := 0, 0, 0
	postRows := make([]gin.H, 0, len(articles))
	for _, a := range articles {
		totalViews += a.ViewsCount
		totalReactions += a.ReactionsCount
		totalPDFDownloads += a.PDFDownloadsCount

		engRate := 0.0
		if a.ViewsCount > 0 {
			engRate = math.Round((float64(a.ReactionsCount+commentCounts[a.ID]+a.PDFDownloadsCount)/float64(a.ViewsCount))*1000) / 10
		}
		postRows = append(postRows, gin.H{
			"id":                  a.ID.String(),
			"slug":                a.Slug,
			"title":               a.Title,
			"category":            a.Category,
			"status":              a.Status,
			"audience":            a.Audience,
			"is_featured":         a.IsFeatured,
			"views_count":         a.ViewsCount,
			"reactions_count":     a.ReactionsCount,
			"comments_count":      commentCounts[a.ID],
			"pdf_downloads_count": a.PDFDownloadsCount,
			"engagement_rate":     engRate,
			"free_signups":        artFreeSignups[a.ID],
			"paid_conversions":    artPaidConv[a.ID],
			"revenue_cents":       artRevenue[a.ID],
			"published_at":        a.PublishedAt,
			"created_at":          a.CreatedAt,
		})
	}

	avgEngagement := 0.0
	if totalViews > 0 {
		avgEngagement = math.Round((float64(totalReactions+totalPDFDownloads)/float64(totalViews))*1000) / 10
	}

	// Build daily time-series over the requested window (Substack growth & revenue chart)
	type dayBucket struct {
		Date         string `json:"date"`
		Views        int    `json:"views"`
		NewSubs      int    `json:"new_subs"`
		PaidSubs     int    `json:"paid_subs"`
		RevenueCents int    `json:"revenue_cents"`
		PDFDownloads int    `json:"pdf_downloads"`
	}
	now := time.Now().UTC()
	startDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	buckets := make([]dayBucket, days)
	idxByDate := make(map[string]int, days)
	for i := 0; i < days; i++ {
		d := startDay.AddDate(0, 0, i).Format("2006-01-02")
		buckets[i] = dayBucket{Date: d}
		idxByDate[d] = i
	}

	// Attribute article views & PDF downloads smoothly across days since publish (or publish date)
	for _, a := range articles {
		if a.Status != "published" {
			continue
		}
		pub := a.CreatedAt.UTC()
		if a.PublishedAt != nil {
			pub = a.PublishedAt.UTC()
		}
		pubDate := pub.Format("2006-01-02")
		if idx, ok := idxByDate[pubDate]; ok {
			// Spread views across publish day and the next few days for realistic Substack read curve
			span := days - idx
			if span > 5 {
				span = 5
			}
			weights := []float64{0.44, 0.24, 0.14, 0.10, 0.08}
			wSum := 0.0
			for k := 0; k < span; k++ {
				wSum += weights[k]
			}
			for k := 0; k < span; k++ {
				share := weights[k] / wSum
				buckets[idx+k].Views += int(math.Round(float64(a.ViewsCount) * share))
				buckets[idx+k].PDFDownloads += int(math.Round(float64(a.PDFDownloadsCount) * share))
			}
		} else if pub.Before(startDay) && days > 0 {
			// Evergreen tail reads spread lightly across window
			perDay := a.ViewsCount / (days * 3)
			if perDay > 0 {
				for i := 0; i < days; i += 3 {
					buckets[i].Views += perDay
				}
			}
		}
	}

	for _, s := range subs {
		d := s.StartedAt.UTC().Format("2006-01-02")
		if idx, ok := idxByDate[d]; ok {
			buckets[idx].NewSubs++
			if s.Tier != "free" {
				buckets[idx].PaidSubs++
			}
		}
	}
	for _, t := range txns {
		d := t.CreatedAt.UTC().Format("2006-01-02")
		if idx, ok := idxByDate[d]; ok {
			buckets[idx].RevenueCents += t.GrossCents
		}
	}

	return gin.H{
		"days": days,
		"funnel": gin.H{
			"total_subscribers":    totalActiveSubs,
			"free_subscribers":     freeSubs,
			"paid_subscribers":     paidSubs,
			"founding_subscribers": foundingSubs,
			"canceled_subscribers": canceledSubs,
			"conversion_rate":      conversionRate,
			"mrr_cents":            mrrCents,
			"arr_cents":            arrCents,
			"total_views":          totalViews,
			"total_reactions":      totalReactions,
			"total_pdf_downloads":  totalPDFDownloads,
			"avg_engagement_rate":  avgEngagement,
		},
		"series":      buckets,
		"posts":       postRows,
		"subscribers": subscriberRows,
	}
}

// BuildWriterEarningsPayload computes Substack-style ARR, MRR, fee breakdown, transactions & payouts.
func BuildWriterEarningsPayload(db *gorm.DB, cfg *config.Config, writerID uuid.UUID) gin.H {
	var writer models.User
	db.Preload("Roles").First(&writer, "id = ?", writerID)
	plan := GetOrDefaultWriterPlan(db, writer)

	var subs []models.WriterSubscription
	db.Where("writer_id = ? AND status = ?", writerID, "active").Find(&subs)

	mrrCents, arrCents, paidSubs, freeSubs := 0, 0, 0, 0
	for _, s := range subs {
		if s.Tier == "free" {
			freeSubs++
		} else {
			paidSubs++
			mrrCents += ComputeMonthlyCents(s.Tier, s.PriceCents)
			arrCents += ComputeAnnualizedCents(s.Tier, s.PriceCents)
		}
	}

	var txns []models.SubscriptionTransaction
	db.Preload("Subscriber.Roles").Preload("Article").
		Where("writer_id = ?", writerID).Order("created_at DESC").Limit(100).Find(&txns)

	grossCents, feeCents, netCents := 0, 0, 0
	txnRows := make([]gin.H, 0, len(txns))
	for i := range txns {
		t := txns[i]
		if t.Status == "succeeded" {
			grossCents += t.GrossCents
			feeCents += t.PlatformFeeCents
			netCents += t.WriterNetCents
		}
		artTitle := ""
		if t.Article != nil {
			artTitle = t.Article.Title
		}
		txnRows = append(txnRows, gin.H{
			"id":                 t.ID.String(),
			"subscriber":         ToUserDTO(cfg, &t.Subscriber, true),
			"tier":               t.Tier,
			"gateway_code":       t.GatewayCode,
			"gateway_name":       t.GatewayName,
			"currency":           t.Currency,
			"split_mode":         t.SplitMode,
			"gross_cents":        t.GrossCents,
			"platform_fee_cents": t.PlatformFeeCents,
			"writer_net_cents":   t.WriterNetCents,
			"status":             t.Status,
			"article_title":      artTitle,
			"created_at":         t.CreatedAt,
		})
	}

	var payouts []models.WriterPayout
	db.Where("writer_id = ?", writerID).Order("created_at DESC").Find(&payouts)
	paidOutCents := 0
	for _, p := range payouts {
		if p.Status == "paid" {
			paidOutCents += p.AmountCents
		}
	}
	pendingPayoutCents := netCents - paidOutCents
	if pendingPayoutCents < 0 {
		pendingPayoutCents = 0
	}

	settings := services.GetOrInitPaymentSettings(db)
	var payoutAcct models.WriterPayoutAccount
	if err := db.Where("writer_id = ?", writerID).First(&payoutAcct).Error; err != nil {
		payoutAcct = models.WriterPayoutAccount{
			WriterID:          writerID,
			PayoutMethod:      "sandbox",
			AccountHolderName: writer.DisplayName,
			Currency:          "USD",
			AutoPayoutEnabled: true,
			Verified:          true,
		}
	}

	return gin.H{
		"plan":           plan,
		"payout_account": payoutAcct,
		"summary": gin.H{
			"arr_cents":            arrCents,
			"mrr_cents":            mrrCents,
			"lifetime_gross_cents": grossCents,
			"lifetime_fee_cents":   feeCents,
			"lifetime_net_cents":   netCents,
			"paid_out_cents":       paidOutCents,
			"pending_payout_cents": pendingPayoutCents,
			"paid_subscribers":     paidSubs,
			"free_subscribers":     freeSubs,
			"platform_fee_percent": float64(settings.PlatformFeeBps) / 100.0,
			"auto_payout_enabled":  settings.AutoPayoutEnabled,
			"payout_cadence":       settings.PayoutCadence,
			"min_payout_cents":     settings.MinPayoutCents,
		},
		"transactions": txnRows,
		"payouts":      payouts,
	}
}
