package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/models"
	"github.com/tibeb/backend/internal/payments"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GetOrInitPaymentSettings returns the singleton PlatformPaymentSettings row, initializing defaults if absent.
func GetOrInitPaymentSettings(db *gorm.DB) models.PlatformPaymentSettings {
	var s models.PlatformPaymentSettings
	if err := db.First(&s, 1).Error; err == nil {
		return s
	}
	defaultRates, _ := json.Marshal(map[string]float64{
		"USD": 1.0,
		"ETB": 125.0,
		"EUR": 0.92,
		"GBP": 0.79,
		"KES": 129.0,
		"NGN": 1550.0,
	})
	s = models.PlatformPaymentSettings{
		ID:                      1,
		PlatformFeeBps:          1000, // 10%
		FlatFeeCents:            0,
		DefaultCurrency:         "USD",
		ExchangeRatesJSON:       datatypes.JSON(defaultRates),
		AutoPayoutEnabled:       true,
		PayoutCadence:           "instant",
		PayoutHoldDays:          0,
		MinPayoutCents:          500,
		PlatformTreasuryName:    "Tibeb Platform Treasury",
		PlatformTreasuryMethod:  "bank_settlement",
		PlatformTreasuryAccount: "Merchant Settlement Account ••••4820",
		AutoSweepPlatformFees:   true,
		PaywallHeadline:         "",
		PaywallFooterNote:       "",
		AllowFreeTier:           true,
		AllowFoundingTier:       true,
	}
	_ = db.Create(&s).Error
	return s
}

// ComputeFeeSplit calculates platform fee and writer net using Admin-configured basis points + flat fee.
func ComputeFeeSplit(grossCents, feeBps, flatFeeCents int) (feeCents, netCents int) {
	if grossCents <= 0 {
		return 0, 0
	}
	if feeBps < 0 {
		feeBps = 0
	}
	if feeBps > 5000 {
		feeBps = 5000
	}
	fee := int(math.Round(float64(grossCents)*float64(feeBps)/10000.0)) + flatFeeCents
	if fee > grossCents {
		fee = grossCents
	}
	if fee < 0 {
		fee = 0
	}
	return fee, grossCents - fee
}

// ConvertFromUSDCents converts a USD cents price into target currency minor units using Admin FX rates.
func ConvertFromUSDCents(usdCents int, targetCurrency string, ratesJSON []byte) int {
	cur := strings.ToUpper(strings.TrimSpace(targetCurrency))
	if cur == "" || cur == "USD" {
		return usdCents
	}
	rates := map[string]float64{}
	_ = json.Unmarshal(ratesJSON, &rates)
	rate := rates[cur]
	if rate <= 0 {
		return usdCents
	}
	return int(math.Round(float64(usdCents) * rate))
}

type PayoutSweepSummary struct {
	WritersPaid            int `json:"writers_paid"`
	WritersFailed          int `json:"writers_failed"`
	WriterTotalCents       int `json:"writer_total_cents"`
	PlatformSweptCents     int `json:"platform_swept_cents"`
	SkippedBelowMinimum    int `json:"skipped_below_minimum"`
	SkippedNoPayoutAccount int `json:"skipped_no_payout_account"`
}

