package handlers

import (
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/middleware"
	"github.com/tibeb/backend/internal/models"
	"gorm.io/gorm"
)

type AdminHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func (h *AdminHandler) logAudit(c *gin.Context, action, targetType, targetID, targetLabel, details string) {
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

// Stats keeps backwards-compatible simple counts for health/legacy checks.
func (h *AdminHandler) Stats(c *gin.Context) {
	var users, articles, circles, threads, exports, templates int64
	h.DB.Model(&models.User{}).Count(&users)
	h.DB.Model(&models.Article{}).Count(&articles)
	h.DB.Model(&models.Circle{}).Count(&circles)
	h.DB.Model(&models.DiscussionThread{}).Count(&threads)
	h.DB.Model(&models.NewsletterExport{}).Count(&exports)
	h.DB.Model(&models.PDFTemplate{}).Count(&templates)

	c.JSON(http.StatusOK, gin.H{
		"stats": gin.H{
			"users":     users,
			"articles":  articles,
			"circles":   circles,
			"threads":   threads,
			"exports":   exports,
			"templates": templates,
		},
	})
}

// Overview returns Medium + Substack inspired executive KPIs, daily time-series, topic performance, and leaderboards.
func (h *AdminHandler) Overview(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	if days != 7 && days != 30 && days != 90 {
		days = 30
	}

	var users []models.User
	h.DB.Preload("Roles").Find(&users)

	var articles []models.Article
	h.DB.Preload("Author.Roles").Preload("Topics").Find(&articles)

	var subs []models.WriterSubscription
	h.DB.Find(&subs)

	var txns []models.SubscriptionTransaction
	h.DB.Where("status = ?", "succeeded").Find(&txns)

	var payouts []models.WriterPayout
	h.DB.Where("status = ?", "paid").Find(&payouts)

	var exports []models.NewsletterExport
	h.DB.Find(&exports)

	var circlesCount, threadsCount, commentsCount, highlightsCount, activeSessions, templatesCount, customTemplatesCount int64
	h.DB.Model(&models.Circle{}).Count(&circlesCount)
	h.DB.Model(&models.DiscussionThread{}).Count(&threadsCount)
	h.DB.Model(&models.Comment{}).Where("deleted_at IS NULL").Count(&commentsCount)
	h.DB.Model(&models.Highlight{}).Count(&highlightsCount)
	h.DB.Model(&models.Session{}).Where("revoked_at IS NULL AND expires_at > ?", time.Now()).Count(&activeSessions)
	h.DB.Model(&models.PDFTemplate{}).Count(&templatesCount)
	h.DB.Model(&models.PDFTemplate{}).Where("is_system_preset = false").Count(&customTemplatesCount)

	// User breakdown
	writersCount, curatorsCount, verifiedCount, suspendedCount, onboardedCount := 0, 0, 0, 0, 0
	for i := range users {
		u := users[i]
		if u.EmailVerifiedAt != nil {
			verifiedCount++
		}
		if u.IsSuspended {
			suspendedCount++
		}
		if u.OnboardingCompleted {
			onboardedCount++
		}
		for _, r := range u.Roles {
			if r.Role == models.RoleWriter {
				writersCount++
			}
			if r.Role == models.RoleCurator {
				curatorsCount++
			}
		}
	}

	// Article breakdown & totals
	publishedCount, draftCount, scheduledCount, archivedCount, featuredCount, paidPostsCount := 0, 0, 0, 0, 0, 0
	totalViews, totalReactions, totalPDFDownloads := 0, 0, 0

	type topicAgg struct {
		ID           string `json:"id"`
		Slug         string `json:"slug"`
		Name         string `json:"name"`
		Articles     int    `json:"articles_count"`
		Views        int    `json:"views_count"`
		PDFDownloads int    `json:"pdf_downloads_count"`
		Followers    int    `json:"followers_count"`
	}
	var allTopics []models.Topic
	h.DB.Order("name ASC").Find(&allTopics)
	topicMap := map[uuid.UUID]*topicAgg{}
	for _, t := range allTopics {
		topicMap[t.ID] = &topicAgg{ID: t.ID.String(), Slug: t.Slug, Name: t.Name}
	}
	var topicFollowerRows []struct {
		TopicID uuid.UUID
		Cnt     int
	}
	h.DB.Model(&models.UserTopic{}).Select("topic_id, COUNT(*) as cnt").Group("topic_id").Scan(&topicFollowerRows)
	for _, r := range topicFollowerRows {
		if ta, ok := topicMap[r.TopicID]; ok {
			ta.Followers = r.Cnt
		}
	}

	for _, a := range articles {
		switch a.Status {
		case "published":
			publishedCount++
		case "draft":
			draftCount++
		case "scheduled":
			scheduledCount++
		case "archived":
			archivedCount++
		}
		if a.IsFeatured {
			featuredCount++
		}
		if a.Audience == "paid" {
			paidPostsCount++
		}
		totalViews += a.ViewsCount
		totalReactions += a.ReactionsCount
		totalPDFDownloads += a.PDFDownloadsCount

		for _, t := range a.Topics {
			if ta, ok := topicMap[t.ID]; ok {
				ta.Articles++
				ta.Views += a.ViewsCount
				ta.PDFDownloads += a.PDFDownloadsCount
			}
		}
	}

	// Revenue & Subscriptions breakdown
	activeFreeSubs, activePaidSubs, foundingSubs, canceledSubs := 0, 0, 0, 0
	platformMRR, platformARR := 0, 0
	for _, s := range subs {
		if s.Status == "canceled" {
			canceledSubs++
			continue
		}
		if s.Tier == "free" {
			activeFreeSubs++
		} else {
			activePaidSubs++
			if s.Tier == "founding" {
				foundingSubs++
			}
			platformMRR += ComputeMonthlyCents(s.Tier, s.PriceCents)
			platformARR += ComputeAnnualizedCents(s.Tier, s.PriceCents)
		}
	}

	gmvCents, platformFeeCents, writerNetCents, paidOutCents := 0, 0, 0, 0
	for _, t := range txns {
		gmvCents += t.GrossCents
		platformFeeCents += t.PlatformFeeCents
		writerNetCents += t.WriterNetCents
	}
	for _, p := range payouts {
		paidOutCents += p.AmountCents
	}
	pendingPayoutsCents := writerNetCents - paidOutCents
	if pendingPayoutsCents < 0 {
		pendingPayoutsCents = 0
	}

	conversionRate := 0.0
	if activeFreeSubs+activePaidSubs > 0 {
		conversionRate = math.Round((float64(activePaidSubs)/float64(activeFreeSubs+activePaidSubs))*1000) / 10
	}
	engagementRate := 0.0
	if totalViews > 0 {
		engagementRate = math.Round((float64(totalReactions+int(commentsCount)+totalPDFDownloads)/float64(totalViews))*1000) / 10
	}

	// Daily Time-Series over window
	type dayPoint struct {
		Date         string `json:"date"`
		RevenueCents int    `json:"revenue_cents"`
		Views        int    `json:"views"`
		NewUsers     int    `json:"new_users"`
		NewPosts     int    `json:"new_posts"`
		PaidSubs     int    `json:"paid_subs"`
		PDFDownloads int    `json:"pdf_downloads"`
	}
	now := time.Now().UTC()
	startDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	series := make([]dayPoint, days)
	idxByDate := make(map[string]int, days)
	for i := 0; i < days; i++ {
		d := startDay.AddDate(0, 0, i).Format("2006-01-02")
		series[i] = dayPoint{Date: d}
		idxByDate[d] = i
	}

	for _, u := range users {
		if idx, ok := idxByDate[u.CreatedAt.UTC().Format("2006-01-02")]; ok {
			series[idx].NewUsers++
		}
	}
	for _, a := range articles {
		if a.Status != "published" {
			continue
		}
		pub := a.CreatedAt.UTC()
		if a.PublishedAt != nil {
			pub = a.PublishedAt.UTC()
		}
		if idx, ok := idxByDate[pub.Format("2006-01-02")]; ok {
			series[idx].NewPosts++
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
				series[idx+k].Views += int(math.Round(float64(a.ViewsCount) * share))
				series[idx+k].PDFDownloads += int(math.Round(float64(a.PDFDownloadsCount) * share))
			}
		}
	}
	for _, s := range subs {
		if s.Tier != "free" {
			if idx, ok := idxByDate[s.StartedAt.UTC().Format("2006-01-02")]; ok {
				series[idx].PaidSubs++
			}
		}
	}
	for _, t := range txns {
		if idx, ok := idxByDate[t.CreatedAt.UTC().Format("2006-01-02")]; ok {
			series[idx].RevenueCents += t.GrossCents
		}
	}
	for _, ex := range exports {
		if idx, ok := idxByDate[ex.CreatedAt.UTC().Format("2006-01-02")]; ok {
			series[idx].PDFDownloads++
		}
	}

	// Topic performance sorted by views
	topicList := make([]*topicAgg, 0, len(topicMap))
	for _, ta := range topicMap {
		topicList = append(topicList, ta)
	}
	sort.Slice(topicList, func(i, j int) bool { return topicList[i].Views > topicList[j].Views })

	// Top performing stories
	sortedArts := make([]models.Article, 0, len(articles))
	for _, a := range articles {
		if a.Status == "published" {
			sortedArts = append(sortedArts, a)
		}
	}
	sort.Slice(sortedArts, func(i, j int) bool {
		return sortedArts[i].ViewsCount > sortedArts[j].ViewsCount
	})
	if len(sortedArts) > 8 {
		sortedArts = sortedArts[:8]
	}
	topStories := make([]gin.H, 0, len(sortedArts))
	for _, a := range sortedArts {
		topStories = append(topStories, gin.H{
			"id":                  a.ID.String(),
			"slug":                a.Slug,
			"title":               a.Title,
			"category":            a.Category,
			"audience":            a.Audience,
			"is_featured":         a.IsFeatured,
			"views_count":         a.ViewsCount,
			"reactions_count":     a.ReactionsCount,
			"pdf_downloads_count": a.PDFDownloadsCount,
			"author":              ToUserDTO(h.Cfg, &a.Author, false),
			"published_at":        a.PublishedAt,
		})
	}

	// Top writers leaderboard
	writerSummaries := h.computeWriterSummaries()
	topWriters := writerSummaries
	if len(topWriters) > 6 {
		topWriters = topWriters[:6]
	}

	c.JSON(http.StatusOK, gin.H{
		"days": days,
		"kpis": gin.H{
			"total_users":            len(users),
			"writers_count":          writersCount,
			"curators_count":         curatorsCount,
			"verified_users":         verifiedCount,
			"suspended_users":        suspendedCount,
			"onboarded_users":        onboardedCount,
			"active_sessions":        activeSessions,
			"total_articles":         len(articles),
			"published_articles":     publishedCount,
			"draft_articles":         draftCount,
			"scheduled_articles":     scheduledCount,
			"archived_articles":      archivedCount,
			"featured_articles":      featuredCount,
			"paid_articles":          paidPostsCount,
			"total_views":            totalViews,
			"total_reactions":        totalReactions,
			"engagement_rate":        engagementRate,
			"total_pdf_downloads":    totalPDFDownloads,
			"total_exports":          len(exports),
			"total_templates":        templatesCount,
			"custom_templates":       customTemplatesCount,
			"circles_count":          circlesCount,
			"threads_count":          threadsCount,
			"comments_count":         commentsCount,
			"highlights_count":       highlightsCount,
			"platform_arr_cents":     platformARR,
			"platform_mrr_cents":     platformMRR,
			"gmv_cents":              gmvCents,
			"platform_fee_cents":     platformFeeCents,
			"writer_net_cents":       writerNetCents,
			"pending_payouts_cents":  pendingPayoutsCents,
			"active_free_subs":       activeFreeSubs,
			"active_paid_subs":       activePaidSubs,
			"founding_subs":          foundingSubs,
			"canceled_subs":          canceledSubs,
			"paid_conversion_rate":   conversionRate,
		},
		"series":      series,
		"topics":      topicList,
		"top_stories": topStories,
		"top_writers": topWriters,
	})
}

