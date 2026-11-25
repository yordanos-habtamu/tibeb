package services

import (
	"context"
	"log"
	"time"

	"github.com/tibeb/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func StartScheduledPublisher(ctx context.Context, db *gorm.DB) {
	ticker := time.NewTicker(30 * time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				publishDueArticles(db)
			}
		}
	}()
}

func publishDueArticles(db *gorm.DB) {
	now := time.Now()
	err := db.Transaction(func(tx *gorm.DB) error {
		var due []models.Article
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND scheduled_at IS NOT NULL AND scheduled_at <= ?", "scheduled", now).
			Find(&due).Error; err != nil {
			return err
		}
		for _, a := range due {
			if err := tx.Model(&models.Article{}).Where("id = ?", a.ID).Updates(map[string]interface{}{
				"status":       "published",
				"published_at": now,
				"updated_at":   now,
			}).Error; err != nil {
				return err
			}
			log.Printf("[scheduler] published scheduled article %q (%s)", a.Title, a.Slug)
		}
		return nil
	})
	if err != nil {
		log.Printf("[scheduler] error publishing due articles: %v", err)
	}
}
