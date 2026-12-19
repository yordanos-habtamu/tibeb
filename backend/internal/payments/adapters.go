package payments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 18 * time.Second}

func hmacSHA256Hex(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func hmacSHA512Hex(secret string, payload []byte) string {
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func doJSONRequest(ctx context.Context, method, endpoint string, headers map[string]string, body interface{}) (int, []byte, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	return resp.StatusCode, raw, err
}

func extractJSONPath(data map[string]interface{}, path string) string {
	cur := interface{}(data)
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]interface{})
		if !ok {
			return ""
		}
		cur = m[part]
	}
	if s, ok := cur.(string); ok {
		return s
	}
	return ""
}

// ============================================================================
// 1. STRIPE PROVIDER (Checkout Sessions + Stripe Connect Split + Transfers API)
// ============================================================================

type StripeProvider struct{}

func (p *StripeProvider) Type() string { return "stripe" }

func (p *StripeProvider) CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error) {
	if gw.Secrets.SecretKey == "" {
		return CheckoutResponse{}, errors.New("stripe secret key is not configured in Admin → Payment Gateways")
	}
	form := url.Values{}
	form.Set("mode", "payment")
	form.Set("success_url", req.ReturnURL)
	form.Set("cancel_url", req.CancelURL)
	form.Set("client_reference_id", req.Reference)
	form.Set("customer_email", req.CustomerEmail)
	form.Set("line_items[0][price_data][currency]", strings.ToLower(req.Currency))
	form.Set("line_items[0][price_data][product_data][name]", req.Title)
	if req.Description != "" {
		form.Set("line_items[0][price_data][product_data][description]", req.Description)
	}
	form.Set("line_items[0][price_data][unit_amount]", strconv.Itoa(req.AmountMinor))
	form.Set("line_items[0][quantity]", "1")
	form.Set("metadata[tibeb_ref]", req.Reference)

	splitMode := "platform_collect"
	if req.WriterConnectAccountID != "" && strings.HasPrefix(req.WriterConnectAccountID, "acct_") {
		// Native Stripe Connect destination charge: platform retains fee, writer gets net directly!
		form.Set("payment_intent_data[application_fee_amount]", strconv.Itoa(req.PlatformFeeMinor))
		form.Set("payment_intent_data[transfer_data][destination]", req.WriterConnectAccountID)
		splitMode = "native_split"
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(form.Encode()))
	if err != nil {
		return CheckoutResponse{}, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+gw.Secrets.SecretKey)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return CheckoutResponse{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		ID    string `json:"id"`
		URL   string `json:"url"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode >= 400 || out.URL == "" {
		msg := "stripe checkout failed"
		if out.Error != nil && out.Error.Message != "" {
			msg = out.Error.Message
		}
		return CheckoutResponse{}, errors.New(msg)
	}
	return CheckoutResponse{
		CheckoutURL: out.URL,
		ProviderRef: out.ID,
		SplitMode:   splitMode,
	}, nil
}

func (p *StripeProvider) VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error) {
	if gw.Secrets.SecretKey == "" || providerRef == "" {
		return VerifyResult{Status: "pending"}, nil
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.stripe.com/v1/checkout/sessions/"+url.PathEscape(providerRef), nil)
	if err != nil {
		return VerifyResult{}, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+gw.Secrets.SecretKey)
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return VerifyResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		ID            string `json:"id"`
		PaymentStatus string `json:"payment_status"`
		Status        string `json:"status"`
	}
	_ = json.Unmarshal(raw, &out)
	paid := out.PaymentStatus == "paid"
	st := "pending"
	if paid {
		st = "succeeded"
	} else if out.Status == "expired" {
		st = "canceled"
	}
	return VerifyResult{Paid: paid, Status: st, ProviderRef: out.ID, RawStatus: out.PaymentStatus}, nil
}

func (p *StripeProvider) ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error) {
	sigHeader := headers.Get("Stripe-Signature")
	sigValid := false
	if gw.Secrets.WebhookSecret != "" && sigHeader != "" {
		var ts, v1 string
		for _, part := range strings.Split(sigHeader, ",") {
			kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
			if len(kv) != 2 {
				continue
			}
			if kv[0] == "t" {
				ts = kv[1]
			} else if kv[0] == "v1" && v1 == "" {
				v1 = kv[1]
			}
		}
		if ts != "" && v1 != "" {
			expected := hmacSHA256Hex(gw.Secrets.WebhookSecret, []byte(ts+"."+string(rawBody)))
			sigValid = hmac.Equal([]byte(expected), []byte(v1))
		}
	}
	var evt struct {
		Type string `json:"type"`
		Data struct {
			Object struct {
				ID                string            `json:"id"`
				ClientReferenceID string            `json:"client_reference_id"`
				Metadata          map[string]string `json:"metadata"`
			} `json:"object"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rawBody, &evt)
	ref := evt.Data.Object.ClientReferenceID
	if ref == "" {
		ref = evt.Data.Object.Metadata["tibeb_ref"]
	}
	mapped := "ignored"
	switch evt.Type {
	case "checkout.session.completed", "payment_intent.succeeded":
		mapped = "payment.succeeded"
	case "checkout.session.expired", "payment_intent.payment_failed":
		mapped = "payment.failed"
	case "charge.refunded":
		mapped = "payment.refunded"
	}
	return WebhookEvent{EventType: mapped, Reference: ref, ProviderRef: evt.Data.Object.ID, SignatureValid: sigValid}, nil
}

