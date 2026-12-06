package payments

import (
	"context"
	"net/http"
	"testing"
)

func TestSecretsEncryptionAndMasking(t *testing.T) {
	master := "super-secret-master-key-for-tibeb-2026"
	orig := GatewaySecrets{
		SecretKey:     "sk_live_51NexampleSecretKey9988",
		WebhookSecret: "whsec_exampleWebhookSecret1234",
		PayoutAPIKey:  "pay_key_abcdef123456",
	}
	enc, err := EncryptSecrets(master, orig)
	if err != nil {
		t.Fatalf("EncryptSecrets failed: %v", err)
	}
	if enc == "" || enc == orig.SecretKey {
		t.Fatalf("expected encrypted ciphertext")
	}
	dec, err := DecryptSecrets(master, enc)
	if err != nil {
		t.Fatalf("DecryptSecrets failed: %v", err)
	}
	if dec.SecretKey != orig.SecretKey || dec.WebhookSecret != orig.WebhookSecret || dec.PayoutAPIKey != orig.PayoutAPIKey {
		t.Fatalf("round-trip mismatch: got %+v", dec)
	}
	if _, err := DecryptSecrets("wrong-master-key", enc); err == nil {
		t.Fatalf("expected decryption with wrong key to fail")
	}
	masked := MaskSecret(orig.SecretKey)
	if masked != "sk_l••••9988" {
		t.Fatalf("unexpected mask: %s", masked)
	}
}

func TestWebhookSignatureVerifiers(t *testing.T) {
	ctx := context.Background()

	// 1. Stripe HMAC-SHA256
	stripeBody := []byte(`{"type":"checkout.session.completed","data":{"object":{"id":"cs_123","client_reference_id":"TIBEB-100"}}}`)
	ts := "1700000000"
	sig := hmacSHA256Hex("whsec_test", []byte(ts+"."+string(stripeBody)))
	h := http.Header{}
	h.Set("Stripe-Signature", "t="+ts+",v1="+sig)
	sp, _ := GetProvider("stripe")
	ev, err := sp.ParseWebhook(ctx, GatewayRuntime{Secrets: GatewaySecrets{WebhookSecret: "whsec_test"}}, stripeBody, h)
	if err != nil || !ev.SignatureValid || ev.EventType != "payment.succeeded" || ev.Reference != "TIBEB-100" {
		t.Fatalf("stripe webhook failed: %+v err=%v", ev, err)
	}
	// Tampered Stripe body must fail signature check
	evBad, _ := sp.ParseWebhook(ctx, GatewayRuntime{Secrets: GatewaySecrets{WebhookSecret: "whsec_test"}}, []byte(`{"tampered":true}`), h)
	if evBad.SignatureValid {
		t.Fatalf("expected tampered stripe webhook to fail signature check")
	}

	// 2. Chapa HMAC-SHA256
	chapaBody := []byte(`{"event":"charge.success","status":"success","tx_ref":"TIBEB-CHAPA-1","reference":"AP123"}`)
	ch := http.Header{}
	ch.Set("x-chapa-signature", hmacSHA256Hex("chapa_wh_sec", chapaBody))
	cp, _ := GetProvider("chapa")
	cev, _ := cp.ParseWebhook(ctx, GatewayRuntime{Secrets: GatewaySecrets{WebhookSecret: "chapa_wh_sec"}}, chapaBody, ch)
	if !cev.SignatureValid || cev.EventType != "payment.succeeded" || cev.Reference != "TIBEB-CHAPA-1" {
		t.Fatalf("chapa webhook failed: %+v", cev)
	}

	// 3. Paystack HMAC-SHA512
	psBody := []byte(`{"event":"charge.success","data":{"reference":"TIBEB-PS-1"}}`)
	ph := http.Header{}
	ph.Set("x-paystack-signature", hmacSHA512Hex("ps_sec", psBody))
	pp, _ := GetProvider("paystack")
	pev, _ := pp.ParseWebhook(ctx, GatewayRuntime{Secrets: GatewaySecrets{WebhookSecret: "ps_sec"}}, psBody, ph)
	if !pev.SignatureValid || pev.EventType != "payment.succeeded" || pev.Reference != "TIBEB-PS-1" {
		t.Fatalf("paystack webhook failed: %+v", pev)
	}

	// 4. Flutterwave verif-hash
	flwBody := []byte(`{"event":"charge.completed","data":{"id":999,"tx_ref":"TIBEB-FLW-1","status":"successful"}}`)
	fh := http.Header{}
	fh.Set("verif-hash", "flw_hash_secret")
	fp, _ := GetProvider("flutterwave")
	fev, _ := fp.ParseWebhook(ctx, GatewayRuntime{Secrets: GatewaySecrets{WebhookSecret: "flw_hash_secret"}}, flwBody, fh)
	if !fev.SignatureValid || fev.EventType != "payment.succeeded" || fev.Reference != "TIBEB-FLW-1" {
		t.Fatalf("flutterwave webhook failed: %+v", fev)
	}

	// 5. Custom HTTP HMAC-SHA256
	cusBody := []byte(`{"event":"payment.succeeded","reference":"TIBEB-CUS-1"}`)
	cush := http.Header{}
	cush.Set("X-My-Sig", hmacSHA256Hex("custom_sec", cusBody))
	cusp, _ := GetProvider("custom_http")
	cusev, _ := cusp.ParseWebhook(ctx, GatewayRuntime{
		Public:  GatewayPublicConfig{WebhookSigHeader: "X-My-Sig"},
		Secrets: GatewaySecrets{WebhookSecret: "custom_sec"},
	}, cusBody, cush)
	if !cusev.SignatureValid || cusev.EventType != "payment.succeeded" || cusev.Reference != "TIBEB-CUS-1" {
		t.Fatalf("custom webhook failed: %+v", cusev)
	}
}