// FulfillCheckout idempotently completes a checkout, activates the reader's subscription, logs the transaction,
// records native-split settlements, and runs instant auto-payout when enabled.
func FulfillCheckout(ctx context.Context, db *gorm.DB, cfg *config.Config, reference, providerRef string) (models.PaymentCheckout, *models.WriterSubscription, *models.SubscriptionTransaction, error) {
	var checkout models.PaymentCheckout
	var sub models.WriterSubscription
	var txn models.SubscriptionTransaction
	alreadyDone := false

	settings := GetOrInitPaymentSettings(db)
	now := time.Now()
	clearedAt := now.AddDate(0, 0, settings.PayoutHoldDays)

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("reference = ?", reference).First(&checkout).Error; err != nil {
			return err
		}
		if checkout.Status == "succeeded" {
			alreadyDone = true
			tx.Where("writer_id = ? AND subscriber_id = ?", checkout.WriterID, checkout.SubscriberID).First(&sub)
			tx.Where("checkout_id = ?", checkout.ID).First(&txn)
			return nil
		}

		checkout.Status = "succeeded"
		if providerRef != "" {
			checkout.ProviderRef = providerRef
		}
		checkout.CompletedAt = &now
		if err := tx.Save(&checkout).Error; err != nil {
			return err
		}

		// Compute period end based on tier
		var periodEnd *time.Time
		if checkout.Tier == "monthly" {
			pe := now.AddDate(0, 1, 0)
			periodEnd = &pe
		} else if checkout.Tier == "annual" || checkout.Tier == "founding" {
			pe := now.AddDate(1, 0, 0)
			periodEnd = &pe
		}

		// Activate or upgrade WriterSubscription
		err := tx.Where("writer_id = ? AND subscriber_id = ?", checkout.WriterID, checkout.SubscriberID).First(&sub).Error
		if err != nil {
			sub = models.WriterSubscription{
				WriterID:         checkout.WriterID,
				SubscriberID:     checkout.SubscriberID,
				Tier:             checkout.Tier,
				Status:           "active",
				PriceCents:       checkout.AmountUSDCents,
				SourceArticleID:  checkout.SourceArticleID,
				StartedAt:        now,
				CurrentPeriodEnd: periodEnd,
			}
			if err := tx.Create(&sub).Error; err != nil {
				return err
			}
		} else {
			sub.Tier = checkout.Tier
			sub.Status = "active"
			sub.PriceCents = checkout.AmountUSDCents
			sub.CanceledAt = nil
			sub.CurrentPeriodEnd = periodEnd
			if checkout.SourceArticleID != nil && sub.SourceArticleID == nil {
				sub.SourceArticleID = checkout.SourceArticleID
			}
			if err := tx.Save(&sub).Error; err != nil {
				return err
			}
		}

		// Record itemized SubscriptionTransaction using snapshotted platform fee bps
		feeCents, netCents := ComputeFeeSplit(checkout.AmountUSDCents, checkout.PlatformFeeBps, checkout.FlatFeeCents)
		txn = models.SubscriptionTransaction{
			SubscriptionID:   sub.ID,
			CheckoutID:       &checkout.ID,
			WriterID:         checkout.WriterID,
			SubscriberID:     checkout.SubscriberID,
			ArticleID:        checkout.SourceArticleID,
			Tier:             checkout.Tier,
			GatewayCode:      checkout.GatewayCode,
			GatewayName:      checkout.GatewayName,
			ProviderRef:      checkout.ProviderRef,
			Currency:         checkout.Currency,
			SplitMode:        checkout.SplitMode,
			GrossCents:       checkout.AmountUSDCents,
			PlatformFeeCents: feeCents,
			WriterNetCents:   netCents,
			Status:           "succeeded",
			ClearedAt:        &clearedAt,
			CreatedAt:        now,
		}
		if err := tx.Create(&txn).Error; err != nil {
			return err
		}

		// Native Split at checkout: BOTH our platform fee AND the writer's net settle automatically right now!
		if checkout.SplitMode == "native_split" {
			if feeCents > 0 {
				tx.Create(&models.PlatformSettlement{
					GatewayCode:        checkout.GatewayCode,
					AmountCents:        feeCents,
					Currency:           "USD",
					SettlementType:     "native_split",
					DestinationLabel:   fmt.Sprintf("%s (%s)", settings.PlatformTreasuryName, settings.PlatformTreasuryAccount),
					ProviderTransferID: "SPLIT-FEE-" + checkout.Reference,
					Status:             "settled",
					PeriodLabel:        now.Format("Jan 2, 2006") + " · Native Split",
					SettledAt:          &now,
					CreatedAt:          now,
				})
			}
			if netCents > 0 {
				var acct models.WriterPayoutAccount
				dest := "Connected payout account"
				if err := tx.Where("writer_id = ?", checkout.WriterID).First(&acct).Error; err == nil {
					dest = formatPayoutDestination(acct)
				}
				tx.Create(&models.WriterPayout{
					WriterID:           checkout.WriterID,
					AmountCents:        netCents,
					Currency:           "USD",
					Mode:               "automatic",
					GatewayCode:        checkout.GatewayCode,
					DestinationSummary: dest,
					ProviderTransferID: "SPLIT-" + checkout.Reference,
					Status:             "paid",
					Attempts:           1,
					PeriodLabel:        now.Format("Jan 2, 2006") + " · Instant Split",
					PaidAt:             &now,
					CreatedAt:          now,
				})
			}
		}

		// Auto-follow the writer
		tx.FirstOrCreate(&models.Follow{FollowerID: checkout.SubscriberID, FollowingID: checkout.WriterID})
		return nil
	})
	if err != nil {
		return checkout, nil, nil, err
	}

	// If platform_collect + instant auto-payout with 0 hold days, disburse immediately!
	if !alreadyDone && checkout.SplitMode != "native_split" &&
		settings.AutoPayoutEnabled && settings.PayoutCadence == "instant" && settings.PayoutHoldDays == 0 {
		_, _ = RunPayoutSweep(ctx, db, cfg, &checkout.WriterID)
	}

	return checkout, &sub, &txn, nil
}

