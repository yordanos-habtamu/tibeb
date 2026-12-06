"use client";

import React, { useCallback, useEffect, useState } from "react";
import {
  CheckCircle2,
  Copy,
  CreditCard,
  DollarSign,
  Edit3,
  KeyRound,
  Landmark,
  Loader2,
  Play,
  Plus,
  RefreshCw,
  ShieldCheck,
  Trash2,
  Webhook,
  X,
  XCircle,
} from "lucide-react";
import { apiFetch } from "@/lib/api";
import {
  AdminPaymentGatewayDTO,
  AdminPaymentSettingsDTO,
  AdminPlatformRevenuePayload,
  PaymentProviderType,
  PaymentWebhookEventDTO,
  PendingManualCheckoutRow,
} from "@/lib/types";
import { formatUSD } from "./AnalyticsChart";

const PROVIDER_META: Record<
  PaymentProviderType,
  { label: string; hint: string; defaultCurrencies: string[]; accent: string }
> = {
  stripe: {
    label: "Stripe",
    hint: "Global cards, Apple Pay & Stripe Connect automatic splits/transfers",
    defaultCurrencies: ["USD", "EUR", "GBP"],
    accent: "#252E5B",
  },
  chapa: {
    label: "Chapa (Ethiopia)",
    hint: "ETB/USD · Telebirr, CBE Birr, Amole, cards & automated bank transfers",
    defaultCurrencies: ["ETB", "USD"],
    accent: "#1B6B4F",
  },
  paypal: {
    label: "PayPal",
    hint: "PayPal Wallet & Cards (Orders v2) + PayPal Payouts API",
    defaultCurrencies: ["USD", "EUR", "GBP"],
    accent: "#1E3A8A",
  },
  flutterwave: {
    label: "Flutterwave",
    hint: "Pan-African cards, M-Pesa, mobile money & automated transfers",
    defaultCurrencies: ["USD", "KES", "NGN"],
    accent: "#B55029",
  },
  paystack: {
    label: "Paystack",
    hint: "African cards, bank transfer, USSD & automated transfers",
    defaultCurrencies: ["NGN", "USD", "KES"],
    accent: "#0F766E",
  },
  manual_bank: {
    label: "Manual Bank / Telebirr Transfer",
    hint: "Show your bank or Telebirr details; reader submits reference for approval",
    defaultCurrencies: ["ETB", "USD"],
    accent: "#6D3354",
  },
  custom_http: {
    label: "Custom HTTP Provider",
    hint: "Connect any external payment & payout API with your own URLs & HMAC secret",
    defaultCurrencies: ["USD", "ETB"],
    accent: "#1E1914",
  },
  sandbox: {
    label: "Sandbox / Instant Demo",
    hint: "Simulated instant checkout & instant auto-payout for testing/demos",
    defaultCurrencies: ["USD"],
    accent: "#1B6B4F",
  },
};

