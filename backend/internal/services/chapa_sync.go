package services

import (
	"encoding/json"
	"log"
	"strings"

	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/payments"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// SyncChapaFromEnv configures and enables the Chapa gateway from CHAPA_SECRET_KEY when set,
// automatically disabling the dummy sandbox checkout so readers pay via real Chapa.
func SyncChapaFromEnv(db *gorm.DB, cfg *config.Config) {
	if cfg.ChapaSecretKey == "" {
		return
	}

	mode := "live"
	if strings.HasPrefix(cfg.ChapaSecretKey, "CHASECK_TEST-") || strings.HasPrefix(cfg.ChapaSecretKey, "CHAPA_TEST_") {
		mode = "test"
	}

	var gw models.PaymentGateway
	found := db.Where("code = ?", "chapa").First(&gw).Error == nil

	var existingSecrets payments.GatewaySecrets
	if found && gw.EncryptedSecrets != "" {
		existingSecrets, _ = payments.DecryptSecrets(cfg.PaymentEncryptionKey, gw.EncryptedSecrets)
	}
	existingSecrets.SecretKey = cfg.ChapaSecretKey
	if cfg.ChapaWebhookSecret != "" {
		existingSecrets.WebhookSecret = cfg.ChapaWebhookSecret
	}

	enc, err := payments.EncryptSecrets(cfg.PaymentEncryptionKey, existingSecrets)
	if err != nil {
		log.Printf("chapa sync: failed to encrypt secrets: %v", err)
		return
	}

	pub := payments.GatewayPublicConfig{}
	if found {
		pub = payments.ParsePublicConfig(gw.PublicConfigJSON)
	}
	if cfg.ChapaPublicKey != "" {
		pub.PublicKey = cfg.ChapaPublicKey
	}
	pubBytes, _ := json.Marshal(pub)
	curBytes, _ := json.Marshal([]string{"ETB", "USD"})

	if !found {
		gw = models.PaymentGateway{
			Code:                    "chapa",
			ProviderType:            "chapa",
			DisplayName:             "Chapa (Telebirr · CBE · Cards)",
			Description:             "Ethiopian & international cards, Telebirr, CBE Birr, and Amole with automated writer transfers.",
			BadgeText:               "Chapa",
			AccentColor:             "#252E5B",
			Enabled:                 true,
			Mode:                    mode,
			SortOrder:               1,
			SupportsCheckout:        true,
			SupportsPayouts:         true,
			SupportsNativeSplit:     true,
			SupportedCurrenciesJSON: datatypes.JSON(curBytes),
			PublicConfigJSON:        datatypes.JSON(pubBytes),
			EncryptedSecrets:        enc,
		}
		if err := db.Create(&gw).Error; err != nil {
			log.Printf("chapa sync: failed to create gateway: %v", err)
			return
		}
	} else {
		gw.Enabled = true
		gw.Mode = mode
		gw.SortOrder = 1
		gw.SupportsCheckout = true
		gw.SupportsPayouts = true
		gw.SupportsNativeSplit = true
		gw.PublicConfigJSON = datatypes.JSON(pubBytes)
		gw.EncryptedSecrets = enc
		if err := db.Save(&gw).Error; err != nil {
			log.Printf("chapa sync: failed to update gateway: %v", err)
			return
		}
	}

	// Disable dummy sandbox checkout and seeded manual transfer when real Chapa is configured
	db.Model(&models.PaymentGateway{}).
		Where("code IN ?", []string{"sandbox", "manual-cbe-telebirr"}).
		Update("enabled", false)

	log.Printf("chapa sync: Chapa gateway enabled (%s mode); dummy sandbox disabled", mode)
}