// RunPayoutSweep automatically disburses cleared balances to writers with configured payout accounts
// AND sweeps our platform's accumulated fee share into PlatformSettlement!
func RunPayoutSweep(ctx context.Context, db *gorm.DB, cfg *config.Config, onlyWriterID *uuid.UUID) (PayoutSweepSummary, error) {
	summary := PayoutSweepSummary{}
	settings := GetOrInitPaymentSettings(db)
	now := time.Now()

	// Load enabled payout-capable gateways
	var gateways []models.PaymentGateway
	db.Where("enabled = true AND supports_payouts = true").Order("sort_order ASC").Find(&gateways)
	gwByType := map[string]models.PaymentGateway{}
	var fallbackGW *models.PaymentGateway
	for i := range gateways {
		g := gateways[i]
		if _, exists := gwByType[g.ProviderType]; !exists {
			gwByType[g.ProviderType] = g
		}
		if fallbackGW == nil {
			cp := g
			fallbackGW = &cp
		}
	}

	// Find writers with succeeded cleared transactions
	var writerRows []struct {
		WriterID uuid.UUID
		NetTotal int64
	}
	q := db.Model(&models.SubscriptionTransaction{}).
		Select("writer_id, COALESCE(SUM(writer_net_cents), 0) as net_total").
		Where("status = ? AND (cleared_at IS NULL OR cleared_at <= ?)", "succeeded", now).
		Group("writer_id")
	if onlyWriterID != nil {
		q = q.Where("writer_id = ?", *onlyWriterID)
	}
	q.Scan(&writerRows)

	for _, wr := range writerRows {
		var alreadyPaid int64
		db.Model(&models.WriterPayout{}).
			Where("writer_id = ? AND status IN ?", wr.WriterID, []string{"paid", "processing"}).
			Select("COALESCE(SUM(amount_cents), 0)").Scan(&alreadyPaid)

		pending := int(wr.NetTotal - alreadyPaid)
		if pending <= 0 {
			continue
		}
		if pending < settings.MinPayoutCents {
			summary.SkippedBelowMinimum++
			continue
		}

		var acct models.WriterPayoutAccount
		if err := db.Where("writer_id = ? AND auto_payout_enabled = true", wr.WriterID).First(&acct).Error; err != nil {
			summary.SkippedNoPayoutAccount++
			continue
		}

		var writer models.User
		db.First(&writer, "id = ?", wr.WriterID)

		// Match writer's payout method to an enabled payout gateway
		chosenGW := pickGatewayForPayoutMethod(acct.PayoutMethod, gwByType, fallbackGW)
		if chosenGW == nil {
			continue
		}

		secrets, _ := payments.DecryptSecrets(cfg.PaymentEncryptionKey, chosenGW.EncryptedSecrets)
		rt := payments.GatewayRuntime{
			Code:        chosenGW.Code,
			Provider:    chosenGW.ProviderType,
			DisplayName: chosenGW.DisplayName,
			Mode:        chosenGW.Mode,
			Public:      payments.ParsePublicConfig(chosenGW.PublicConfigJSON),
			Secrets:     secrets,
		}
		prov, err := payments.GetProvider(chosenGW.ProviderType)
		if err != nil {
			continue
		}

		// Decrypt account number if stored
		rawAcctNum := ""
		if acct.EncryptedAccountDetails != "" {
			rawAcctNum, _ = payments.DecryptString(cfg.PaymentEncryptionKey, acct.EncryptedAccountDetails)
		}

		payoutCurrency := acct.Currency
		if payoutCurrency == "" {
			payoutCurrency = "USD"
		}
		disburseMinor := ConvertFromUSDCents(pending, payoutCurrency, settings.ExchangeRatesJSON)
		ref := fmt.Sprintf("PO-%s-%d", strings.ToUpper(writer.Username), now.UnixNano()%1000000)

		res, err := prov.DisbursePayout(ctx, rt, payments.PayoutRequest{
			Reference:         ref,
			AmountMinor:       disburseMinor,
			Currency:          payoutCurrency,
			WriterName:        writer.DisplayName,
			WriterEmail:       writer.Email,
			PayoutMethod:      acct.PayoutMethod,
			ProviderAccountID: acct.ProviderAccountID,
			BankCode:          acct.BankCode,
			AccountNumber:     rawAcctNum,
			AccountHolderName: acct.AccountHolderName,
			Narration:         fmt.Sprintf("Tibeb automatic writer payout (%s)", now.Format("Jan 2006")),
		})

		payout := models.WriterPayout{
			WriterID:           wr.WriterID,
			AmountCents:        pending,
			Currency:           "USD",
			Mode:               "automatic",
			GatewayCode:        chosenGW.Code,
			DestinationSummary: formatPayoutDestination(acct),
			ProviderTransferID: res.TransferID,
			Attempts:           1,
			PeriodLabel:        now.Format("Jan 2, 2006") + " · Auto Payout",
			CreatedAt:          now,
		}
		if err != nil || res.Status == "failed" {
			payout.Status = "failed"
			if err != nil {
				payout.FailureReason = err.Error()
			} else {
				payout.FailureReason = res.Message
			}
			db.Create(&payout)
			summary.WritersFailed++
		} else {
			payout.Status = "paid"
			payout.PaidAt = &now
			db.Create(&payout)
			summary.WritersPaid++
			summary.WriterTotalCents += pending
		}
	}

	// Automatically settle OUR platform fee share into PlatformSettlement!
	if settings.AutoSweepPlatformFees {
		swept, _ := SweepPlatformFees(db, "auto_sweep")
		summary.PlatformSweptCents = swept
	}

	return summary, nil
}