export function AdminPaymentsTab({ onNotify }: { onNotify: (msg: string) => void }) {
  const [subTab, setSubTab] = useState<"gateways" | "treasury" | "settings" | "approvals" | "webhooks">(
    "gateways"
  );

  const [gateways, setGateways] = useState<AdminPaymentGatewayDTO[]>([]);
  const [settings, setSettings] = useState<AdminPaymentSettingsDTO | null>(null);
  const [fxRates, setFxRates] = useState<Record<string, number>>({
    USD: 1,
    ETB: 125,
    EUR: 0.92,
    GBP: 0.79,
    KES: 129,
    NGN: 1550,
  });
  const [revenue, setRevenue] = useState<AdminPlatformRevenuePayload | null>(null);
  const [pending, setPending] = useState<PendingManualCheckoutRow[]>([]);
  const [webhooks, setWebhooks] = useState<PaymentWebhookEventDTO[]>([]);

  const [testingId, setTestingId] = useState<string | null>(null);
  const [sweeping, setSweeping] = useState(false);

  // Add / Edit Gateway Modal State
  const [modalOpen, setModalOpen] = useState(false);
  const [editingGW, setEditingGW] = useState<AdminPaymentGatewayDTO | null>(null);
  const [fType, setFType] = useState<PaymentProviderType>("chapa");
  const [fCode, setFCode] = useState("");
  const [fName, setFName] = useState("");
  const [fDesc, setFDesc] = useState("");
  const [fBadge, setFBadge] = useState("");
  const [fAccent, setFAccent] = useState("#252E5B");
  const [fMode, setFMode] = useState<"test" | "live">("test");
  const [fEnabled, setFEnabled] = useState(true);
  const [fSort, setFSort] = useState("10");
  const [fCurrencies, setFCurrencies] = useState("ETB, USD");
  const [fCheckout, setFCheckout] = useState(true);
  const [fPayouts, setFPayouts] = useState(true);
  const [fSplit, setFSplit] = useState(true);

  // Public config fields
  const [fPublicKey, setFPublicKey] = useState("");
  const [fClientID, setFClientID] = useState("");
  const [fBankName, setFBankName] = useState("");
  const [fAccountName, setFAccountName] = useState("");
  const [fAccountNumber, setFAccountNumber] = useState("");
  const [fMobileNumber, setFMobileNumber] = useState("");
  const [fInstructions, setFInstructions] = useState("");
  const [fCustomInit, setFCustomInit] = useState("");
  const [fCustomVerify, setFCustomVerify] = useState("");
  const [fCustomPayout, setFCustomPayout] = useState("");
  const [fCustomAuth, setFCustomAuth] = useState("");
  const [fCustomPath, setFCustomPath] = useState("checkout_url");
  const [fWebhookHeader, setFWebhookHeader] = useState("X-Signature");

  // Secret keys (blank on edit preserves existing encrypted key)
  const [fSecretKey, setFSecretKey] = useState("");
  const [fWebhookSecret, setFWebhookSecret] = useState("");
  const [fClientSecret, setFClientSecret] = useState("");
  const [fPayoutKey, setFPayoutKey] = useState("");
  const [fClearSecrets, setFClearSecrets] = useState(false);
  const [savingGW, setSavingGW] = useState(false);

  // Global Settings Form State
  const [feePct, setFeePct] = useState("10");
  const [flatFeeDollars, setFlatFeeDollars] = useState("0");
  const [autoPayoutOn, setAutoPayoutOn] = useState(true);
  const [payoutCadence, setPayoutCadence] = useState<"instant" | "daily" | "weekly" | "monthly">("instant");
  const [holdDays, setHoldDays] = useState("0");
  const [minPayoutDollars, setMinPayoutDollars] = useState("5");
  const [treasuryName, setTreasuryName] = useState("");
  const [treasuryAcct, setTreasuryAcct] = useState("");
  const [autoSweepPlatform, setAutoSweepPlatform] = useState(true);
  const [paywallHeadline, setPaywallHeadline] = useState("");
  const [paywallFooter, setPaywallFooter] = useState("");
  const [allowFree, setAllowFree] = useState(true);
  const [allowFounding, setAllowFounding] = useState(true);
  const [savingSettings, setSavingSettings] = useState(false);

  const loadAll = useCallback(() => {
    apiFetch<{ gateways: AdminPaymentGatewayDTO[] }>("/admin/payments/gateways")
      .then((r) => setGateways(r.gateways || []))
      .catch(() => {});

    apiFetch<{ settings: AdminPaymentSettingsDTO; exchange_rates: Record<string, number> }>(
      "/admin/payments/settings"
    )
      .then((r) => {
        setSettings(r.settings);
        if (r.exchange_rates) setFxRates(r.exchange_rates);
        setFeePct(String((r.settings.platform_fee_bps || 1000) / 100));
        setFlatFeeDollars(String((r.settings.flat_fee_cents || 0) / 100));
        setAutoPayoutOn(r.settings.auto_payout_enabled);
        setPayoutCadence(r.settings.payout_cadence);
        setHoldDays(String(r.settings.payout_hold_days || 0));
        setMinPayoutDollars(String((r.settings.min_payout_cents || 500) / 100));
        setTreasuryName(r.settings.platform_treasury_name || "");
        setTreasuryAcct(r.settings.platform_treasury_account || "");
        setAutoSweepPlatform(r.settings.auto_sweep_platform_fees);
        setPaywallHeadline(r.settings.paywall_headline || "");
        setPaywallFooter(r.settings.paywall_footer_note || "");
        setAllowFree(r.settings.allow_free_tier);
        setAllowFounding(r.settings.allow_founding_tier);
      })
      .catch(() => {});

    apiFetch<AdminPlatformRevenuePayload>("/admin/payments/platform-revenue")
      .then(setRevenue)
      .catch(() => {});

    apiFetch<{ pending: PendingManualCheckoutRow[] }>("/admin/payments/pending")
      .then((r) => setPending(r.pending || []))
      .catch(() => {});

    apiFetch<{ webhooks: PaymentWebhookEventDTO[] }>("/admin/payments/webhooks")
      .then((r) => setWebhooks(r.webhooks || []))
      .catch(() => {});
  }, []);

  useEffect(() => {
    loadAll();
  }, [loadAll]);

  const openAddModal = (presetType: PaymentProviderType = "chapa") => {
    const meta = PROVIDER_META[presetType];
    setEditingGW(null);
    setFType(presetType);
    setFCode("");
    setFName(meta.label);
    setFDesc(meta.hint);
    setFBadge(presetType === "chapa" ? "ETB / Cards" : presetType === "stripe" ? "Global" : "");
    setFAccent(meta.accent);
    setFMode("test");
    setFEnabled(true);
    setFSort(String((gateways.length + 1) * 5));
    setFCurrencies(meta.defaultCurrencies.join(", "));
    setFCheckout(true);
    setFPayouts(presetType !== "manual_bank");
    setFSplit(["stripe", "chapa", "flutterwave", "paystack", "sandbox"].includes(presetType));
    setFPublicKey("");
    setFClientID("");
    setFBankName("");
    setFAccountName("");
    setFAccountNumber("");
    setFMobileNumber("");
    setFInstructions("");
    setFCustomInit("");
    setFCustomVerify("");
    setFCustomPayout("");
    setFCustomAuth("Authorization: Bearer {{secret_key}}");
    setFCustomPath("checkout_url");
    setFWebhookHeader("X-Signature");
    setFSecretKey("");
    setFWebhookSecret("");
    setFClientSecret("");
    setFPayoutKey("");
    setFClearSecrets(false);
    setModalOpen(true);
  };

  const openEditModal = (g: AdminPaymentGatewayDTO) => {
    setEditingGW(g);
    setFType(g.provider_type);
    setFCode(g.code);
    setFName(g.display_name);
    setFDesc(g.description || "");
    setFBadge(g.badge_text || "");
    setFAccent(g.accent_color || "#252E5B");
    setFMode(g.mode);
    setFEnabled(g.enabled);
    setFSort(String(g.sort_order));
    setFCurrencies((g.supported_currencies || ["USD"]).join(", "));
    setFCheckout(g.supports_checkout);
    setFPayouts(g.supports_payouts);
    setFSplit(g.supports_native_split);
    setFPublicKey(g.public_config?.public_key || "");
    setFClientID(g.public_config?.client_id || "");
    setFBankName(g.public_config?.bank_name || "");
    setFAccountName(g.public_config?.account_name || "");
    setFAccountNumber(g.public_config?.account_number || "");
    setFMobileNumber(g.public_config?.mobile_money_number || "");
    setFInstructions(g.public_config?.instructions || "");
    setFCustomInit(g.public_config?.custom_init_url || "");
    setFCustomVerify(g.public_config?.custom_verify_url || "");
    setFCustomPayout(g.public_config?.custom_payout_url || "");
    setFCustomAuth(g.public_config?.custom_auth_header || "");
    setFCustomPath(g.public_config?.custom_url_json_path || "checkout_url");
    setFWebhookHeader(g.public_config?.webhook_sig_header || "X-Signature");
    // Leave secret inputs blank on edit so existing encrypted keys remain untouched unless replaced!
    setFSecretKey("");
    setFWebhookSecret("");
    setFClientSecret("");
    setFPayoutKey("");
    setFClearSecrets(false);
    setModalOpen(true);
  };

  const handleSaveGateway = async (e: React.FormEvent) => {
    e.preventDefault();
    setSavingGW(true);
    try {
      const currencies = fCurrencies
        .split(",")
        .map((c) => c.trim().toUpperCase())
        .filter(Boolean);

      const payload = {
        code: fCode.trim(),
        provider_type: fType,
        display_name: fName.trim(),
        description: fDesc.trim(),
        badge_text: fBadge.trim(),
        accent_color: fAccent,
        enabled: fEnabled,
        mode: fMode,
        sort_order: Number(fSort) || 10,
        supports_checkout: fCheckout,
        supports_payouts: fPayouts,
        supports_native_split: fSplit,
        supported_currencies: currencies.length ? currencies : ["USD"],
        public_config: {
          public_key: fPublicKey.trim(),
          client_id: fClientID.trim(),
          bank_name: fBankName.trim(),
          account_name: fAccountName.trim(),
          account_number: fAccountNumber.trim(),
          mobile_money_number: fMobileNumber.trim(),
          instructions: fInstructions.trim(),
          custom_init_url: fCustomInit.trim(),
          custom_verify_url: fCustomVerify.trim(),
          custom_payout_url: fCustomPayout.trim(),
          custom_auth_header: fCustomAuth.trim(),
          custom_url_json_path: fCustomPath.trim(),
          webhook_sig_header: fWebhookHeader.trim(),
        },
        secrets: {
          secret_key: fSecretKey.trim(),
          webhook_secret: fWebhookSecret.trim(),
          client_secret: fClientSecret.trim(),
          payout_api_key: fPayoutKey.trim(),
        },
        clear_secrets: fClearSecrets,
      };

      if (editingGW) {
        await apiFetch(`/admin/payments/gateways/${editingGW.id}`, {
          method: "PATCH",
          body: JSON.stringify(payload),
        });
        onNotify(`Updated payment method "${fName}"`);
      } else {
        await apiFetch("/admin/payments/gateways", {
          method: "POST",
          body: JSON.stringify(payload),
        });
        onNotify(`Added payment method "${fName}"`);
      }
      setModalOpen(false);
      loadAll();
    } catch (err: unknown) {
      alert(err instanceof Error ? err.message : "Could not save payment method");
    } finally {
      setSavingGW(false);
    }
  };

  const handleToggleEnabled = async (g: AdminPaymentGatewayDTO) => {
    await apiFetch(`/admin/payments/gateways/${g.id}`, {
      method: "PATCH",
      body: JSON.stringify({ enabled: !g.enabled }),
    });
    onNotify(`${g.display_name} ${!g.enabled ? "enabled" : "disabled"}`);
    loadAll();
  };

  const handleDeleteGateway = async (g: AdminPaymentGatewayDTO) => {
    if (
      !confirm(
        `Remove payment method "${g.display_name}"? Past transaction history is safely preserved.`
      )
    )
      return;
    await apiFetch(`/admin/payments/gateways/${g.id}`, { method: "DELETE" });
    onNotify(`Removed "${g.display_name}"`);
    loadAll();
  };

  const handleTestGateway = async (g: AdminPaymentGatewayDTO) => {
    setTestingId(g.id);
    try {
      const res = await apiFetch<{ ok: boolean; message: string }>(
        `/admin/payments/gateways/${g.id}/test`,
        { method: "POST" }
      );
      onNotify(res.message);
      loadAll();
    } finally {
      setTestingId(null);
    }
  };

  const handleSaveSettings = async (e: React.FormEvent) => {
    e.preventDefault();
    setSavingSettings(true);
    try {
      await apiFetch("/admin/payments/settings", {
        method: "PATCH",
        body: JSON.stringify({
          platform_fee_bps: Math.round((Number(feePct) || 10) * 100),
          flat_fee_cents: Math.round((Number(flatFeeDollars) || 0) * 100),
          exchange_rates: fxRates,
          auto_payout_enabled: autoPayoutOn,
          payout_cadence: payoutCadence,
          payout_hold_days: Number(holdDays) || 0,
          min_payout_cents: Math.round((Number(minPayoutDollars) || 5) * 100),
          platform_treasury_name: treasuryName,
          platform_treasury_account: treasuryAcct,
          auto_sweep_platform_fees: autoSweepPlatform,
          paywall_headline: paywallHeadline,
          paywall_footer_note: paywallFooter,
          allow_free_tier: allowFree,
          allow_founding_tier: allowFounding,
        }),
      });
      onNotify("Global payment gate & auto-payout settings saved!");
      loadAll();
    } finally {
      setSavingSettings(false);
    }
  };

  const handleRunAutoPayoutSweep = async () => {
    setSweeping(true);
    try {
      const res = await apiFetch<{
        summary: {
          writers_paid: number;
          writer_total_cents: number;
          platform_swept_cents: number;
        };
      }>("/admin/payments/payouts/run", { method: "POST" });
      onNotify(
        `Auto-payout sweep complete: paid ${res.summary.writers_paid} writers (${formatUSD(
          res.summary.writer_total_cents
        )}), swept ${formatUSD(res.summary.platform_swept_cents)} to our platform treasury!`
      );
      loadAll();
    } finally {
      setSweeping(false);
    }
  };

  const handleSweepPlatformOnly = async () => {
    setSweeping(true);
    try {
      const res = await apiFetch<{ swept_cents: number }>("/admin/payments/platform-revenue/sweep", {
        method: "POST",
      });
      onNotify(`Swept ${formatUSD(res.swept_cents)} into our Platform Treasury!`);
      loadAll();
    } catch (err: unknown) {
      onNotify(err instanceof Error ? err.message : "Nothing to sweep");
    } finally {
      setSweeping(false);
    }
  };

  const handleRetryPayout = async (id: string) => {
    await apiFetch(`/admin/payments/payouts/${id}/retry`, { method: "POST" });
    onNotify("Retried automatic payout");
    loadAll();
  };

  const handleApprovePending = async (id: string) => {
    await apiFetch(`/admin/payments/checkouts/${id}/approve`, { method: "POST" });
    onNotify("Manual transfer approved & subscription activated!");
    loadAll();
  };

  const handleRejectPending = async (id: string) => {
    const reason = prompt("Reason for rejecting transfer (optional):") || "Reference not found";
    await apiFetch(`/admin/payments/checkouts/${id}/reject`, {
      method: "POST",
      body: JSON.stringify({ reason }),
    });
    onNotify("Manual transfer rejected");
    loadAll();
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="text-xs font-bold uppercase tracking-[0.15em] text-[#B55029]">
            Multi-Provider Gateway &amp; Automated Payouts
          </p>
          <h1 className="font-display text-3xl sm:text-4xl font-bold mt-0.5">
            Payment Gateways &amp; Treasury
          </h1>
          <p className="text-xs text-[#5C5349] mt-1">
            Add, edit, rotate encrypted API keys, or remove any payment method. Manage automated writer disbursements &amp; our platform payouts.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            disabled={sweeping}
            onClick={handleRunAutoPayoutSweep}
            className="btn-outline !min-h-[42px] text-xs sm:text-sm"
          >
            {sweeping ? <Loader2 className="w-4 h-4 animate-spin" /> : <Play className="w-4 h-4 text-emerald-700" />}
            Run Auto-Payout Sweep
          </button>
          <button
            type="button"
            onClick={() => openAddModal("chapa")}
            className="btn-clay !min-h-[42px] text-xs sm:text-sm"
          >
            <Plus className="w-4 h-4" />
            Add Payment Method
          </button>
        </div>
      </div>

      {/* Sub-navigation Pills */}
      <div className="flex flex-wrap items-center gap-2">
        {[
          { id: "gateways", label: `Payment Methods (${gateways.length})`, icon: CreditCard },
          { id: "treasury", label: "Our Payouts & Auto-Disbursements", icon: Landmark },
          { id: "settings", label: "Fee %, Currencies & Auto-Payout Rules", icon: DollarSign },
          {
            id: "approvals",
            label: `Manual Approvals${pending.length > 0 ? ` (${pending.length})` : ""}`,
            icon: ShieldCheck,
          },
          { id: "webhooks", label: `Webhooks (${webhooks.length})`, icon: Webhook },
        ].map((item) => {
          const Icon = item.icon;
          const active = subTab === item.id;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => setSubTab(item.id as typeof subTab)}
              className={`min-h-[40px] px-4 rounded-xl border text-xs font-bold inline-flex items-center gap-2 cursor-pointer transition ${
                active
                  ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                  : "bg-[#FFFDF9] text-[#5C5349] border-[#1E1914]/20 hover:border-[#1E1914]"
              }`}
            >
              <Icon className="w-3.5 h-3.5" />
              {item.label}
            </button>
          );
        })}
      </div>

      {/* SUBTAB 1: PAYMENT METHODS CRUD + ENCRYPTED KEY VAULT */}
      {subTab === "gateways" && (
        <div className="space-y-4">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            {gateways.map((g) => (
              <div key={g.id} className="tibeb-card p-5 flex flex-col justify-between gap-4">
                <div>
                  <div className="flex items-start justify-between gap-3">
                    <div className="flex items-center gap-3 min-w-0">
                      <span
                        className="w-10 h-10 rounded-xl text-white flex items-center justify-center shrink-0"
                        style={{ backgroundColor: g.accent_color || "#252E5B" }}
                      >
                        <CreditCard className="w-5 h-5" />
                      </span>
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <h3 className="font-display text-lg font-bold truncate">
                            {g.display_name}
                          </h3>
                          <span
                            className={`text-[10px] font-bold uppercase px-2 py-0.5 rounded-full ${
                              g.mode === "live"
                                ? "bg-emerald-700 text-white"
                                : "bg-amber-100 text-amber-900"
                            }`}
                          >
                            {g.mode}
                          </span>
                          <span className="text-[10px] font-mono px-1.5 py-0.5 rounded bg-[#EFE7D6] text-[#5C5349]">
                            {g.provider_type}
                          </span>
                        </div>
                        <p className="text-xs text-[#5C5349] mt-0.5 line-clamp-2">
                          {g.description}
                        </p>
                      </div>
                    </div>

                    <button
                      type="button"
                      onClick={() => handleToggleEnabled(g)}
                      className={`shrink-0 px-3 py-1.5 rounded-full text-xs font-bold cursor-pointer transition ${
                        g.enabled
                          ? "bg-emerald-800 text-white"
                          : "bg-[#EFE7D6] text-[#5C5349]"
                      }`}
                    >
                      {g.enabled ? "Enabled" : "Disabled"}
                    </button>
                  </div>

                  {/* Capabilities + Currencies + Masked Key Vault Status */}
                  <div className="mt-4 flex flex-wrap gap-1.5 text-[11px]">
                    {g.supports_checkout && (
                      <span className="px-2 py-0.5 rounded-md bg-[#F6F0E4] border border-[#1E1914]/15 font-semibold">
                        Reader Checkout
                      </span>
                    )}
                    {g.supports_payouts && (
                      <span className="px-2 py-0.5 rounded-md bg-emerald-50 border border-emerald-200 text-emerald-900 font-semibold">
                        Auto-Payouts ✓
                      </span>
                    )}
                    {g.supports_native_split && (
                      <span className="px-2 py-0.5 rounded-md bg-[#252E5B]/10 text-[#252E5B] font-semibold">
                        Native Split
                      </span>
                    )}
                    {(g.supported_currencies || []).map((cur) => (
                      <span
                        key={cur}
                        className="px-2 py-0.5 rounded-md bg-[#EFE7D6] font-mono font-bold"
                      >
                        {cur}
                      </span>
                    ))}
                  </div>

                  {/* Masked Keys + Webhook URL */}
                  <div className="mt-3 p-3 rounded-xl bg-[#F6F0E4] text-xs space-y-1">
                    <div className="flex flex-wrap items-center gap-3 text-[11px] text-[#5C5349]">
                      <span className="inline-flex items-center gap-1">
                        <KeyRound className="w-3 h-3 text-[#B55029]" />
                        Secret:{" "}
                        <strong className="font-mono text-[#1E1914]">
                          {g.secrets_status.has_secret_key
                            ? g.secrets_status.secret_key_masked
                            : "not set"}
                        </strong>
                      </span>
                      {g.secrets_status.has_webhook_secret && (
                        <span>
                          Webhook:{" "}
                          <strong className="font-mono text-[#1E1914]">
                            {g.secrets_status.webhook_masked}
                          </strong>
                        </span>
                      )}
                      {g.secrets_status.has_payout_api_key && (
                        <span>
                          Payout Key:{" "}
                          <strong className="font-mono text-[#1E1914]">
                            {g.secrets_status.payout_key_masked}
                          </strong>
                        </span>
                      )}
                    </div>

                    {g.provider_type !== "manual_bank" && g.provider_type !== "sandbox" && (
                      <div className="flex items-center justify-between gap-2 pt-1">
                        <span className="font-mono text-[10px] text-[#5C5349] truncate">
                          Webhook: {g.webhook_url}
                        </span>
                        <button
                          type="button"
                          onClick={() => {
                            navigator.clipboard?.writeText(g.webhook_url);
                            onNotify("Webhook URL copied!");
                          }}
                          className="text-[11px] font-semibold text-[#B55029] inline-flex items-center gap-1 shrink-0 cursor-pointer"
                        >
                          <Copy className="w-3 h-3" />
                          Copy
                        </button>
                      </div>
                    )}

                    {g.last_test_status && (
                      <p
                        className={`text-[11px] font-semibold pt-0.5 ${
                          g.last_test_status.startsWith("OK") ? "text-emerald-800" : "text-red-700"
                        }`}
                      >
                        {g.last_test_status}
                      </p>
                    )}
                  </div>
                </div>

                {/* Actions */}
                <div className="flex flex-wrap items-center gap-2 pt-2 border-t border-[#1E1914]/12">
                  <button
                    type="button"
                    onClick={() => openEditModal(g)}
                    className="min-h-[38px] px-3.5 rounded-xl border border-[#1E1914]/25 bg-white text-xs font-bold inline-flex items-center gap-1.5 hover:border-[#B55029] cursor-pointer"
                  >
                    <Edit3 className="w-3.5 h-3.5" />
                    Edit &amp; Keys
                  </button>
                  <button
                    type="button"
                    disabled={testingId === g.id}
                    onClick={() => handleTestGateway(g)}
                    className="min-h-[38px] px-3.5 rounded-xl border border-[#1E1914]/25 bg-white text-xs font-semibold inline-flex items-center gap-1.5 cursor-pointer"
                  >
                    {testingId === g.id ? (
                      <Loader2 className="w-3.5 h-3.5 animate-spin" />
                    ) : (
                      <RefreshCw className="w-3.5 h-3.5" />
                    )}
                    Test Keys
                  </button>
                  <button
                    type="button"
                    onClick={() => handleDeleteGateway(g)}
                    className="ml-auto min-h-[38px] px-3 rounded-xl border border-red-200 text-red-700 hover:bg-red-50 text-xs font-semibold inline-flex items-center gap-1 cursor-pointer"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                    Remove
                  </button>
                </div>
              </div>
            ))}
          </div>

          {/* Quick-Add Provider Palette */}
          <div className="tibeb-card p-5">
            <h3 className="font-display text-base font-bold mb-2">
              Quick-Add Another Payment Provider
            </h3>
            <div className="flex flex-wrap gap-2">
              {(Object.keys(PROVIDER_META) as PaymentProviderType[]).map((pt) => (
                <button
                  key={pt}
                  type="button"
                  onClick={() => openAddModal(pt)}
                  className="px-3.5 py-2 rounded-xl border border-[#1E1914]/20 bg-[#FFFDF9] hover:border-[#B55029] text-xs font-semibold inline-flex items-center gap-1.5 cursor-pointer"
                >
                  <Plus className="w-3.5 h-3.5 text-[#B55029]" />
                  {PROVIDER_META[pt].label}
                </button>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* SUBTAB 2: OUR PLATFORM PAYOUTS & AUTOMATED WRITER DISBURSEMENTS */}
      {subTab === "treasury" && revenue && (
        <div className="space-y-6">
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
            <div className="tibeb-card p-5 bg-[#1C1713] text-[#FAF6EE]">
              <p className="text-xs font-semibold text-[#D4CBC0]">Our Platform Fees Earned</p>
              <p className="font-display text-3xl font-bold text-[#E39A76] mt-1">
                {formatUSD(revenue.summary.platform_fees_earned)}
              </p>
              <p className="text-[11px] text-[#A89E92] mt-1">
                From {formatUSD(revenue.summary.total_gross_cents)} gross volume
              </p>
            </div>
            <div className="tibeb-card p-5">
              <p className="text-xs font-semibold text-[#5C5349]">Settled to Our Treasury</p>
              <p className="font-display text-3xl font-bold text-emerald-800 mt-1">
                {formatUSD(revenue.summary.platform_settled_cents)}
              </p>
              <p className="text-[11px] text-[#7A7065] mt-1 truncate">
                {revenue.summary.treasury_name}
              </p>
            </div>
            <div className="tibeb-card p-5">
              <p className="text-xs font-semibold text-[#5C5349]">Unsettled Platform Cut</p>
              <p className="font-display text-3xl font-bold text-[#252E5B] mt-1">
                {formatUSD(revenue.summary.platform_available_cents)}
              </p>
              {revenue.summary.platform_available_cents > 0 ? (
                <button
                  type="button"
                  disabled={sweeping}
                  onClick={handleSweepPlatformOnly}
                  className="mt-1.5 text-xs font-bold text-[#B55029] underline cursor-pointer"
                >
                  Sweep to our account now →
                </button>
              ) : (
                <p className="text-[11px] text-emerald-800 mt-1">All platform fees settled ✓</p>
              )}
            </div>
            <div className="tibeb-card p-5">
              <p className="text-xs font-semibold text-[#5C5349]">Auto Writer Payouts Sent</p>
              <p className="font-display text-3xl font-bold mt-1">
                {formatUSD(revenue.summary.writer_paid_out_cents)}
              </p>
              <p className="text-[11px] text-[#7A7065] mt-1">
                {formatUSD(revenue.summary.writer_pending_cents)} queued · Cadence:{" "}
                <strong className="capitalize">{revenue.summary.payout_cadence}</strong>
              </p>
            </div>
          </div>

          {/* Per-Gateway Revenue Split */}
          {revenue.by_gateway.length > 0 && (
            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-3">Revenue by Payment Method</h2>
              <div className="overflow-x-auto">
                <table className="w-full text-sm text-left min-w-[540px]">
                  <thead className="border-b border-[#1E1914]/15 text-[11px] uppercase text-[#5C5349]">
                    <tr>
                      <th className="py-2 pr-3">Gateway</th>
                      <th className="py-2 px-2 text-right">Payments</th>
                      <th className="py-2 px-2 text-right">Gross</th>
                      <th className="py-2 px-2 text-right">Our Platform Cut</th>
                      <th className="py-2 pl-2 text-right">Writers Net</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#1E1914]/10">
                    {revenue.by_gateway.map((b) => (
                      <tr key={b.gateway_code}>
                        <td className="py-2.5 pr-3 font-semibold">
                          {b.gateway_name || b.gateway_code}{" "}
                          <span className="text-xs font-mono text-[#7A7065]">({b.gateway_code})</span>
                        </td>
                        <td className="py-2.5 px-2 text-right">{b.tx_count}</td>
                        <td className="py-2.5 px-2 text-right">{formatUSD(b.gross_cents)}</td>
                        <td className="py-2.5 px-2 text-right font-bold text-[#252E5B]">
                          {formatUSD(b.fee_cents)}
                        </td>
                        <td className="py-2.5 pl-2 text-right font-bold text-emerald-800">
                          {formatUSD(b.net_cents)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          {/* Dual Ledger: Our Platform Settlements + Automated Writer Payouts */}
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
            <div className="lg:col-span-5 tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-3">
                Our Platform Payouts Received ({revenue.settlements.length})
              </h2>
              <div className="divide-y divide-[#1E1914]/12">
                {revenue.settlements.map((s) => (
                  <div key={s.id} className="py-3 flex items-center justify-between gap-2 text-sm">
                    <div className="min-w-0">
                      <p className="font-semibold truncate">{s.period_label || s.settlement_type}</p>
                      <p className="text-[11px] text-[#5C5349] truncate">
                        {s.destination_label} · <span className="font-mono">{s.provider_transfer_id}</span>
                      </p>
                    </div>
                    <div className="text-right shrink-0">
                      <p className="font-bold text-[#252E5B]">{formatUSD(s.amount_cents)}</p>
                      <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800">
                        {s.settlement_type}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <div className="lg:col-span-7 tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-3">
                Automated Writer Payouts ({revenue.writer_payouts.length})
              </h2>
              <div className="divide-y divide-[#1E1914]/12">
                {revenue.writer_payouts.map((p) => (
                  <div key={p.id} className="py-3 flex flex-wrap items-center justify-between gap-2 text-sm">
                    <div className="min-w-0">
                      <p className="font-semibold">
                        {p.writer.display_name}{" "}
                        <span className="text-xs font-normal text-[#5C5349]">
                          @{p.writer.username}
                        </span>
                      </p>
                      <p className="text-[11px] text-[#5C5349]">
                        {p.destination_summary || p.gateway_code} ·{" "}
                        <span className="font-mono">{p.provider_transfer_id || p.period_label}</span>
                      </p>
                      {p.failure_reason && (
                        <p className="text-xs text-red-700 mt-0.5">{p.failure_reason}</p>
                      )}
                    </div>
                    <div className="flex items-center gap-2 shrink-0">
                      <div className="text-right">
                        <p className="font-bold text-emerald-800">{formatUSD(p.amount_cents)}</p>
                        <span
                          className={`text-[10px] font-bold uppercase px-2 py-0.5 rounded-full ${
                            p.status === "paid"
                              ? "bg-emerald-100 text-emerald-800"
                              : p.status === "failed"
                              ? "bg-red-100 text-red-800"
                              : "bg-amber-100 text-amber-900"
                          }`}
                        >
                          {p.mode} · {p.status}
                        </span>
                      </div>
                      {p.status === "failed" && (
                        <button
                          type="button"
                          onClick={() => handleRetryPayout(p.id)}
                          className="px-2.5 py-1 rounded-lg bg-[#B55029] text-white text-xs font-bold cursor-pointer"
                        >
                          Retry
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      )}

      {/* SUBTAB 3: GLOBAL FEE %, FX RATES, AUTO-PAYOUT SCHEDULE & PLATFORM TREASURY */}
      {subTab === "settings" && settings && (
        <form onSubmit={handleSaveSettings} className="space-y-6">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <div className="tibeb-card p-6 space-y-4">
              <h2 className="font-display text-xl font-bold">Platform Cut &amp; Auto-Payout Rules</h2>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                    Our Platform Fee (%)
                  </label>
                  <input
                    type="number"
                    step="0.5"
                    min={0}
                    max={50}
                    value={feePct}
                    onChange={(e) => setFeePct(e.target.value)}
                    className="tibeb-input"
                  />
                  <p className="text-[11px] text-[#7A7065] mt-1">
                    Writers automatically keep {Math.max(0, 100 - (Number(feePct) || 0))}%
                  </p>
                </div>
                <div>
                  <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                    Optional Flat Fee ($)
                  </label>
                  <input
                    type="number"
                    step="0.05"
                    min={0}
                    value={flatFeeDollars}
                    onChange={(e) => setFlatFeeDollars(e.target.value)}
                    className="tibeb-input"
                  />
                </div>
              </div>

              <label className="flex items-center gap-2.5 text-sm font-semibold cursor-pointer pt-1">
                <input
                  type="checkbox"
                  checked={autoPayoutOn}
                  onChange={(e) => setAutoPayoutOn(e.target.checked)}
                  className="w-4 h-4 accent-[#B55029]"
                />
                Enable automatic writer payouts
              </label>

              <div className="grid grid-cols-3 gap-3">
                <div>
                  <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                    Cadence
                  </label>
                  <select
                    value={payoutCadence}
                    onChange={(e) =>
                      setPayoutCadence(e.target.value as "instant" | "daily" | "weekly" | "monthly")
                    }
                    className="tibeb-input !min-h-[42px] !text-sm"
                  >
                    <option value="instant">Instant</option>
                    <option value="daily">Daily</option>
                    <option value="weekly">Weekly</option>
                    <option value="monthly">Monthly</option>
                  </select>
                </div>
                <div>
                  <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                    Hold Days
                  </label>
                  <input
                    type="number"
                    min={0}
                    max={30}
                    value={holdDays}
                    onChange={(e) => setHoldDays(e.target.value)}
                    className="tibeb-input !min-h-[42px]"
                  />
                </div>
                <div>
                  <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                    Min Payout ($)
                  </label>
                  <input
                    type="number"
                    min={0}
                    value={minPayoutDollars}
                    onChange={(e) => setMinPayoutDollars(e.target.value)}
                    className="tibeb-input !min-h-[42px]"
                  />
                </div>
              </div>
            </div>

            <div className="tibeb-card p-6 space-y-4">
              <h2 className="font-display text-xl font-bold">Our Platform Treasury Account</h2>
              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Treasury Label
                </label>
                <input
                  value={treasuryName}
                  onChange={(e) => setTreasuryName(e.target.value)}
                  className="tibeb-input"
                />
              </div>
              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Settlement Account Reference
                </label>
                <input
                  value={treasuryAcct}
                  onChange={(e) => setTreasuryAcct(e.target.value)}
                  placeholder="CBE 1000... / Stripe Platform Balance"
                  className="tibeb-input"
                />
              </div>
              <label className="flex items-center gap-2.5 text-sm font-semibold cursor-pointer">
                <input
                  type="checkbox"
                  checked={autoSweepPlatform}
                  onChange={(e) => setAutoSweepPlatform(e.target.checked)}
                  className="w-4 h-4 accent-[#B55029]"
                />
                Automatically settle our platform fee share into Treasury
              </label>

              <div className="pt-2 border-t border-[#1E1914]/12">
                <p className="text-xs font-bold uppercase text-[#5C5349] mb-2">
                  Currency Exchange Rates (per 1 USD)
                </p>
                <div className="grid grid-cols-3 gap-2.5">
                  {["ETB", "EUR", "GBP", "KES", "NGN"].map((cur) => (
                    <div key={cur}>
                      <label className="block text-[11px] font-mono font-bold text-[#5C5349] mb-0.5">
                        1 USD → {cur}
                      </label>
                      <input
                        type="number"
                        step="0.01"
                        value={fxRates[cur] ?? ""}
                        onChange={(e) =>
                          setFxRates((prev) => ({ ...prev, [cur]: Number(e.target.value) || 1 }))
                        }
                        className="tibeb-input !min-h-[38px] !text-xs font-mono"
                      />
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>

          <div className="tibeb-card p-6 space-y-4">
            <h2 className="font-display text-xl font-bold">Paywall Copy &amp; Tier Controls</h2>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Custom Paywall Headline (optional)
                </label>
                <input
                  value={paywallHeadline}
                  onChange={(e) => setPaywallHeadline(e.target.value)}
                  placeholder="Leave blank for default writer-personalized headline"
                  className="tibeb-input"
                />
              </div>
              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Custom Footer Note (optional)
                </label>
                <input
                  value={paywallFooter}
                  onChange={(e) => setPaywallFooter(e.target.value)}
                  placeholder="Leave blank to show automatic revenue split note"
                  className="tibeb-input"
                />
              </div>
            </div>
            <div className="flex flex-wrap gap-6 text-sm font-semibold">
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={allowFree}
                  onChange={(e) => setAllowFree(e.target.checked)}
                  className="accent-[#B55029]"
                />
                Allow Free tier on writer profiles
              </label>
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={allowFounding}
                  onChange={(e) => setAllowFounding(e.target.checked)}
                  className="accent-[#B55029]"
                />
                Enable Founding Member patron tier
              </label>
            </div>
            <button type="submit" disabled={savingSettings} className="btn-clay">
              {savingSettings ? "Saving…" : "Save Payment Gate Settings"}
            </button>
          </div>
        </form>
      )}

      {/* SUBTAB 4: MANUAL BANK / TELEBIRR TRANSFER APPROVALS */}
      {subTab === "approvals" && (
        <div className="tibeb-card p-6">
          <h2 className="font-display text-xl font-bold mb-4">
            Pending Manual Bank / Mobile Transfers ({pending.length})
          </h2>
          {pending.length === 0 ? (
            <p className="text-sm text-[#5C5349] py-6">
              No manual bank or Telebirr transfers awaiting approval.
            </p>
          ) : (
            <div className="divide-y divide-[#1E1914]/12">
              {pending.map((p) => (
                <div
                  key={p.id}
                  className="py-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
                >
                  <div>
                    <p className="font-semibold text-sm">
                      {p.subscriber.display_name} (@{p.subscriber.username}) →{" "}
                      <strong>{p.writer.display_name}</strong> ({p.tier})
                    </p>
                    <p className="text-xs text-[#5C5349] mt-0.5">
                      {p.gateway_name} ·{" "}
                      <strong>
                        {p.currency} {(p.amount_minor / 100).toLocaleString()}
                      </strong>{" "}
                      (≈ {formatUSD(p.amount_usd_cents)}) · Ref:{" "}
                      <span className="font-mono font-bold text-[#1E1914]">
                        {p.manual_reference}
                      </span>
                    </p>
                    {p.manual_receipt_url && (
                      <a
                        href={p.manual_receipt_url}
                        target="_blank"
                        rel="noreferrer"
                        className="text-xs font-semibold text-[#B55029] underline mt-1 inline-block"
                      >
                        View uploaded receipt image →
                      </a>
                    )}
                  </div>
                  <div className="flex items-center gap-2 shrink-0">
                    <button
                      type="button"
                      onClick={() => handleApprovePending(p.id)}
                      className="min-h-[38px] px-3.5 rounded-xl bg-emerald-800 text-white text-xs font-bold inline-flex items-center gap-1 cursor-pointer"
                    >
                      <CheckCircle2 className="w-3.5 h-3.5" />
                      Approve &amp; Unlock
                    </button>
                    <button
                      type="button"
                      onClick={() => handleRejectPending(p.id)}
                      className="min-h-[38px] px-3 rounded-xl border border-red-200 text-red-700 text-xs font-bold inline-flex items-center gap-1 cursor-pointer"
                    >
                      <XCircle className="w-3.5 h-3.5" />
                      Reject
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {/* SUBTAB 5: WEBHOOK DIAGNOSTICS LOG */}
      {subTab === "webhooks" && (
        <div className="tibeb-card p-6">
          <h2 className="font-display text-xl font-bold mb-4">
            Incoming Provider Webhooks ({webhooks.length})
          </h2>
          {webhooks.length === 0 ? (
            <p className="text-sm text-[#5C5349] py-6">No provider webhook events received yet.</p>
          ) : (
            <div className="divide-y divide-[#1E1914]/12 text-sm">
              {webhooks.map((w) => (
                <div key={w.id} className="py-3 flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <span className="font-mono text-xs font-bold px-2 py-0.5 rounded bg-[#EFE7D6] mr-2">
                      {w.gateway_code}
                    </span>
                    <span className="font-semibold">{w.event_type || "event"}</span>
                    {w.provider_ref && (
                      <span className="text-xs font-mono text-[#5C5349] ml-2">{w.provider_ref}</span>
                    )}
                    {w.error_message && (
                      <p className="text-xs text-red-700 mt-0.5">{w.error_message}</p>
                    )}
                  </div>
                  <div className="flex items-center gap-2 text-xs">
                    <span
                      className={`px-2 py-0.5 rounded-full font-bold ${
                        w.signature_valid
                          ? "bg-emerald-100 text-emerald-800"
                          : "bg-red-100 text-red-800"
                      }`}
                    >
                      {w.signature_valid ? "Sig Valid ✓" : "Invalid Sig"}
                    </span>
                    <span className="uppercase font-bold text-[#5C5349]">{w.status}</span>
                    <span className="text-[#7A7065]">
                      {new Date(w.received_at).toLocaleString()}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {/* ADD / EDIT PAYMENT METHOD & ENCRYPTED KEYS MODAL */}
      {modalOpen && (
        <div
          className="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
          onClick={() => !savingGW && setModalOpen(false)}
        >
          <form
            onSubmit={handleSaveGateway}
            onClick={(e) => e.stopPropagation()}
            className="bg-[#F6F0E4] rounded-2xl border border-[#1E1914]/25 max-w-2xl w-full max-h-[90vh] overflow-y-auto p-6 space-y-5"
          >
            <div className="flex items-center justify-between border-b border-[#1E1914]/15 pb-3">
              <div>
                <h2 className="font-display text-2xl font-bold">
                  {editingGW ? `Edit ${editingGW.display_name}` : "Add Payment Method"}
                </h2>
                <p className="text-xs text-[#5C5349]">
                  All API secret keys are encrypted at rest with AES-256-GCM.
                </p>
              </div>
              <button
                type="button"
                onClick={() => setModalOpen(false)}
                className="p-2 rounded-xl hover:bg-[#EFE7D6] cursor-pointer"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Provider Type
                </label>
                <select
                  disabled={!!editingGW}
                  value={fType}
                  onChange={(e) => {
                    const pt = e.target.value as PaymentProviderType;
                    setFType(pt);
                    if (!editingGW) {
                      setFName(PROVIDER_META[pt].label);
                      setFDesc(PROVIDER_META[pt].hint);
                      setFCurrencies(PROVIDER_META[pt].defaultCurrencies.join(", "));
                      setFAccent(PROVIDER_META[pt].accent);
                    }
                  }}
                  className="tibeb-input !min-h-[42px] !text-sm"
                >
                  {(Object.keys(PROVIDER_META) as PaymentProviderType[]).map((pt) => (
                    <option key={pt} value={pt}>
                      {PROVIDER_META[pt].label}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Display Name (shown to readers)
                </label>
                <input
                  required
                  value={fName}
                  onChange={(e) => setFName(e.target.value)}
                  className="tibeb-input !min-h-[42px] !text-sm"
                />
              </div>

              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Mode
                </label>
                <select
                  value={fMode}
                  onChange={(e) => setFMode(e.target.value as "test" | "live")}
                  className="tibeb-input !min-h-[42px] !text-sm"
                >
                  <option value="test">Test / Sandbox Mode</option>
                  <option value="live">Live Production Mode</option>
                </select>
              </div>

              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Supported Currencies (comma-separated)
                </label>
                <input
                  value={fCurrencies}
                  onChange={(e) => setFCurrencies(e.target.value)}
                  placeholder="USD, ETB, EUR"
                  className="tibeb-input !min-h-[42px] !text-sm font-mono"
                />
              </div>

              <div>
                <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                  Badge Label
                </label>
                <input
                  value={fBadge}
                  onChange={(e) => setFBadge(e.target.value)}
                  placeholder="e.g. ETB Local, Global Cards"
                  className="tibeb-input !min-h-[42px] !text-sm"
                />
              </div>

              <div className="grid grid-cols-2 gap-2">
                <div>
                  <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                    Sort Order
                  </label>
                  <input
                    type="number"
                    value={fSort}
                    onChange={(e) => setFSort(e.target.value)}
                    className="tibeb-input !min-h-[42px] !text-sm"
                  />
                </div>
                <div>
                  <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                    Accent Color
                  </label>
                  <input
                    type="color"
                    value={fAccent}
                    onChange={(e) => setFAccent(e.target.value)}
                    className="w-full h-[42px] rounded-xl border border-[#1E1914]/25 bg-white p-1 cursor-pointer"
                  />
                </div>
              </div>
            </div>

            <div>
              <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                Reader Description
              </label>
              <input
                value={fDesc}
                onChange={(e) => setFDesc(e.target.value)}
                className="tibeb-input !min-h-[42px] !text-sm"
              />
            </div>

            <div className="flex flex-wrap gap-4 text-xs font-semibold">
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={fEnabled}
                  onChange={(e) => setFEnabled(e.target.checked)}
                  className="accent-[#B55029]"
                />
                Enabled
              </label>
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={fCheckout}
                  onChange={(e) => setFCheckout(e.target.checked)}
                  className="accent-[#B55029]"
                />
                Reader Checkout
              </label>
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={fPayouts}
                  onChange={(e) => setFPayouts(e.target.checked)}
                  className="accent-[#B55029]"
                />
                Automated Writer Payouts
              </label>
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={fSplit}
                  onChange={(e) => setFSplit(e.target.checked)}
                  className="accent-[#B55029]"
                />
                Native Split at Checkout
              </label>
            </div>

            {/* Provider-Specific Keys & Settings */}
            {fType === "manual_bank" ? (
              <div className="p-4 rounded-xl bg-[#FFFDF9] border border-[#1E1914]/15 space-y-3">
                <p className="text-xs font-bold uppercase text-[#6D3354]">
                  Bank / Mobile Money Instructions
                </p>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  <input
                    value={fBankName}
                    onChange={(e) => setFBankName(e.target.value)}
                    placeholder="Bank Name (e.g. Commercial Bank of Ethiopia)"
                    className="tibeb-input !min-h-[40px] !text-xs"
                  />
                  <input
                    value={fAccountName}
                    onChange={(e) => setFAccountName(e.target.value)}
                    placeholder="Account Holder Name"
                    className="tibeb-input !min-h-[40px] !text-xs"
                  />
                  <input
                    value={fAccountNumber}
                    onChange={(e) => setFAccountNumber(e.target.value)}
                    placeholder="Bank Account Number"
                    className="tibeb-input !min-h-[40px] !text-xs font-mono"
                  />
                  <input
                    value={fMobileNumber}
                    onChange={(e) => setFMobileNumber(e.target.value)}
                    placeholder="Telebirr / Mobile Wallet Number"
                    className="tibeb-input !min-h-[40px] !text-xs font-mono"
                  />
                </div>
                <textarea
                  rows={2}
                  value={fInstructions}
                  onChange={(e) => setFInstructions(e.target.value)}
                  placeholder="Step-by-step instructions shown to readers…"
                  className="tibeb-input !min-h-[68px] !text-xs"
                />
              </div>
            ) : fType !== "sandbox" ? (
              <div className="p-4 rounded-xl bg-[#FFFDF9] border border-[#1E1914]/15 space-y-3">
                <div className="flex items-center justify-between">
                  <p className="text-xs font-bold uppercase text-[#252E5B] flex items-center gap-1.5">
                    <KeyRound className="w-3.5 h-3.5" />
                    API Credentials (Encrypted with AES-256-GCM)
                  </p>
                  {editingGW && (
                    <span className="text-[11px] text-[#7A7065]">
                      Leave blank to keep existing saved keys
                    </span>
                  )}
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  {fType === "paypal" ? (
                    <>
                      <input
                        value={fClientID}
                        onChange={(e) => setFClientID(e.target.value)}
                        placeholder="PayPal Client ID"
                        className="tibeb-input !min-h-[40px] !text-xs font-mono"
                      />
                      <input
                        type="password"
                        value={fClientSecret}
                        onChange={(e) => setFClientSecret(e.target.value)}
                        placeholder={
                          editingGW?.secrets_status.has_client_secret
                            ? `Saved: ${editingGW.secrets_status.client_secret_masked}`
                            : "PayPal Client Secret"
                        }
                        className="tibeb-input !min-h-[40px] !text-xs font-mono"
                      />
                    </>
                  ) : (
                    <>
                      <input
                        value={fPublicKey}
                        onChange={(e) => setFPublicKey(e.target.value)}
                        placeholder="Public / Publishable Key (optional)"
                        className="tibeb-input !min-h-[40px] !text-xs font-mono"
                      />
                      <input
                        type="password"
                        value={fSecretKey}
                        onChange={(e) => setFSecretKey(e.target.value)}
                        placeholder={
                          editingGW?.secrets_status.has_secret_key
                            ? `Saved: ${editingGW.secrets_status.secret_key_masked}`
                            : "Secret API Key (e.g. sk_test_... / CHASECK_...)"
                        }
                        className="tibeb-input !min-h-[40px] !text-xs font-mono"
                      />
                    </>
                  )}

                  <input
                    type="password"
                    value={fWebhookSecret}
                    onChange={(e) => setFWebhookSecret(e.target.value)}
                    placeholder={
                      editingGW?.secrets_status.has_webhook_secret
                        ? `Saved: ${editingGW.secrets_status.webhook_masked}`
                        : "Webhook Signing Secret"
                    }
                    className="tibeb-input !min-h-[40px] !text-xs font-mono"
                  />
                  <input
                    type="password"
                    value={fPayoutKey}
                    onChange={(e) => setFPayoutKey(e.target.value)}
                    placeholder={
                      editingGW?.secrets_status.has_payout_api_key
                        ? `Saved: ${editingGW.secrets_status.payout_key_masked}`
                        : "Separate Payout/Transfer Key (optional)"
                    }
                    className="tibeb-input !min-h-[40px] !text-xs font-mono"
                  />
                </div>

                {fType === "custom_http" && (
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-2 border-t border-[#1E1914]/10">
                    <input
                      value={fCustomInit}
                      onChange={(e) => setFCustomInit(e.target.value)}
                      placeholder="Checkout Init URL (POST)"
                      className="tibeb-input !min-h-[38px] !text-xs font-mono"
                    />
                    <input
                      value={fCustomVerify}
                      onChange={(e) => setFCustomVerify(e.target.value)}
                      placeholder="Verify URL (use {{reference}})"
                      className="tibeb-input !min-h-[38px] !text-xs font-mono"
                    />
                    <input
                      value={fCustomPayout}
                      onChange={(e) => setFCustomPayout(e.target.value)}
                      placeholder="Auto-Payout URL (POST, optional)"
                      className="tibeb-input !min-h-[38px] !text-xs font-mono"
                    />
                    <input
                      value={fCustomAuth}
                      onChange={(e) => setFCustomAuth(e.target.value)}
                      placeholder="Auth Header (Authorization: Bearer {{secret_key}})"
                      className="tibeb-input !min-h-[38px] !text-xs font-mono"
                    />
                    <input
                      value={fCustomPath}
                      onChange={(e) => setFCustomPath(e.target.value)}
                      placeholder="Checkout URL JSON path (e.g. data.checkout_url)"
                      className="tibeb-input !min-h-[38px] !text-xs font-mono"
                    />
                    <input
                      value={fWebhookHeader}
                      onChange={(e) => setFWebhookHeader(e.target.value)}
                      placeholder="Webhook HMAC Header (e.g. X-Signature)"
                      className="tibeb-input !min-h-[38px] !text-xs font-mono"
                    />
                  </div>
                )}

                {editingGW && (
                  <label className="flex items-center gap-2 text-xs text-red-700 font-semibold cursor-pointer">
                    <input
                      type="checkbox"
                      checked={fClearSecrets}
                      onChange={(e) => setFClearSecrets(e.target.checked)}
                      className="accent-red-700"
                    />
                    Clear all stored encrypted keys for this gateway
                  </label>
                )}
              </div>
            ) : null}

            <div className="flex items-center justify-end gap-2.5 pt-2">
              <button
                type="button"
                onClick={() => setModalOpen(false)}
                className="btn-outline !min-h-[42px] text-sm"
              >
                Cancel
              </button>
              <button type="submit" disabled={savingGW} className="btn-clay !min-h-[42px] text-sm">
                {savingGW ? "Encrypting & Saving…" : editingGW ? "Save Changes" : "Add Payment Method"}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