func (h *AdminHandler) computeWriterSummaries() []gin.H {
	var writers []models.User
	h.DB.Preload("Roles").
		Joins("JOIN user_roles ur ON ur.user_id = users.id AND ur.role = ?", models.RoleWriter).
		Group("users.id").Find(&writers)

	var allArticles []models.Article
	h.DB.Find(&allArticles)
	var allSubs []models.WriterSubscription
	h.DB.Find(&allSubs)
	var allTxns []models.SubscriptionTransaction
	h.DB.Where("status = ?", "succeeded").Find(&allTxns)
	var allPayouts []models.WriterPayout
	h.DB.Where("status = ?", "paid").Find(&allPayouts)
	var allPlans []models.WriterSubscriptionPlan
	h.DB.Find(&allPlans)
	var followerRows []struct {
		FollowingID uuid.UUID
		Cnt         int
	}
	h.DB.Model(&models.Follow{}).Select("following_id, COUNT(*) as cnt").Group("following_id").Scan(&followerRows)

	followerMap := map[uuid.UUID]int{}
	for _, r := range followerRows {
		followerMap[r.FollowingID] = r.Cnt
	}
	planMap := map[uuid.UUID]models.WriterSubscriptionPlan{}
	for _, p := range allPlans {
		planMap[p.WriterID] = p
	}

	type wStats struct {
		user               models.User
		plan               models.WriterSubscriptionPlan
		totalPosts         int
		publishedPosts     int
		paidPosts          int
		totalViews         int
		totalReactions     int
		totalPDFDownloads  int
		followersCount     int
		freeSubs           int
		paidSubs           int
		foundingSubs       int
		mrrCents           int
		arrCents           int
		grossCents         int
		feeCents           int
		netCents           int
		paidOutCents       int
	}
	byID := map[uuid.UUID]*wStats{}
	for i := range writers {
		w := writers[i]
		p, ok := planMap[w.ID]
		if !ok {
			p = GetOrDefaultWriterPlan(h.DB, w)
		}
		byID[w.ID] = &wStats{
			user:           w,
			plan:           p,
			followersCount: followerMap[w.ID],
		}
	}

	for _, a := range allArticles {
		ws, ok := byID[a.AuthorID]
		if !ok {
			continue
		}
		ws.totalPosts++
		if a.Status == "published" {
			ws.publishedPosts++
		}
		if a.Audience == "paid" {
			ws.paidPosts++
		}
		ws.totalViews += a.ViewsCount
		ws.totalReactions += a.ReactionsCount
		ws.totalPDFDownloads += a.PDFDownloadsCount
	}
	for _, s := range allSubs {
		ws, ok := byID[s.WriterID]
		if !ok || s.Status != "active" {
			continue
		}
		if s.Tier == "free" {
			ws.freeSubs++
		} else {
			ws.paidSubs++
			if s.Tier == "founding" {
				ws.foundingSubs++
			}
			ws.mrrCents += ComputeMonthlyCents(s.Tier, s.PriceCents)
			ws.arrCents += ComputeAnnualizedCents(s.Tier, s.PriceCents)
		}
	}
	for _, t := range allTxns {
		ws, ok := byID[t.WriterID]
		if !ok {
			continue
		}
		ws.grossCents += t.GrossCents
		ws.feeCents += t.PlatformFeeCents
		ws.netCents += t.WriterNetCents
	}
	for _, p := range allPayouts {
		ws, ok := byID[p.WriterID]
		if !ok {
			continue
		}
		ws.paidOutCents += p.AmountCents
	}

	list := make([]*wStats, 0, len(byID))
	for _, ws := range byID {
		list = append(list, ws)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].arrCents != list[j].arrCents {
			return list[i].arrCents > list[j].arrCents
		}
		return list[i].totalViews > list[j].totalViews
	})

	out := make([]gin.H, 0, len(list))
	for _, ws := range list {
		conv := 0.0
		if ws.freeSubs+ws.paidSubs > 0 {
			conv = math.Round((float64(ws.paidSubs)/float64(ws.freeSubs+ws.paidSubs))*1000) / 10
		}
		pending := ws.netCents - ws.paidOutCents
		if pending < 0 {
			pending = 0
		}
		out = append(out, gin.H{
			"user":                ToUserDTO(h.Cfg, &ws.user, true),
			"plan":                ws.plan,
			"total_posts":         ws.totalPosts,
			"published_posts":     ws.publishedPosts,
			"paid_posts":          ws.paidPosts,
			"total_views":         ws.totalViews,
			"total_reactions":     ws.totalReactions,
			"total_pdf_downloads": ws.totalPDFDownloads,
			"followers_count":     ws.followersCount,
			"free_subscribers":    ws.freeSubs,
			"paid_subscribers":    ws.paidSubs,
			"founding_subs":       ws.foundingSubs,
			"conversion_rate":     conv,
			"mrr_cents":           ws.mrrCents,
			"arr_cents":           ws.arrCents,
			"lifetime_gross_cents": ws.grossCents,
			"platform_fee_cents":  ws.feeCents,
			"lifetime_net_cents":  ws.netCents,
			"paid_out_cents":      ws.paidOutCents,
			"pending_payout_cents": pending,
		})
	}
	return out
}