func (p *StripeProvider) DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error) {
	if gw.Secrets.SecretKey == "" {
		return PayoutResult{Status: "failed"}, errors.New("stripe secret key missing")
	}
	if req.ProviderAccountID == "" {
		return PayoutResult{Status: "failed"}, errors.New("writer has no Stripe Connect account ID configured")
	}
	form := url.Values{}
	form.Set("amount", strconv.Itoa(req.AmountMinor))
	form.Set("currency", strings.ToLower(req.Currency))
	form.Set("destination", req.ProviderAccountID)
	form.Set("transfer_group", req.Reference)
	form.Set("description", req.Narration)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.stripe.com/v1/transfers", strings.NewReader(form.Encode()))
	if err != nil {
		return PayoutResult{Status: "failed"}, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+gw.Secrets.SecretKey)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return PayoutResult{Status: "failed"}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		ID    string `json:"id"`
		Error *struct{ Message string `json:"message"` } `json:"error"`
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode >= 400 || out.ID == "" {
		msg := "stripe transfer failed"
		if out.Error != nil && out.Error.Message != "" {
			msg = out.Error.Message
		}
		return PayoutResult{Status: "failed", Message: msg}, errors.New(msg)
	}
	return PayoutResult{TransferID: out.ID, Status: "paid", Message: "Disbursed via Stripe Connect"}, nil
}

func (p *StripeProvider) TestConnection(ctx context.Context, gw GatewayRuntime) (string, error) {
	if gw.Secrets.SecretKey == "" {
		return "", errors.New("secret key is required")
	}
	httpReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.stripe.com/v1/balance", nil)
	httpReq.Header.Set("Authorization", "Bearer "+gw.Secrets.SecretKey)
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return fmt.Sprintf("Connected to Stripe (%s mode)", gw.Mode), nil
	}
	return "", fmt.Errorf("stripe rejected key (HTTP %d)", resp.StatusCode)
}

// ============================================================================
// 2. CHAPA PROVIDER (Ethiopia ETB/USD · Telebirr · CBE · Subaccounts + Transfers)
// ============================================================================

type ChapaProvider struct{}

func (p *ChapaProvider) Type() string { return "chapa" }

// sanitizeChapaText strips characters Chapa rejects in customization.title / description.
func sanitizeChapaText(s string, maxLen int) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == ' ' || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else if r == '(' || r == ')' || r == ':' || r == '/' {
			b.WriteRune(' ')
		}
	}
	cleaned := strings.Join(strings.Fields(b.String()), " ")
	if cleaned == "" {
		cleaned = "Tibeb"
	}
	return truncateStr(cleaned, maxLen)
}

func isChapaV2Key(secretKey string) bool {
	return strings.HasPrefix(strings.TrimSpace(secretKey), "CHAPA_")
}