// SweepPlatformFees transfers any unsettled platform fee earnings into our PlatformSettlement ledger.
func SweepPlatformFees(db *gorm.DB, settlementType string) (int, *models.PlatformSettlement) {
	settings := GetOrInitPaymentSettings(db)
	var totalFees int64
	db.Model(&models.SubscriptionTransaction{}).
		Where("status = ?", "succeeded").
		Select("COALESCE(SUM(platform_fee_cents), 0)").Scan(&totalFees)

	var alreadySettled int64
	db.Model(&models.PlatformSettlement{}).
		Where("status = ?", "settled").
		Select("COALESCE(SUM(amount_cents), 0)").Scan(&alreadySettled)

	available := int(totalFees - alreadySettled)
	if available <= 0 {
		return 0, nil
	}

	now := time.Now()
	st := models.PlatformSettlement{
		GatewayCode:        "platform_treasury",
		AmountCents:        available,
		Currency:           "USD",
		SettlementType:     settlementType,
		DestinationLabel:   fmt.Sprintf("%s (%s)", settings.PlatformTreasuryName, settings.PlatformTreasuryAccount),
		ProviderTransferID: fmt.Sprintf("TIBEB-FEE-%d", now.Unix()),
		Status:             "settled",
		PeriodLabel:        now.Format("Jan 2, 2006") + " · Platform Cut",
		SettledAt:          &now,
		CreatedAt:          now,
	}
	if err := db.Create(&st).Error; err != nil {
		return 0, nil
	}
	return available, &st
}

// StartAutomatedPayoutWorker runs a background goroutine that periodically checks and disburses automated writer & platform payouts.
func StartAutomatedPayoutWorker(ctx context.Context, db *gorm.DB, cfg *config.Config) {
	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				settings := GetOrInitPaymentSettings(db)
				if !settings.AutoPayoutEnabled {
					continue
				}
				summary, err := RunPayoutSweep(ctx, db, cfg, nil)
				if err != nil {
					log.Printf("[auto-payout] sweep error: %v", err)
				} else if summary.WritersPaid > 0 || summary.PlatformSweptCents > 0 {
					log.Printf("[auto-payout] disbursed %d writers ($%.2f), platform fee swept $%.2f",
						summary.WritersPaid, float64(summary.WriterTotalCents)/100.0, float64(summary.PlatformSweptCents)/100.0)
				}
			}
		}
	}()
}

func pickGatewayForPayoutMethod(method string, gwByType map[string]models.PaymentGateway, fallback *models.PaymentGateway) *models.PaymentGateway {
	want := ""
	switch method {
	case "stripe_connect":
		want = "stripe"
	case "chapa_bank", "telebirr":
		want = "chapa"
	case "paypal":
		want = "paypal"
	case "flutterwave_bank":
		want = "flutterwave"
	case "paystack_bank":
		want = "paystack"
	case "sandbox":
		want = "sandbox"
	case "bank_wire":
		want = "manual_bank"
	}
	if want != "" {
		if g, ok := gwByType[want]; ok {
			return &g
		}
	}
	if sbx, ok := gwByType["sandbox"]; ok {
		return &sbx
	}
	return fallback
}

func formatPayoutDestination(acct models.WriterPayoutAccount) string {
	switch acct.PayoutMethod {
	case "stripe_connect":
		return "Stripe Connect (" + acct.ProviderAccountID + ")"
	case "chapa_bank":
		return fmt.Sprintf("Chapa Bank · %s (%s)", acct.BankName, acct.AccountNumberMasked)
	case "telebirr":
		return fmt.Sprintf("Telebirr (%s)", acct.AccountNumberMasked)
	case "paypal":
		return "PayPal (" + acct.ProviderAccountID + ")"
	case "flutterwave_bank":
		return fmt.Sprintf("Flutterwave · %s (%s)", acct.BankName, acct.AccountNumberMasked)
	case "paystack_bank":
		return fmt.Sprintf("Paystack · %s (%s)", acct.BankName, acct.AccountNumberMasked)
	case "bank_wire":
		return fmt.Sprintf("Bank · %s (%s)", acct.BankName, acct.AccountNumberMasked)
	default:
		return "Sandbox Auto-Payout (" + acct.Currency + ")"
	}
}