func (h *AdminHandler) ListWriters(c *gin.Context) {
	writers := h.computeWriterSummaries()
	c.JSON(http.StatusOK, gin.H{"writers": writers})
}

func (h *AdminHandler) GetWriterDetail(c *gin.Context) {
	uid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid writer id"})
		return
	}
	var writer models.User
	if err := h.DB.Preload("Roles").First(&writer, "id = ?", uid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "writer not found"})
		return
	}
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	if days != 7 && days != 30 && days != 90 {
		days = 30
	}
	analytics := BuildWriterAnalyticsPayload(h.DB, h.Cfg, uid, days)
	earnings := BuildWriterEarningsPayload(h.DB, h.Cfg, uid)
	c.JSON(http.StatusOK, gin.H{
		"writer":    ToUserDTO(h.Cfg, &writer, true),
		"analytics": analytics,
		"earnings":  earnings,
	})
}

func (h *AdminHandler) RecordWriterPayout(c *gin.Context) {
	uid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid writer id"})
		return
	}
	var writer models.User
	if err := h.DB.First(&writer, "id = ?", uid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "writer not found"})
		return
	}

	var netTotal int64
	h.DB.Model(&models.SubscriptionTransaction{}).
		Where("writer_id = ? AND status = ?", uid, "succeeded").
		Select("COALESCE(SUM(writer_net_cents), 0)").Scan(&netTotal)

	var paidTotal int64
	h.DB.Model(&models.WriterPayout{}).
		Where("writer_id = ? AND status = ?", uid, "paid").
		Select("COALESCE(SUM(amount_cents), 0)").Scan(&paidTotal)

	pending := int(netTotal - paidTotal)
	if pending <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "writer has no pending payout balance"})
		return
	}

	now := time.Now()
	payout := models.WriterPayout{
		WriterID:    uid,
		AmountCents: pending,
		Status:      "paid",
		PeriodLabel: now.Format("Jan 2006") + " Settlement",
		PaidAt:      &now,
	}
	if err := h.DB.Create(&payout).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record payout"})
		return
	}

	h.logAudit(c, "payout.sent", "writer", uid.String(), "@"+writer.Username,
		fmt.Sprintf("Marked payout of $%.2f as sent", float64(pending)/100.0))

	c.JSON(http.StatusCreated, gin.H{"payout": payout})
}