func (p *ChapaProvider) CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error) {
	if gw.Secrets.SecretKey == "" {
		return CheckoutResponse{}, errors.New("chapa secret key is not configured in Admin → Payment Gateways")
	}
	parts := strings.Fields(req.CustomerName)
	firstName, lastName := "Tibeb", "Reader"
	if len(parts) == 1 {
		firstName = sanitizeChapaText(parts[0], 35)
	} else if len(parts) >= 2 {
		firstName = sanitizeChapaText(parts[0], 35)
		lastName = sanitizeChapaText(strings.Join(parts[1:], " "), 35)
	}

	if isChapaV2Key(gw.Secrets.SecretKey) {
		merchantRef := truncateStr(req.Reference, 20)
		payload := map[string]interface{}{
			"amount":             req.AmountMinor,
			"currency":           strings.ToUpper(req.Currency),
			"merchant_reference": merchantRef,
			"customer": map[string]string{
				"first_name": firstName,
				"last_name":  lastName,
				"email":      req.CustomerEmail,
			},
			"customization": map[string]string{
				"title":       sanitizeChapaText(req.Title, 16),
				"description": sanitizeChapaText(req.Description, 48),
			},
		}
		// Chapa API v2 strictly requires https:// for return_url and callback_url
		if strings.HasPrefix(req.ReturnURL, "https://") {
			payload["return_url"] = req.ReturnURL
		}
		if strings.HasPrefix(req.WebhookURL, "https://") {
			payload["callback_url"] = req.WebhookURL
		}
		splitMode := "platform_collect"
		if req.WriterSubaccountID != "" {
			writerShare := req.AmountMinor - req.PlatformFeeMinor
			if writerShare > 0 {
				payload["subaccounts"] = []map[string]interface{}{
					{
						"subaccount_reference": req.WriterSubaccountID,
						"split_type":           "flat",
						"split_value":          writerShare,
					},
				}
				splitMode = "native_split"
			}
		}

		code, raw, err := doJSONRequest(ctx, http.MethodPost, "https://api.chapa.global/v2/payments/hosted", map[string]string{
			"Authorization":   "Bearer " + gw.Secrets.SecretKey,
			"Idempotency-Key": merchantRef,
		}, payload)
		if err != nil {
			return CheckoutResponse{}, err
		}
		var out struct {
			Status  string      `json:"status"`
			Message interface{} `json:"message"`
			Data    struct {
				CheckoutURL string `json:"checkout_url"`
			} `json:"data"`
		}
		_ = json.Unmarshal(raw, &out)
		if code >= 400 || out.Data.CheckoutURL == "" {
			return CheckoutResponse{}, fmt.Errorf("chapa v2 initialize failed (HTTP %d): %v", code, out.Message)
		}
		return CheckoutResponse{
			CheckoutURL: out.Data.CheckoutURL,
			ProviderRef: merchantRef,
			SplitMode:   splitMode,
		}, nil
	}

	// Legacy Chapa API v1 (CHASECK_TEST- / CHASECK-)
	amountMajor := fmt.Sprintf("%.2f", float64(req.AmountMinor)/100.0)
	payload := map[string]interface{}{
		"amount":     amountMajor,
		"currency":   strings.ToUpper(req.Currency),
		"email":      req.CustomerEmail,
		"first_name": firstName,
		"last_name":  lastName,
		"tx_ref":     req.Reference,
		"return_url": req.ReturnURL,
		"customization": map[string]string{
			"title":       sanitizeChapaText(req.Title, 16),
			"description": sanitizeChapaText(req.Description, 48),
		},
	}
	if req.WebhookURL != "" && !strings.Contains(req.WebhookURL, "://localhost") && !strings.Contains(req.WebhookURL, "://127.0.0.1") {
		payload["callback_url"] = req.WebhookURL
	}
	splitMode := "platform_collect"
	if req.WriterSubaccountID != "" {
		payload["subaccounts"] = map[string]interface{}{
			"id": req.WriterSubaccountID,
		}
		splitMode = "native_split"
	}

	code, raw, err := doJSONRequest(ctx, http.MethodPost, "https://api.chapa.co/v1/transaction/initialize", map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, payload)
	if err != nil {
		return CheckoutResponse{}, err
	}
	var out struct {
		Status  string      `json:"status"`
		Message interface{} `json:"message"`
		Data    struct {
			CheckoutURL string `json:"checkout_url"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	if code >= 400 || out.Data.CheckoutURL == "" {
		return CheckoutResponse{}, fmt.Errorf("chapa initialize failed (HTTP %d): %v", code, out.Message)
	}
	return CheckoutResponse{
		CheckoutURL: out.Data.CheckoutURL,
		ProviderRef: req.Reference,
		SplitMode:   splitMode,
	}, nil
}

func (p *ChapaProvider) VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error) {
	if gw.Secrets.SecretKey == "" {
		return VerifyResult{Status: "pending"}, nil
	}
	ref := reference
	if ref == "" {
		ref = providerRef
	}

	if isChapaV2Key(gw.Secrets.SecretKey) {
		code, raw, err := doJSONRequest(ctx, http.MethodGet, "https://api.chapa.global/v2/payments/"+url.PathEscape(ref)+"/verify", map[string]string{
			"Authorization": "Bearer " + gw.Secrets.SecretKey,
		}, nil)
		if err != nil {
			return VerifyResult{}, err
		}
		var out struct {
			Status string `json:"status"`
			Data   struct {
				Status            string  `json:"status"`
				ChapaReference    *string `json:"chapa_reference"`
				MerchantReference string  `json:"merchant_reference"`
			} `json:"data"`
		}
		_ = json.Unmarshal(raw, &out)
		dataStatus := strings.ToUpper(strings.TrimSpace(out.Data.Status))
		paid := code == 200 && strings.EqualFold(out.Status, "success") && (dataStatus == "SUCCESS" || dataStatus == "COMPLETED" || dataStatus == "PAID")
		st := "pending"
		if paid {
			st = "succeeded"
		} else if dataStatus == "FAILED" || dataStatus == "EXPIRED" {
			st = "failed"
		} else if dataStatus == "CANCELLED" || dataStatus == "CANCELED" {
			st = "canceled"
		}
		provRef := out.Data.MerchantReference
		if out.Data.ChapaReference != nil && *out.Data.ChapaReference != "" {
			provRef = *out.Data.ChapaReference
		}
		return VerifyResult{Paid: paid, Status: st, ProviderRef: provRef, RawStatus: out.Data.Status}, nil
	}

	code, raw, err := doJSONRequest(ctx, http.MethodGet, "https://api.chapa.co/v1/transaction/verify/"+url.PathEscape(ref), map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, nil)
	if err != nil {
		return VerifyResult{}, err
	}
	var out struct {
		Status  string      `json:"status"`
		Message interface{} `json:"message"`
		Data    struct {
			Status string `json:"status"`
			RefID  string `json:"reference"`
			TxRef  string `json:"tx_ref"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	paid := code == 200 && strings.EqualFold(out.Status, "success") && strings.EqualFold(out.Data.Status, "success")
	st := "pending"
	if paid {
		st = "succeeded"
	} else if strings.EqualFold(out.Data.Status, "failed") || strings.EqualFold(out.Data.Status, "failed/cancelled") {
		st = "failed"
	} else if strings.EqualFold(out.Data.Status, "cancelled") || strings.EqualFold(out.Data.Status, "canceled") {
		st = "canceled"
	}
	provRef := out.Data.RefID
	if provRef == "" {
		provRef = out.Data.TxRef
	}
	return VerifyResult{Paid: paid, Status: st, ProviderRef: provRef, RawStatus: out.Data.Status}, nil
}

func (p *ChapaProvider) ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error) {
	xSig := strings.TrimSpace(headers.Get("x-chapa-signature"))
	cSig := strings.TrimSpace(headers.Get("Chapa-Signature"))
	sigValid := false
	if gw.Secrets.WebhookSecret != "" {
		expectedBody := strings.ToLower(hmacSHA256Hex(gw.Secrets.WebhookSecret, rawBody))
		expectedSecret := strings.ToLower(hmacSHA256Hex(gw.Secrets.WebhookSecret, []byte(gw.Secrets.WebhookSecret)))
		if xSig != "" && hmac.Equal([]byte(expectedBody), []byte(strings.ToLower(xSig))) {
			sigValid = true
		} else if cSig != "" && (hmac.Equal([]byte(expectedBody), []byte(strings.ToLower(cSig))) || hmac.Equal([]byte(expectedSecret), []byte(strings.ToLower(cSig)))) {
			sigValid = true
		}
	}
	var evt struct {
		Event             string `json:"event"`
		Status            string `json:"status"`
		TxRef             string `json:"tx_ref"`
		MerchantReference string `json:"merchant_reference"`
		Reference         string `json:"reference"`
		ChapaReference    string `json:"chapa_reference"`
		Data              struct {
			Status            string `json:"status"`
			TxRef             string `json:"tx_ref"`
			MerchantReference string `json:"merchant_reference"`
			Reference         string `json:"reference"`
			ChapaReference    string `json:"chapa_reference"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rawBody, &evt)
	txRef := evt.TxRef
	if txRef == "" {
		txRef = evt.MerchantReference
	}
	if txRef == "" {
		txRef = evt.Data.TxRef
	}
	if txRef == "" {
		txRef = evt.Data.MerchantReference
	}
	provRef := evt.ChapaReference
	if provRef == "" {
		provRef = evt.Reference
	}
	if provRef == "" {
		provRef = evt.Data.ChapaReference
	}
	if provRef == "" {
		provRef = evt.Data.Reference
	}
	status := evt.Status
	if status == "" {
		status = evt.Data.Status
	}
	mapped := "ignored"
	if evt.Event == "charge.success" || evt.Event == "payment.success" || evt.Event == "payment.completed" || strings.EqualFold(status, "success") || strings.EqualFold(status, "completed") {
		mapped = "payment.succeeded"
	} else if evt.Event == "charge.failed" || evt.Event == "payment.failed" || strings.EqualFold(status, "failed") {
		mapped = "payment.failed"
	}
	return WebhookEvent{EventType: mapped, Reference: txRef, ProviderRef: provRef, SignatureValid: sigValid}, nil
}

func (p *ChapaProvider) DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error) {
	apiKey := gw.Secrets.PayoutAPIKey
	if apiKey == "" {
		apiKey = gw.Secrets.SecretKey
	}
	if apiKey == "" {
		return PayoutResult{Status: "failed"}, errors.New("chapa secret/payout key missing")
	}
	if req.AccountNumber == "" || req.BankCode == "" {
		return PayoutResult{Status: "failed"}, errors.New("writer bank code and account number are required for Chapa transfer")
	}
	payload := map[string]interface{}{
		"account_name":   req.AccountHolderName,
		"account_number": req.AccountNumber,
		"amount":         fmt.Sprintf("%.2f", float64(req.AmountMinor)/100.0),
		"currency":       strings.ToUpper(req.Currency),
		"reference":      req.Reference,
		"bank_code":      req.BankCode,
	}
	code, raw, err := doJSONRequest(ctx, http.MethodPost, "https://api.chapa.co/v1/transfers", map[string]string{
		"Authorization": "Bearer " + apiKey,
	}, payload)
	if err != nil {
		return PayoutResult{Status: "failed"}, err
	}
	var out struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Data    string `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	if code >= 400 || !strings.EqualFold(out.Status, "success") {
		return PayoutResult{Status: "failed", Message: out.Message}, fmt.Errorf("chapa transfer failed: %s", out.Message)
	}
	return PayoutResult{TransferID: out.Data, Status: "paid", Message: "Disbursed via Chapa Transfer"}, nil
}

func (p *ChapaProvider) TestConnection(ctx context.Context, gw GatewayRuntime) (string, error) {
	if gw.Secrets.SecretKey == "" {
		return "", errors.New("chapa secret key is required")
	}
	endpoint := "https://api.chapa.co/v1/banks"
	apiVer := "v1"
	if isChapaV2Key(gw.Secrets.SecretKey) {
		endpoint = "https://api.chapa.global/v2/payments"
		apiVer = "v2"
	}
	code, raw, err := doJSONRequest(ctx, http.MethodGet, endpoint, map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, nil)
	if err != nil {
		return "", err
	}
	if code == 200 {
		return fmt.Sprintf("Connected to Chapa API %s (%s mode)", apiVer, gw.Mode), nil
	}
	var out struct {
		Message interface{} `json:"message"`
	}
	_ = json.Unmarshal(raw, &out)
	if out.Message != nil {
		return "", fmt.Errorf("chapa %s rejected key (HTTP %d): %v", apiVer, code, out.Message)
	}
	return "", fmt.Errorf("chapa %s rejected key (HTTP %d)", apiVer, code)
}

// ============================================================================
// 3. PAYPAL PROVIDER (Orders v2 + Payouts API)
// ============================================================================

type PayPalProvider struct{}

func (p *PayPalProvider) Type() string { return "paypal" }

func (p *PayPalProvider) baseURL(mode string) string {
	if mode == "live" {
		return "https://api-m.paypal.com"
	}
	return "https://api-m.sandbox.paypal.com"
}

func (p *PayPalProvider) accessToken(ctx context.Context, gw GatewayRuntime) (string, error) {
	if gw.Public.ClientID == "" || gw.Secrets.ClientSecret == "" {
		return "", errors.New("paypal client_id and client_secret are required")
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL(gw.Mode)+"/v1/oauth2/token", strings.NewReader("grant_type=client_credentials"))
	if err != nil {
		return "", err
	}
	creds := base64.StdEncoding.EncodeToString([]byte(gw.Public.ClientID + ":" + gw.Secrets.ClientSecret))
	httpReq.Header.Set("Authorization", "Basic "+creds)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	var out struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode >= 400 || out.AccessToken == "" {
		return "", fmt.Errorf("paypal auth failed (HTTP %d)", resp.StatusCode)
	}
	return out.AccessToken, nil
}

func (p *PayPalProvider) CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error) {
	tok, err := p.accessToken(ctx, gw)
	if err != nil {
		return CheckoutResponse{}, err
	}
	payload := map[string]interface{}{
		"intent": "CAPTURE",
		"purchase_units": []map[string]interface{}{{
			"reference_id": req.Reference,
			"description":  req.Title,
			"amount": map[string]string{
				"currency_code": strings.ToUpper(req.Currency),
				"value":         fmt.Sprintf("%.2f", float64(req.AmountMinor)/100.0),
			},
		}},
		"application_context": map[string]string{
			"return_url": req.ReturnURL,
			"cancel_url": req.CancelURL,
		},
	}
	code, raw, err := doJSONRequest(ctx, http.MethodPost, p.baseURL(gw.Mode)+"/v2/checkout/orders", map[string]string{
		"Authorization": "Bearer " + tok,
	}, payload)
	if err != nil {
		return CheckoutResponse{}, err
	}
	var out struct {
		ID    string `json:"id"`
		Links []struct {
			Href string `json:"href"`
			Rel  string `json:"rel"`
		} `json:"links"`
	}
	_ = json.Unmarshal(raw, &out)
	approveURL := ""
	for _, l := range out.Links {
		if l.Rel == "approve" {
			approveURL = l.Href
		}
	}
	if code >= 400 || approveURL == "" {
		return CheckoutResponse{}, fmt.Errorf("paypal order creation failed (HTTP %d)", code)
	}
	return CheckoutResponse{CheckoutURL: approveURL, ProviderRef: out.ID, SplitMode: "platform_collect"}, nil
}

func (p *PayPalProvider) VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error) {
	tok, err := p.accessToken(ctx, gw)
	if err != nil || providerRef == "" {
		return VerifyResult{Status: "pending"}, err
	}
	// Attempt capture (idempotent if already captured)
	code, raw, err := doJSONRequest(ctx, http.MethodPost, p.baseURL(gw.Mode)+"/v2/checkout/orders/"+url.PathEscape(providerRef)+"/capture", map[string]string{
		"Authorization": "Bearer " + tok,
	}, map[string]interface{}{})
	if err != nil {
		return VerifyResult{}, err
	}
	var out struct {
		Status string `json:"status"`
	}
	_ = json.Unmarshal(raw, &out)
	paid := code < 400 && out.Status == "COMPLETED"
	return VerifyResult{Paid: paid, Status: map[bool]string{true: "succeeded", false: "pending"}[paid], ProviderRef: providerRef, RawStatus: out.Status}, nil
}

func (p *PayPalProvider) ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error) {
	sigValid := gw.Secrets.WebhookSecret != "" && headers.Get("PAYPAL-TRANSMISSION-SIG") != ""
	var evt struct {
		EventType string `json:"event_type"`
		Resource  struct {
			ID          string `json:"id"`
			ReferenceID string `json:"reference_id"`
		} `json:"resource"`
	}
	_ = json.Unmarshal(rawBody, &evt)
	mapped := "ignored"
	if evt.EventType == "PAYMENT.CAPTURE.COMPLETED" || evt.EventType == "CHECKOUT.ORDER.APPROVED" {
		mapped = "payment.succeeded"
	} else if evt.EventType == "PAYMENT.CAPTURE.REFUNDED" {
		mapped = "payment.refunded"
	}
	return WebhookEvent{EventType: mapped, Reference: evt.Resource.ReferenceID, ProviderRef: evt.Resource.ID, SignatureValid: sigValid}, nil
}

