package database

import (
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/pdf"
	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(dsn string) (*gorm.DB, error) {
	pgCfg := postgres.Config{
		DSN: dsn,
		// Disable implicit prepared statements when using PgBouncer / Neon pooled endpoints
		PreferSimpleProtocol: strings.Contains(dsn, "-pooler"),
	}

	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= 5; attempt++ {
		db, err = gorm.Open(postgres.New(pgCfg), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err == nil {
			break
		}
		if attempt < 5 {
			log.Printf("database connect attempt %d/5 failed (%v); retrying in 2s...", attempt, err)
			time.Sleep(2 * time.Second)
		}
	}
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetConnMaxIdleTime(4 * time.Minute)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	return db, nil
}

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.User{},
		&models.UserRole{},
		&models.OAuthAccount{},
		&models.Session{},
		&models.VerificationToken{},
		&models.Topic{},
		&models.UserTopic{},
		&models.Follow{},
		&models.Article{},
		&models.Highlight{},
		&models.Bookmark{},
		&models.Reaction{},
		&models.Circle{},
		&models.CircleMember{},
		&models.Channel{},
		&models.DiscussionThread{},
		&models.ThreadUpvote{},
		&models.Comment{},
		&models.CommentUpvote{},
		&models.CuratedCollection{},
		&models.CollectionItem{},
		&models.PDFTemplate{},
		&models.NewsletterExport{},
		&models.WriterSubscriptionPlan{},
		&models.WriterSubscription{},
		&models.SubscriptionTransaction{},
		&models.WriterPayout{},
		&models.AdminAuditLog{},
		&models.PlatformPaymentSettings{},
		&models.PaymentGateway{},
		&models.WriterPayoutAccount{},
		&models.PaymentCheckout{},
		&models.PlatformSettlement{},
		&models.PaymentWebhookEvent{},
	); err != nil {
		return err
	}

	// Ensure fast full-text search index on articles
	_ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_articles_fts ON articles USING GIN (to_tsvector('english', coalesce(title,'') || ' ' || coalesce(subtitle,'') || ' ' || coalesce(excerpt,'')))`).Error
	return nil
}

func Seed(db *gorm.DB) {
	// 1. Seed Topics
	topics := []models.Topic{
		{Slug: "essays", Name: "Essays", Description: "Personal essays, reflections, and slow writing"},
		{Slug: "fiction", Name: "Fiction", Description: "Short stories, serialized novels, and flash fiction"},
		{Slug: "culture", Name: "Culture", Description: "Art, music, heritage, and contemporary life"},
		{Slug: "history", Name: "History", Description: "Archives, oral histories, and essays on the past"},
		{Slug: "food", Name: "Food", Description: "Culinary craft, coffee rituals, and food writing"},
		{Slug: "tech", Name: "Tech", Description: "Software craft, humane technology, and systems"},
		{Slug: "poetry", Name: "Poetry", Description: "Verse, lyric essays, and translations"},
		{Slug: "design", Name: "Design", Description: "Typography, print craft, and thoughtful interfaces"},
	}
	topicMap := map[string]models.Topic{}
	for _, t := range topics {
		var existing models.Topic
		if err := db.Where("slug = ?", t.Slug).First(&existing).Error; err != nil {
			db.Create(&t)
			topicMap[t.Slug] = t
		} else {
			topicMap[t.Slug] = existing
		}
	}

	// 2. Seed Built-in PDF Print Templates (Manuscript, Zine, Plain letter)
	mustJSON := func(v interface{}) datatypes.JSON {
		b, _ := json.Marshal(v)
		return datatypes.JSON(b)
	}
	presets := []models.PDFTemplate{
		{
			Name:           "Manuscript",
			Slug:           "manuscript",
			Description:    "Classic literary A4 layout with Fraunces headings, woven Tibeb border band, cover page, and QR backlink.",
			IsSystemPreset: true,
			IsPublic:       true,
			ConfigJSON:     mustJSON(pdf.DefaultManuscriptConfig()),
		},
		{
			Name:           "Zine",
			Slug:           "zine",
			Description:    "Warm parchment A5 booklet with deep indigo accents and crisp sans body copy.",
			IsSystemPreset: true,
			IsPublic:       true,
			ConfigJSON:     mustJSON(pdf.DefaultZineConfig()),
		},
		{
			Name:           "Plain letter",
			Slug:           "plain-letter",
			Description:    "Minimalist US Letter page without ornament—ideal for printing and marking up with a pen.",
			IsSystemPreset: true,
			IsPublic:       true,
			ConfigJSON:     mustJSON(pdf.DefaultPlainLetterConfig()),
		},
	}
	var manuscriptTpl models.PDFTemplate
	for _, p := range presets {
		var existing models.PDFTemplate
		if err := db.Where("slug = ? AND is_system_preset = true", p.Slug).First(&existing).Error; err != nil {
			db.Create(&p)
			if p.Slug == "manuscript" {
				manuscriptTpl = p
			}
		} else if p.Slug == "manuscript" {
			manuscriptTpl = existing
		}
	}

	// 3. Idempotent Demo Catalog (Users, Circles, Blogs/Articles, Collections, PDF Templates & Interactions)
	seedDemoCatalog(db, topicMap, manuscriptTpl)
}