func (h *AdminHandler) ListTransactions(c *gin.Context) {
	var txns []models.SubscriptionTransaction
	h.DB.Preload("Writer.Roles").Preload("Subscriber.Roles").Preload("Article").
		Order("created_at DESC").Limit(100).Find(&txns)

	out := make([]gin.H, 0, len(txns))
	for i := range txns {
		t := txns[i]
		artTitle := ""
		if t.Article != nil {
			artTitle = t.Article.Title
		}
		out = append(out, gin.H{
			"id":                 t.ID.String(),
			"writer":             ToUserDTO(h.Cfg, &t.Writer, false),
			"subscriber":         ToUserDTO(h.Cfg, &t.Subscriber, true),
			"tier":               t.Tier,
			"gross_cents":        t.GrossCents,
			"platform_fee_cents": t.PlatformFeeCents,
			"writer_net_cents":   t.WriterNetCents,
			"status":             t.Status,
			"article_title":      artTitle,
			"created_at":         t.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"transactions": out})
}

// ListArticles returns ALL articles across all statuses for admin editorial management & Medium-style Boost curation.
func (h *AdminHandler) ListArticles(c *gin.Context) {
	statusFilter := strings.ToLower(strings.TrimSpace(c.Query("status")))
	audienceFilter := strings.ToLower(strings.TrimSpace(c.Query("audience")))
	featuredFilter := strings.ToLower(strings.TrimSpace(c.Query("featured")))
	search := strings.ToLower(strings.TrimSpace(c.Query("q")))
	sortBy := strings.ToLower(strings.TrimSpace(c.DefaultQuery("sort", "newest")))

	q := h.DB.Preload("Author.Roles").Preload("Topics")
	if statusFilter != "" && statusFilter != "all" {
		q = q.Where("status = ?", statusFilter)
	}
	if audienceFilter != "" && audienceFilter != "all" {
		q = q.Where("audience = ?", audienceFilter)
	}
	if featuredFilter == "true" {
		q = q.Where("is_featured = true")
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("LOWER(title) LIKE ? OR LOWER(subtitle) LIKE ? OR LOWER(category) LIKE ?", like, like, like)
	}

	switch sortBy {
	case "views":
		q = q.Order("views_count DESC")
	case "pdf_downloads":
		q = q.Order("pdf_downloads_count DESC")
	case "reactions":
		q = q.Order("reactions_count DESC")
	default:
		q = q.Order("COALESCE(published_at, created_at) DESC")
	}

	var articles []models.Article
	q.Limit(150).Find(&articles)

	// Comment & paid conversion counts
	var commentRows []struct {
		ArticleID uuid.UUID
		Cnt       int
	}
	h.DB.Model(&models.Comment{}).Select("article_id, COUNT(*) as cnt").Where("article_id IS NOT NULL AND deleted_at IS NULL").Group("article_id").Scan(&commentRows)
	commentMap := map[uuid.UUID]int{}
	for _, r := range commentRows {
		commentMap[r.ArticleID] = r.Cnt
	}

	var convRows []struct {
		ArticleID uuid.UUID
		Cnt       int
	}
	h.DB.Model(&models.WriterSubscription{}).
		Select("source_article_id as article_id, COUNT(*) as cnt").
		Where("source_article_id IS NOT NULL AND tier != 'free'").
		Group("source_article_id").Scan(&convRows)
	convMap := map[uuid.UUID]int{}
	for _, r := range convRows {
		convMap[r.ArticleID] = r.Cnt
	}

	out := make([]gin.H, 0, len(articles))
	for i := range articles {
		a := articles[i]
		out = append(out, gin.H{
			"id":                  a.ID.String(),
			"slug":                a.Slug,
			"title":               a.Title,
			"subtitle":            a.Subtitle,
			"category":            a.Category,
			"status":              a.Status,
			"audience":            a.Audience,
			"is_featured":         a.IsFeatured,
			"featured_at":         a.FeaturedAt,
			"views_count":         a.ViewsCount,
			"reactions_count":     a.ReactionsCount,
			"comments_count":      commentMap[a.ID],
			"pdf_downloads_count": a.PDFDownloadsCount,
			"paid_conversions":    convMap[a.ID],
			"reading_time_mins":   a.ReadingTimeMins,
			"published_at":        a.PublishedAt,
			"created_at":          a.CreatedAt,
			"author":              ToUserDTO(h.Cfg, &a.Author, false),
			"topics":              a.Topics,
		})
	}
	c.JSON(http.StatusOK, gin.H{"articles": out})
}

func (h *AdminHandler) UpdateArticle(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid article id"})
		return
	}
	var art models.Article
	if err := h.DB.First(&art, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
		return
	}
	var req struct {
		IsFeatured *bool   `json:"is_featured"`
		Status     *string `json:"status"`
		Audience   *string `json:"audience"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid update payload"})
		return
	}

	changes := []string{}
	if req.IsFeatured != nil {
		art.IsFeatured = *req.IsFeatured
		if *req.IsFeatured {
			now := time.Now()
			art.FeaturedAt = &now
			changes = append(changes, "boosted as Staff Pick")
		} else {
			art.FeaturedAt = nil
			changes = append(changes, "removed Staff Pick boost")
		}
	}
	if req.Status != nil {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		if st == "published" || st == "draft" || st == "archived" {
			art.Status = st
			if st == "published" && art.PublishedAt == nil {
				now := time.Now()
				art.PublishedAt = &now
			}
			changes = append(changes, "status -> "+st)
		}
	}
	if req.Audience != nil {
		aud := strings.ToLower(strings.TrimSpace(*req.Audience))
		if aud == "free" || aud == "paid" || aud == "circle" {
			art.Audience = aud
			changes = append(changes, "audience -> "+aud)
		}
	}

	h.DB.Save(&art)
	if len(changes) > 0 {
		h.logAudit(c, "article.updated", "article", art.ID.String(), art.Title, strings.Join(changes, "; "))
	}
	c.JSON(http.StatusOK, gin.H{"article": art})
}

func (h *AdminHandler) DeleteArticle(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var art models.Article
	h.DB.First(&art, "id = ?", id)
	h.DB.Delete(&models.Article{}, "id = ?", id)
	if art.ID != uuid.Nil {
		h.logAudit(c, "article.deleted", "article", id.String(), art.Title, "Permanently removed article")
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	search := strings.ToLower(strings.TrimSpace(c.Query("q")))
	roleFilter := strings.ToLower(strings.TrimSpace(c.Query("role")))
	statusFilter := strings.ToLower(strings.TrimSpace(c.Query("status")))

	var users []models.User
	h.DB.Preload("Roles").Order("created_at DESC").Limit(200).Find(&users)

	// Per-user metrics maps
	var artRows []struct {
		AuthorID uuid.UUID
		Cnt      int
		Views    int
	}
	h.DB.Model(&models.Article{}).Select("author_id, COUNT(*) as cnt, COALESCE(SUM(views_count),0) as views").Group("author_id").Scan(&artRows)
	artStats := map[uuid.UUID]struct{ cnt, views int }{}
	for _, r := range artRows {
		artStats[r.AuthorID] = struct{ cnt, views int }{r.Cnt, r.Views}
	}

	var followRows []struct {
		FollowingID uuid.UUID
		Cnt         int
	}
	h.DB.Model(&models.Follow{}).Select("following_id, COUNT(*) as cnt").Group("following_id").Scan(&followRows)
	followerMap := map[uuid.UUID]int{}
	for _, r := range followRows {
		followerMap[r.FollowingID] = r.Cnt
	}

	var sessRows []struct {
		UserID uuid.UUID
		Cnt    int
	}
	h.DB.Model(&models.Session{}).
		Select("user_id, COUNT(*) as cnt").
		Where("revoked_at IS NULL AND expires_at > ?", time.Now()).
		Group("user_id").Scan(&sessRows)
	sessMap := map[uuid.UUID]int{}
	for _, r := range sessRows {
		sessMap[r.UserID] = r.Cnt
	}

	var exportRows []struct {
		UserID uuid.UUID
		Cnt    int
	}
	h.DB.Model(&models.NewsletterExport{}).Select("user_id, COUNT(*) as cnt").Group("user_id").Scan(&exportRows)
	exportMap := map[uuid.UUID]int{}
	for _, r := range exportRows {
		exportMap[r.UserID] = r.Cnt
	}

	out := make([]gin.H, 0, len(users))
	for i := range users {
		u := users[i]
		dto := ToUserDTO(h.Cfg, &u, true)

		if search != "" {
			if !strings.Contains(strings.ToLower(u.Username), search) &&
				!strings.Contains(strings.ToLower(u.DisplayName), search) &&
				!strings.Contains(strings.ToLower(u.Email), search) {
				continue
			}
		}
		if roleFilter != "" && roleFilter != "all" {
			has := false
			for _, r := range dto.Roles {
				if r == roleFilter {
					has = true
					break
				}
			}
			if !has {
				continue
			}
		}
		if statusFilter == "suspended" && !u.IsSuspended {
			continue
		}
		if statusFilter == "pending" && u.OnboardingCompleted {
			continue
		}

		as := artStats[u.ID]
		out = append(out, gin.H{
			"id":                   dto.ID,
			"username":             dto.Username,
			"email":                dto.Email,
			"display_name":         dto.DisplayName,
			"bio":                  dto.Bio,
			"avatar_url":           dto.AvatarURL,
			"roles":                dto.Roles,
			"is_admin":             dto.IsAdmin,
			"email_verified":       dto.EmailVerified,
			"onboarding_completed": dto.OnboardingCompleted,
			"is_suspended":         dto.IsSuspended,
			"suspended_reason":     dto.SuspendedReason,
			"created_at":           dto.CreatedAt,
			"articles_count":       as.cnt,
			"total_views":          as.views,
			"followers_count":      followerMap[u.ID],
			"active_sessions":      sessMap[u.ID],
			"pdf_exports_count":    exportMap[u.ID],
		})
	}
	c.JSON(http.StatusOK, gin.H{"users": out})
}

func (h *AdminHandler) UpdateUserRoles(c *gin.Context) {
	uid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	var req struct {
		Roles []string `json:"roles" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "roles required"})
		return
	}
	roleSet := map[string]bool{models.RoleReader: true}
	roleList := []string{}
	for _, r := range req.Roles {
		r = strings.ToLower(strings.TrimSpace(r))
		if r == models.RoleReader || r == models.RoleWriter || r == models.RoleCurator {
			roleSet[r] = true
		}
	}
	h.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("user_id = ?", uid).Delete(&models.UserRole{})
		for r := range roleSet {
			roleList = append(roleList, r)
			tx.Create(&models.UserRole{UserID: uid, Role: r})
		}
		return nil
	})
	var user models.User
	h.DB.Preload("Roles").First(&user, "id = ?", uid)
	h.logAudit(c, "user.roles_updated", "user", uid.String(), "@"+user.Username, "Roles set to: "+strings.Join(roleList, ", "))
	c.JSON(http.StatusOK, gin.H{"user": ToUserDTO(h.Cfg, &user, true)})
}