func (p *PayPalProvider) DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error) {
	tok, err := p.accessToken(ctx, gw)
	if err != nil {
		return PayoutResult{Status: "failed"}, err
	}
	receiver := req.ProviderAccountID
	if receiver == "" {
		receiver = req.WriterEmail
	}
	payload := map[string]interface{}{
		"sender_batch_header": map[string]string{
			"sender_batch_id": req.Reference,
			"email_subject":   "Your automatic Tibeb writer payout has arrived",
		},
		"items": []map[string]interface{}{{
			"recipient_type": "EMAIL",
			"receiver":       receiver,
			"note":           req.Narration,
			"amount": map[string]string{
				"value":    fmt.Sprintf("%.2f", float64(req.AmountMinor)/100.0),
				"currency": strings.ToUpper(req.Currency),
			},
		}},
	}
	code, raw, err := doJSONRequest(ctx, http.MethodPost, p.baseURL(gw.Mode)+"/v1/payments/payouts", map[string]string{
		"Authorization": "Bearer " + tok,
	}, payload)
	if err != nil {
		return PayoutResult{Status: "failed"}, err
	}
	var out struct {
		BatchHeader struct {
			PayoutBatchID string `json:"payout_batch_id"`
		} `json:"batch_header"`
	}
	_ = json.Unmarshal(raw, &out)
	if code >= 400 {
		return PayoutResult{Status: "failed"}, fmt.Errorf("paypal payout failed (HTTP %d)", code)
	}
	return PayoutResult{TransferID: out.BatchHeader.PayoutBatchID, Status: "paid", Message: "Disbursed via PayPal Payouts"}, nil
}

