package payments

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// GatewaySecrets holds sensitive provider API keys stored encrypted at rest via AES-256-GCM.
type GatewaySecrets struct {
	SecretKey     string `json:"secret_key,omitempty"`
	WebhookSecret string `json:"webhook_secret,omitempty"`
	ClientSecret  string `json:"client_secret,omitempty"`
	PayoutAPIKey  string `json:"payout_api_key,omitempty"`
	EncryptionKey string `json:"encryption_key,omitempty"`
}

// GatewayPublicConfig holds non-secret configuration editable by Admin.
type GatewayPublicConfig struct {
	PublicKey          string `json:"public_key,omitempty"`
	ClientID           string `json:"client_id,omitempty"`
	BankName           string `json:"bank_name,omitempty"`
	AccountName        string `json:"account_name,omitempty"`
	AccountNumber      string `json:"account_number,omitempty"`
	MobileMoneyNumber  string `json:"mobile_money_number,omitempty"`
	Instructions       string `json:"instructions,omitempty"`
	CustomInitURL      string `json:"custom_init_url,omitempty"`
	CustomVerifyURL    string `json:"custom_verify_url,omitempty"`
	CustomPayoutURL    string `json:"custom_payout_url,omitempty"`
	CustomAuthHeader   string `json:"custom_auth_header,omitempty"` // e.g. "Authorization: Bearer {{secret_key}}"
	CustomURLJSONPath  string `json:"custom_url_json_path,omitempty"` // e.g. "data.checkout_url"
	WebhookSigHeader   string `json:"webhook_sig_header,omitempty"`   // e.g. "X-Signature"
}

// GatewayRuntime bundles decrypted secrets + public config passed to provider adapters.
type GatewayRuntime struct {
	Code        string
	Provider    string
	DisplayName string
	Mode        string // test | live
	Public      GatewayPublicConfig
	Secrets     GatewaySecrets
}

func ParsePublicConfig(raw []byte) GatewayPublicConfig {
	var cfg GatewayPublicConfig
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &cfg)
	}
	return cfg
}

type CheckoutRequest struct {
	Reference              string
	Title                  string
	Description            string
	Currency               string
	AmountMinor            int // e.g., cents for USD, santim for ETB
	PlatformFeeMinor       int
	CustomerEmail          string
	CustomerName           string
	ReturnURL              string
	CancelURL              string
	WebhookURL             string
	WriterSubaccountID     string // Optional: enables native split at checkout!
	WriterConnectAccountID string
	PlatformFeeBps         int
}

type CheckoutResponse struct {
	CheckoutURL    string
	ProviderRef    string
	InstantSuccess bool
	RequiresReview bool
	SplitMode      string // native_split | platform_collect
	Instructions   string
}

type VerifyResult struct {
	Paid        bool
	Status      string // succeeded | pending | failed | canceled
	ProviderRef string
	RawStatus   string
}

type WebhookEvent struct {
	EventType      string // payment.succeeded | payment.failed | payment.refunded | payout.paid | ignored
	Reference      string
	ProviderRef    string
	SignatureValid bool
}

type PayoutRequest struct {
	Reference         string
	AmountMinor       int
	Currency          string
	WriterName        string
	WriterEmail       string
	PayoutMethod      string // stripe_connect | chapa_bank | telebirr | paypal | flutterwave_bank | paystack_bank | bank_wire | sandbox
	ProviderAccountID string
	BankCode          string
	AccountNumber     string
	AccountHolderName string
	Narration         string
}

type PayoutResult struct {
	TransferID string
	Status     string // paid | processing | failed
	Message    string
}

// Provider defines the pluggable adapter interface for every payment method on Tibeb.
type Provider interface {
	Type() string
	CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error)
	VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error)
	ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error)
	DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error)
	TestConnection(ctx context.Context, gw GatewayRuntime) (string, error)
}

var registry = map[string]Provider{}

func init() {
	for _, p := range []Provider{
		&StripeProvider{},
		&ChapaProvider{},
		&PayPalProvider{},
		&FlutterwaveProvider{},
		&PaystackProvider{},
		&ManualBankProvider{},
		&CustomHTTPProvider{},
		&SandboxProvider{},
	} {
		registry[p.Type()] = p
	}
}

func GetProvider(providerType string) (Provider, error) {
	p, ok := registry[strings.ToLower(strings.TrimSpace(providerType))]
	if !ok {
		return nil, fmt.Errorf("unsupported payment provider type: %s", providerType)
	}
	return p, nil
}

func SupportedProviderTypes() []string {
	return []string{"stripe", "chapa", "paypal", "flutterwave", "paystack", "manual_bank", "custom_http", "sandbox"}
}