func (h *AdminHandler) UpdateUserStatus(c *gin.Context) {
	uid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	var user models.User
	if err := h.DB.Preload("Roles").First(&user, "id = ?", uid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	var req struct {
		IsSuspended     *bool   `json:"is_suspended"`
		SuspendedReason string  `json:"suspended_reason"`
		VerifyEmail     *bool   `json:"verify_email"`
		RevokeSessions  bool    `json:"revoke_sessions"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status payload"})
		return
	}

	changes := []string{}
	if req.IsSuspended != nil {
		if *req.IsSuspended && h.Cfg.IsAdminUsername(user.Username) {
			c.JSON(http.StatusForbidden, gin.H{"error": "cannot suspend an .env admin account"})
			return
		}
		user.IsSuspended = *req.IsSuspended
		if *req.IsSuspended {
			user.SuspendedReason = strings.TrimSpace(req.SuspendedReason)
			now := time.Now()
			h.DB.Model(&models.Session{}).Where("user_id = ? AND revoked_at IS NULL", user.ID).Update("revoked_at", &now)
			changes = append(changes, "suspended account")
		} else {
			user.SuspendedReason = ""
			changes = append(changes, "unsuspended account")
		}
	}
	if req.VerifyEmail != nil && *req.VerifyEmail && user.EmailVerifiedAt == nil {
		now := time.Now()
		user.EmailVerifiedAt = &now
		changes = append(changes, "verified email")
	}
	if req.RevokeSessions {
		now := time.Now()
		h.DB.Model(&models.Session{}).Where("user_id = ? AND revoked_at IS NULL", user.ID).Update("revoked_at", &now)
		changes = append(changes, "revoked all sessions")
	}

	h.DB.Save(&user)
	if len(changes) > 0 {
		h.logAudit(c, "user.status_updated", "user", user.ID.String(), "@"+user.Username, strings.Join(changes, "; "))
	}
	c.JSON(http.StatusOK, gin.H{"user": ToUserDTO(h.Cfg, &user, true)})
}

func (h *AdminHandler) Community(c *gin.Context) {
	var circles []models.Circle
	h.DB.Preload("Creator.Roles").Preload("Channels").Order("created_at DESC").Find(&circles)

	var memberRows []struct {
		CircleID uuid.UUID
		Cnt      int
	}
	h.DB.Model(&models.CircleMember{}).Select("circle_id, COUNT(*) as cnt").Group("circle_id").Scan(&memberRows)
	memberMap := map[uuid.UUID]int{}
	for _, r := range memberRows {
		memberMap[r.CircleID] = r.Cnt
	}

	var threads []models.DiscussionThread
	h.DB.Preload("Author.Roles").Order("is_pinned DESC, created_at DESC").Limit(80).Find(&threads)

	// Map channelID -> circle & channel info
	type chInfo struct {
		CircleName  string
		ChannelName string
	}
	chLookup := map[uuid.UUID]chInfo{}
	threadCountByCircle := map[uuid.UUID]int{}
	circleByCh := map[uuid.UUID]uuid.UUID{}
	for _, ci := range circles {
		for _, ch := range ci.Channels {
			chLookup[ch.ID] = chInfo{CircleName: ci.Name, ChannelName: ch.Name}
			circleByCh[ch.ID] = ci.ID
		}
	}
	for _, t := range threads {
		if cid, ok := circleByCh[t.ChannelID]; ok {
			threadCountByCircle[cid]++
		}
	}

	circleOut := make([]gin.H, 0, len(circles))
	for i := range circles {
		ci := circles[i]
		circleOut = append(circleOut, gin.H{
			"id":             ci.ID.String(),
			"slug":           ci.Slug,
			"name":           ci.Name,
			"initials":       ci.Initials,
			"accent_color":   ci.AccentColor,
			"description":    ci.Description,
			"members_count":  memberMap[ci.ID],
			"channels_count": len(ci.Channels),
			"threads_count":  threadCountByCircle[ci.ID],
			"creator":        ToUserDTO(h.Cfg, &ci.Creator, false),
			"created_at":     ci.CreatedAt,
		})
	}

	threadOut := make([]gin.H, 0, len(threads))
	for i := range threads {
		t := threads[i]
		info := chLookup[t.ChannelID]
		threadOut = append(threadOut, gin.H{
			"id":            t.ID.String(),
			"title":         t.Title,
			"body":          t.Body,
			"circle_name":   info.CircleName,
			"channel_name":  info.ChannelName,
			"is_pinned":     t.IsPinned,
			"is_locked":     t.IsLocked,
			"upvotes_count": t.UpvotesCount,
			"replies_count": t.RepliesCount,
			"author":        ToUserDTO(h.Cfg, &t.Author, false),
			"created_at":    t.CreatedAt,
		})
	}

	var comments []models.Comment
	h.DB.Preload("Author.Roles").Where("deleted_at IS NULL").Order("created_at DESC").Limit(50).Find(&comments)
	commentOut := make([]gin.H, 0, len(comments))
	for i := range comments {
		cm := comments[i]
		kind := "article"
		if cm.ThreadID != nil {
			kind = "thread"
		}
		commentOut = append(commentOut, gin.H{
			"id":            cm.ID.String(),
			"body":          cm.Body,
			"kind":          kind,
			"upvotes_count": cm.UpvotesCount,
			"author":        ToUserDTO(h.Cfg, &cm.Author, false),
			"created_at":    cm.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"circles":  circleOut,
		"threads":  threadOut,
		"comments": commentOut,
	})
}

func (h *AdminHandler) UpdateThread(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid thread id"})
		return
	}
	var thread models.DiscussionThread
	if err := h.DB.First(&thread, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "thread not found"})
		return
	}
	var req struct {
		IsPinned *bool `json:"is_pinned"`
		IsLocked *bool `json:"is_locked"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	changes := []string{}
	if req.IsPinned != nil {
		thread.IsPinned = *req.IsPinned
		changes = append(changes, fmt.Sprintf("pinned=%v", *req.IsPinned))
	}
	if req.IsLocked != nil {
		thread.IsLocked = *req.IsLocked
		changes = append(changes, fmt.Sprintf("locked=%v", *req.IsLocked))
	}
	h.DB.Save(&thread)
	if len(changes) > 0 {
		h.logAudit(c, "thread.moderated", "thread", thread.ID.String(), thread.Title, strings.Join(changes, ", "))
	}
	c.JSON(http.StatusOK, gin.H{"thread": thread})
}

func (h *AdminHandler) DeleteThread(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var thread models.DiscussionThread
	h.DB.First(&thread, "id = ?", id)
	h.DB.Delete(&models.DiscussionThread{}, "id = ?", id)
	if thread.ID != uuid.Nil {
		h.logAudit(c, "thread.deleted", "thread", id.String(), thread.Title, "Removed discussion thread")
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) DeleteComment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid comment id"})
		return
	}
	var cm models.Comment
	if err := h.DB.First(&cm, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}
	now := time.Now()
	h.DB.Model(&cm).Update("deleted_at", &now)
	snippet := cm.Body
	if len(snippet) > 60 {
		snippet = snippet[:60] + "…"
	}
	h.logAudit(c, "comment.deleted", "comment", id.String(), snippet, "Moderated comment")
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) PDFAnalytics(c *gin.Context) {
	var templates []models.PDFTemplate
	h.DB.Preload("Owner.Roles").Order("usage_count DESC, created_at ASC").Find(&templates)

	tplOut := make([]gin.H, 0, len(templates))
	for i := range templates {
		t := templates[i]
		var owner interface{}
		if t.Owner != nil {
			owner = ToUserDTO(h.Cfg, t.Owner, false)
		}
		tplOut = append(tplOut, gin.H{
			"id":               t.ID.String(),
			"name":             t.Name,
			"slug":             t.Slug,
			"description":      t.Description,
			"is_system_preset": t.IsSystemPreset,
			"is_public":        t.IsPublic,
			"usage_count":      t.UsageCount,
			"config_json":      t.ConfigJSON,
			"owner":            owner,
			"created_at":       t.CreatedAt,
		})
	}

	var exports []models.NewsletterExport
	h.DB.Order("created_at DESC").Limit(50).Find(&exports)

	userIDs := make([]uuid.UUID, 0, len(exports))
	for _, ex := range exports {
		userIDs = append(userIDs, ex.UserID)
	}
	userMap := map[uuid.UUID]UserDTO{}
	if len(userIDs) > 0 {
		var users []models.User
		h.DB.Preload("Roles").Where("id IN ?", userIDs).Find(&users)
		for i := range users {
			userMap[users[i].ID] = ToUserDTO(h.Cfg, &users[i], false)
		}
	}

	expOut := make([]gin.H, 0, len(exports))
	for _, ex := range exports {
		expOut = append(expOut, gin.H{
			"id":              ex.ID.String(),
			"title":           ex.Title,
			"template_name":   ex.TemplateName,
			"file_size_bytes": ex.FileSizeBytes,
			"article_ids":     ex.ArticleIDsJSON,
			"user":            userMap[ex.UserID],
			"created_at":      ex.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"templates": tplOut,
		"exports":   expOut,
	})
}

func (h *AdminHandler) UpdateTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template id"})
		return
	}
	var tpl models.PDFTemplate
	if err := h.DB.First(&tpl, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
		return
	}
	var req struct {
		IsPublic *bool `json:"is_public"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	if req.IsPublic != nil {
		tpl.IsPublic = *req.IsPublic
		h.DB.Save(&tpl)
		h.logAudit(c, "template.updated", "pdf_template", tpl.ID.String(), tpl.Name, fmt.Sprintf("is_public=%v", *req.IsPublic))
	}
	c.JSON(http.StatusOK, gin.H{"template": tpl})
}

func (h *AdminHandler) DeleteTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template id"})
		return
	}
	var tpl models.PDFTemplate
	if err := h.DB.First(&tpl, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
		return
	}
	if tpl.IsSystemPreset {
		c.JSON(http.StatusForbidden, gin.H{"error": "system presets cannot be deleted"})
		return
	}
	h.DB.Delete(&tpl)
	h.logAudit(c, "template.deleted", "pdf_template", tpl.ID.String(), tpl.Name, "Removed custom PDF template")
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) ListTopics(c *gin.Context) {
	var topics []models.Topic
	h.DB.Order("name ASC").Find(&topics)

	var followerRows []struct {
		TopicID uuid.UUID
		Cnt     int
	}
	h.DB.Model(&models.UserTopic{}).Select("topic_id, COUNT(*) as cnt").Group("topic_id").Scan(&followerRows)
	fMap := map[uuid.UUID]int{}
	for _, r := range followerRows {
		fMap[r.TopicID] = r.Cnt
	}

	var artRows []struct {
		TopicID uuid.UUID
		Cnt     int
	}
	h.DB.Table("article_topics").Select("topic_id, COUNT(*) as cnt").Group("topic_id").Scan(&artRows)
	aMap := map[uuid.UUID]int{}
	for _, r := range artRows {
		aMap[r.TopicID] = r.Cnt
	}

	out := make([]gin.H, 0, len(topics))
	for _, t := range topics {
		out = append(out, gin.H{
			"id":              t.ID.String(),
			"slug":            t.Slug,
			"name":            t.Name,
			"description":     t.Description,
			"articles_count":  aMap[t.ID],
			"followers_count": fMap[t.ID],
			"created_at":      t.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"topics": out})
}

func (h *AdminHandler) CreateTopic(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required,min=2,max=60"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "topic name is required"})
		return
	}
	slug := Slugify(req.Name)
	var existing models.Topic
	if err := h.DB.Where("slug = ?", slug).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "topic with this slug already exists"})
		return
	}
	topic := models.Topic{
		Slug:        slug,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
	}
	h.DB.Create(&topic)
	h.logAudit(c, "topic.created", "topic", topic.ID.String(), topic.Name, "Created topic #"+topic.Slug)
	c.JSON(http.StatusCreated, gin.H{"topic": topic})
}

func (h *AdminHandler) DeleteTopic(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid topic id"})
		return
	}
	var topic models.Topic
	if err := h.DB.First(&topic, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "topic not found"})
		return
	}
	h.DB.Exec("DELETE FROM article_topics WHERE topic_id = ?", id)
	h.DB.Where("topic_id = ?", id).Delete(&models.UserTopic{})
	h.DB.Delete(&topic)
	h.logAudit(c, "topic.deleted", "topic", id.String(), topic.Name, "Deleted topic")
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AdminHandler) AuditLogs(c *gin.Context) {
	var logs []models.AdminAuditLog
	h.DB.Preload("Admin.Roles").Order("created_at DESC").Limit(100).Find(&logs)

	out := make([]gin.H, 0, len(logs))
	for i := range logs {
		l := logs[i]
		out = append(out, gin.H{
			"id":           l.ID.String(),
			"admin":        ToUserDTO(h.Cfg, &l.Admin, false),
			"action":       l.Action,
			"target_type":  l.TargetType,
			"target_id":    l.TargetID,
			"target_label": l.TargetLabel,
			"details":      l.Details,
			"created_at":   l.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"logs": out})
}