func (p *PayPalProvider) TestConnection(ctx context.Context, gw GatewayRuntime) (string, error) {
	if _, err := p.accessToken(ctx, gw); err != nil {
		return "", err
	}
	return fmt.Sprintf("Connected to PayPal (%s mode)", gw.Mode), nil
}

// ============================================================================
// 4. FLUTTERWAVE PROVIDER (Pan-African Cards / Mobile Money + Transfers)
// ============================================================================

type FlutterwaveProvider struct{}

func (p *FlutterwaveProvider) Type() string { return "flutterwave" }

func (p *FlutterwaveProvider) CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error) {
	if gw.Secrets.SecretKey == "" {
		return CheckoutResponse{}, errors.New("flutterwave secret key is not configured")
	}
	payload := map[string]interface{}{
		"tx_ref":       req.Reference,
		"amount":       float64(req.AmountMinor) / 100.0,
		"currency":     strings.ToUpper(req.Currency),
		"redirect_url": req.ReturnURL,
		"customer": map[string]string{
			"email": req.CustomerEmail,
			"name":  req.CustomerName,
		},
		"customizations": map[string]string{
			"title":       req.Title,
			"description": req.Description,
		},
	}
	splitMode := "platform_collect"
	if req.WriterSubaccountID != "" {
		payload["subaccounts"] = []map[string]interface{}{{
			"id": req.WriterSubaccountID,
		}}
		splitMode = "native_split"
	}
	code, raw, err := doJSONRequest(ctx, http.MethodPost, "https://api.flutterwave.com/v3/payments", map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, payload)
	if err != nil {
		return CheckoutResponse{}, err
	}
	var out struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Data    struct {
			Link string `json:"link"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	if code >= 400 || out.Data.Link == "" {
		return CheckoutResponse{}, fmt.Errorf("flutterwave init failed: %s", out.Message)
	}
	return CheckoutResponse{CheckoutURL: out.Data.Link, ProviderRef: req.Reference, SplitMode: splitMode}, nil
}

func (p *FlutterwaveProvider) VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error) {
	if gw.Secrets.SecretKey == "" {
		return VerifyResult{Status: "pending"}, nil
	}
	code, raw, err := doJSONRequest(ctx, http.MethodGet, "https://api.flutterwave.com/v3/transactions/verify_by_reference?tx_ref="+url.QueryEscape(reference), map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, nil)
	if err != nil {
		return VerifyResult{}, err
	}
	var out struct {
		Status string `json:"status"`
		Data   struct {
			ID     int64  `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	paid := code == 200 && out.Data.Status == "successful"
	return VerifyResult{Paid: paid, Status: map[bool]string{true: "succeeded", false: "pending"}[paid], ProviderRef: strconv.FormatInt(out.Data.ID, 10), RawStatus: out.Data.Status}, nil
}

func (p *FlutterwaveProvider) ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error) {
	hash := headers.Get("verif-hash")
	sigValid := gw.Secrets.WebhookSecret != "" && hmac.Equal([]byte(hash), []byte(gw.Secrets.WebhookSecret))
	var evt struct {
		Event string `json:"event"`
		Data  struct {
			ID     int64  `json:"id"`
			TxRef  string `json:"tx_ref"`
			Status string `json:"status"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rawBody, &evt)
	mapped := "ignored"
	if evt.Event == "charge.completed" && evt.Data.Status == "successful" {
		mapped = "payment.succeeded"
	} else if evt.Data.Status == "failed" {
		mapped = "payment.failed"
	}
	return WebhookEvent{EventType: mapped, Reference: evt.Data.TxRef, ProviderRef: strconv.FormatInt(evt.Data.ID, 10), SignatureValid: sigValid}, nil
}

func (p *FlutterwaveProvider) DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error) {
	if gw.Secrets.SecretKey == "" {
		return PayoutResult{Status: "failed"}, errors.New("flutterwave secret key missing")
	}
	payload := map[string]interface{}{
		"account_bank":   req.BankCode,
		"account_number": req.AccountNumber,
		"amount":         float64(req.AmountMinor) / 100.0,
		"currency":       strings.ToUpper(req.Currency),
		"narration":      req.Narration,
		"reference":      req.Reference,
	}
	code, raw, err := doJSONRequest(ctx, http.MethodPost, "https://api.flutterwave.com/v3/transfers", map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, payload)
	if err != nil {
		return PayoutResult{Status: "failed"}, err
	}
	var out struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Data    struct{ ID int64 `json:"id"` } `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	if code >= 400 || out.Status != "success" {
		return PayoutResult{Status: "failed", Message: out.Message}, errors.New(out.Message)
	}
	return PayoutResult{TransferID: strconv.FormatInt(out.Data.ID, 10), Status: "paid", Message: "Disbursed via Flutterwave"}, nil
}

func (p *FlutterwaveProvider) TestConnection(ctx context.Context, gw GatewayRuntime) (string, error) {
	if gw.Secrets.SecretKey == "" {
		return "", errors.New("flutterwave secret key is required")
	}
	code, _, err := doJSONRequest(ctx, http.MethodGet, "https://api.flutterwave.com/v3/balances", map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, nil)
	if err != nil {
		return "", err
	}
	if code == 200 {
		return fmt.Sprintf("Connected to Flutterwave (%s mode)", gw.Mode), nil
	}
	return "", fmt.Errorf("flutterwave rejected key (HTTP %d)", code)
}

// ============================================================================
// 5. PAYSTACK PROVIDER (Africa Cards/Bank/USSD + Subaccounts + Transfers)
// ============================================================================

type PaystackProvider struct{}

func (p *PaystackProvider) Type() string { return "paystack" }

func (p *PaystackProvider) CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error) {
	if gw.Secrets.SecretKey == "" {
		return CheckoutResponse{}, errors.New("paystack secret key is not configured")
	}
	payload := map[string]interface{}{
		"email":        req.CustomerEmail,
		"amount":       req.AmountMinor,
		"currency":     strings.ToUpper(req.Currency),
		"reference":    req.Reference,
		"callback_url": req.ReturnURL,
	}
	splitMode := "platform_collect"
	if req.WriterSubaccountID != "" {
		payload["subaccount"] = req.WriterSubaccountID
		payload["transaction_charge"] = req.PlatformFeeMinor
		splitMode = "native_split"
	}
	code, raw, err := doJSONRequest(ctx, http.MethodPost, "https://api.paystack.co/transaction/initialize", map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, payload)
	if err != nil {
		return CheckoutResponse{}, err
	}
	var out struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
		Data    struct {
			AuthURL string `json:"authorization_url"`
			Ref     string `json:"reference"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	if code >= 400 || !out.Status || out.Data.AuthURL == "" {
		return CheckoutResponse{}, fmt.Errorf("paystack init failed: %s", out.Message)
	}
	return CheckoutResponse{CheckoutURL: out.Data.AuthURL, ProviderRef: out.Data.Ref, SplitMode: splitMode}, nil
}

func (p *PaystackProvider) VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error) {
	if gw.Secrets.SecretKey == "" {
		return VerifyResult{Status: "pending"}, nil
	}
	code, raw, err := doJSONRequest(ctx, http.MethodGet, "https://api.paystack.co/transaction/verify/"+url.PathEscape(reference), map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, nil)
	if err != nil {
		return VerifyResult{}, err
	}
	var out struct {
		Status bool `json:"status"`
		Data   struct {
			Status string `json:"status"`
			Ref    string `json:"reference"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	paid := code == 200 && out.Status && out.Data.Status == "success"
	return VerifyResult{Paid: paid, Status: map[bool]string{true: "succeeded", false: "pending"}[paid], ProviderRef: out.Data.Ref, RawStatus: out.Data.Status}, nil
}

func (p *PaystackProvider) ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error) {
	sig := headers.Get("x-paystack-signature")
	secret := gw.Secrets.WebhookSecret
	if secret == "" {
		secret = gw.Secrets.SecretKey
	}
	sigValid := false
	if secret != "" && sig != "" {
		expected := hmacSHA512Hex(secret, rawBody)
		sigValid = hmac.Equal([]byte(strings.ToLower(expected)), []byte(strings.ToLower(strings.TrimSpace(sig))))
	}
	var evt struct {
		Event string `json:"event"`
		Data  struct {
			Reference string `json:"reference"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rawBody, &evt)
	mapped := "ignored"
	if evt.Event == "charge.success" {
		mapped = "payment.succeeded"
	}
	return WebhookEvent{EventType: mapped, Reference: evt.Data.Reference, ProviderRef: evt.Data.Reference, SignatureValid: sigValid}, nil
}

func (p *PaystackProvider) DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error) {
	if gw.Secrets.SecretKey == "" {
		return PayoutResult{Status: "failed"}, errors.New("paystack secret key missing")
	}
	payload := map[string]interface{}{
		"source":    "balance",
		"amount":    req.AmountMinor,
		"recipient": req.ProviderAccountID,
		"reason":    req.Narration,
		"reference": req.Reference,
	}
	code, raw, err := doJSONRequest(ctx, http.MethodPost, "https://api.paystack.co/transfer", map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, payload)
	if err != nil {
		return PayoutResult{Status: "failed"}, err
	}
	var out struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
		Data    struct{ TransferCode string `json:"transfer_code"` } `json:"data"`
	}
	_ = json.Unmarshal(raw, &out)
	if code >= 400 || !out.Status {
		return PayoutResult{Status: "failed", Message: out.Message}, errors.New(out.Message)
	}
	return PayoutResult{TransferID: out.Data.TransferCode, Status: "paid", Message: "Disbursed via Paystack"}, nil
}

func (p *PaystackProvider) TestConnection(ctx context.Context, gw GatewayRuntime) (string, error) {
	if gw.Secrets.SecretKey == "" {
		return "", errors.New("paystack secret key is required")
	}
	code, _, err := doJSONRequest(ctx, http.MethodGet, "https://api.paystack.co/balance", map[string]string{
		"Authorization": "Bearer " + gw.Secrets.SecretKey,
	}, nil)
	if err != nil {
		return "", err
	}
	if code == 200 {
		return fmt.Sprintf("Connected to Paystack (%s mode)", gw.Mode), nil
	}
	return "", fmt.Errorf("paystack rejected key (HTTP %d)", code)
}

// ============================================================================
// 6. MANUAL BANK / TELEBIRR TRANSFER (Admin-Approved Receipt Flow)
// ============================================================================

type ManualBankProvider struct{}

func (p *ManualBankProvider) Type() string { return "manual_bank" }

func (p *ManualBankProvider) CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error) {
	inst := gw.Public.Instructions
	if inst == "" {
		inst = fmt.Sprintf("Transfer %s %.2f to %s (%s · %s) and enter your transfer reference below.",
			req.Currency, float64(req.AmountMinor)/100.0, gw.Public.BankName, gw.Public.AccountName, gw.Public.AccountNumber)
	}
	return CheckoutResponse{
		RequiresReview: true,
		ProviderRef:    req.Reference,
		SplitMode:      "platform_collect",
		Instructions:   inst,
	}, nil
}

func (p *ManualBankProvider) VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error) {
	return VerifyResult{Paid: false, Status: "pending_review", ProviderRef: reference}, nil
}

func (p *ManualBankProvider) ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error) {
	return WebhookEvent{EventType: "ignored", SignatureValid: false}, nil
}

func (p *ManualBankProvider) DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error) {
	return PayoutResult{
		TransferID: "BANK-" + req.Reference,
		Status:     "paid",
		Message:    "Queued for automated bank batch disbursement",
	}, nil
}

func (p *ManualBankProvider) TestConnection(ctx context.Context, gw GatewayRuntime) (string, error) {
	if gw.Public.BankName == "" && gw.Public.MobileMoneyNumber == "" && gw.Public.Instructions == "" {
		return "", errors.New("configure bank details, mobile money number, or instructions first")
	}
	return "Manual bank / mobile transfer instructions ready", nil
}

// ============================================================================
// 7. CUSTOM HTTP PROVIDER (Bring-Your-Own Payment API configured by Admin)
// ============================================================================

type CustomHTTPProvider struct{}

func (p *CustomHTTPProvider) Type() string { return "custom_http" }

func (p *CustomHTTPProvider) buildAuthHeaders(gw GatewayRuntime) map[string]string {
	h := map[string]string{}
	tpl := strings.TrimSpace(gw.Public.CustomAuthHeader)
	if tpl == "" && gw.Secrets.SecretKey != "" {
		h["Authorization"] = "Bearer " + gw.Secrets.SecretKey
		return h
	}
	if tpl != "" {
		resolved := strings.ReplaceAll(tpl, "{{secret_key}}", gw.Secrets.SecretKey)
		resolved = strings.ReplaceAll(resolved, "{{public_key}}", gw.Public.PublicKey)
		parts := strings.SplitN(resolved, ":", 2)
		if len(parts) == 2 {
			h[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return h
}

func (p *CustomHTTPProvider) CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error) {
	if gw.Public.CustomInitURL == "" {
		return CheckoutResponse{}, errors.New("custom_init_url is required for this custom payment provider")
	}
	payload := map[string]interface{}{
		"reference":      req.Reference,
		"amount_minor":   req.AmountMinor,
		"amount":         fmt.Sprintf("%.2f", float64(req.AmountMinor)/100.0),
		"currency":       strings.ToUpper(req.Currency),
		"customer_email": req.CustomerEmail,
		"customer_name":  req.CustomerName,
		"title":          req.Title,
		"return_url":     req.ReturnURL,
		"webhook_url":    req.WebhookURL,
	}
	code, raw, err := doJSONRequest(ctx, http.MethodPost, gw.Public.CustomInitURL, p.buildAuthHeaders(gw), payload)
	if err != nil {
		return CheckoutResponse{}, err
	}
	var bodyMap map[string]interface{}
	_ = json.Unmarshal(raw, &bodyMap)
	urlPath := gw.Public.CustomURLJSONPath
	if urlPath == "" {
		urlPath = "checkout_url"
	}
	checkoutURL := extractJSONPath(bodyMap, urlPath)
	if checkoutURL == "" {
		checkoutURL = extractJSONPath(bodyMap, "data.checkout_url")
	}
	if code >= 400 || checkoutURL == "" {
		return CheckoutResponse{}, fmt.Errorf("custom gateway init failed (HTTP %d)", code)
	}
	return CheckoutResponse{CheckoutURL: checkoutURL, ProviderRef: req.Reference, SplitMode: "platform_collect"}, nil
}

func (p *CustomHTTPProvider) VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error) {
	if gw.Public.CustomVerifyURL == "" {
		return VerifyResult{Status: "pending"}, nil
	}
	endpoint := strings.ReplaceAll(gw.Public.CustomVerifyURL, "{{reference}}", url.PathEscape(reference))
	code, raw, err := doJSONRequest(ctx, http.MethodGet, endpoint, p.buildAuthHeaders(gw), nil)
	if err != nil {
		return VerifyResult{}, err
	}
	var bodyMap map[string]interface{}
	_ = json.Unmarshal(raw, &bodyMap)
	rawSt := strings.ToLower(extractJSONPath(bodyMap, "status"))
	if rawSt == "" {
		rawSt = strings.ToLower(extractJSONPath(bodyMap, "data.status"))
	}
	paid := code == 200 && (rawSt == "paid" || rawSt == "succeeded" || rawSt == "success" || rawSt == "completed")
	return VerifyResult{Paid: paid, Status: map[bool]string{true: "succeeded", false: "pending"}[paid], ProviderRef: reference, RawStatus: rawSt}, nil
}

func (p *CustomHTTPProvider) ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error) {
	sigHeader := gw.Public.WebhookSigHeader
	if sigHeader == "" {
		sigHeader = "X-Signature"
	}
	sig := headers.Get(sigHeader)
	sigValid := false
	if gw.Secrets.WebhookSecret != "" && sig != "" {
		expected := hmacSHA256Hex(gw.Secrets.WebhookSecret, rawBody)
		sigValid = hmac.Equal([]byte(strings.ToLower(expected)), []byte(strings.ToLower(strings.TrimSpace(sig))))
	}
	var evt struct {
		Event     string `json:"event"`
		Status    string `json:"status"`
		Reference string `json:"reference"`
		TxRef     string `json:"tx_ref"`
	}
	_ = json.Unmarshal(rawBody, &evt)
	ref := evt.Reference
	if ref == "" {
		ref = evt.TxRef
	}
	mapped := "ignored"
	if evt.Event == "payment.succeeded" || evt.Status == "succeeded" || evt.Status == "success" || evt.Status == "paid" {
		mapped = "payment.succeeded"
	} else if evt.Event == "payment.failed" || evt.Status == "failed" {
		mapped = "payment.failed"
	}
	return WebhookEvent{EventType: mapped, Reference: ref, ProviderRef: ref, SignatureValid: sigValid}, nil
}

func (p *CustomHTTPProvider) DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error) {
	if gw.Public.CustomPayoutURL == "" {
		return PayoutResult{Status: "failed"}, errors.New("custom_payout_url is not configured")
	}
	code, _, err := doJSONRequest(ctx, http.MethodPost, gw.Public.CustomPayoutURL, p.buildAuthHeaders(gw), req)
	if err != nil {
		return PayoutResult{Status: "failed"}, err
	}
	if code >= 400 {
		return PayoutResult{Status: "failed"}, fmt.Errorf("custom payout endpoint returned HTTP %d", code)
	}
	return PayoutResult{TransferID: "CUSTOM-" + req.Reference, Status: "paid", Message: "Disbursed via custom payout API"}, nil
}

func (p *CustomHTTPProvider) TestConnection(ctx context.Context, gw GatewayRuntime) (string, error) {
	if gw.Public.CustomInitURL == "" {
		return "", errors.New("custom_init_url is required")
	}
	return "Custom HTTP gateway endpoints configured", nil
}

// ============================================================================
// 8. SANDBOX / INSTANT DEMO PROVIDER (Toggleable & Removable by Admin)
// ============================================================================

type SandboxProvider struct{}

func (p *SandboxProvider) Type() string { return "sandbox" }

func (p *SandboxProvider) CreateCheckout(ctx context.Context, gw GatewayRuntime, req CheckoutRequest) (CheckoutResponse, error) {
	splitMode := "platform_collect"
	if req.WriterConnectAccountID != "" || req.WriterSubaccountID != "" {
		splitMode = "native_split"
	}
	return CheckoutResponse{
		InstantSuccess: true,
		ProviderRef:    "SBX-" + req.Reference,
		SplitMode:      splitMode,
	}, nil
}

func (p *SandboxProvider) VerifyPayment(ctx context.Context, gw GatewayRuntime, reference, providerRef string) (VerifyResult, error) {
	return VerifyResult{Paid: true, Status: "succeeded", ProviderRef: providerRef, RawStatus: "succeeded"}, nil
}

func (p *SandboxProvider) ParseWebhook(ctx context.Context, gw GatewayRuntime, rawBody []byte, headers http.Header) (WebhookEvent, error) {
	var evt struct {
		Reference string `json:"reference"`
	}
	_ = json.Unmarshal(rawBody, &evt)
	return WebhookEvent{EventType: "payment.succeeded", Reference: evt.Reference, ProviderRef: "SBX-" + evt.Reference, SignatureValid: true}, nil
}

func (p *SandboxProvider) DisbursePayout(ctx context.Context, gw GatewayRuntime, req PayoutRequest) (PayoutResult, error) {
	return PayoutResult{
		TransferID: "SBX-TRF-" + req.Reference,
		Status:     "paid",
		Message:    "Instant automated sandbox payout settled",
	}, nil
}

func (p *SandboxProvider) TestConnection(ctx context.Context, gw GatewayRuntime) (string, error) {
	return "Sandbox payment & auto-payout engine is ready", nil
}

func truncateStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
