"use client";

import React, { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  Building2,
  Check,
  CreditCard,
  Crown,
  ImagePlus,
  Loader2,
  Lock,
  Sparkles,
} from "lucide-react";
import { apiFetch, uploadImageFile } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  PublicPaymentMethodDTO,
  PublicPaymentSettingsDTO,
  SubscriptionTier,
  UserDTO,
  WriterSubscriptionDTO,
  WriterSubscriptionPlanDTO,
} from "@/lib/types";
import { formatUSD } from "./AnalyticsChart";

function formatMinor(amountMinor: number, currency: string): string {
  const major = amountMinor / 100;
  const cur = (currency || "USD").toUpperCase();
  if (cur === "USD" || cur === "EUR" || cur === "GBP") {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: cur,
      minimumFractionDigits: 0,
      maximumFractionDigits: 2,
    }).format(major);
  }
  return `${cur} ${major.toLocaleString("en-US", {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  })}`;
}

export function SubscribePaywallCard({
  writer,
  plan,
  subscription,
  sourceArticleId,
  variant = "paywall",
  onSubscribed,
}: {
  writer: UserDTO;
  plan: WriterSubscriptionPlanDTO;
  subscription: WriterSubscriptionDTO | null;
  sourceArticleId?: string;
  variant?: "paywall" | "profile";
  onSubscribed: () => void;
}) {
  const router = useRouter();
  const pathname = usePathname();
  const { user } = useAuth();

  const [selectedTier, setSelectedTier] = useState<SubscriptionTier>("monthly");
  const [methods, setMethods] = useState<PublicPaymentMethodDTO[]>([]);
  const [paySettings, setPaySettings] = useState<PublicPaymentSettingsDTO | null>(null);
  const [selectedMethodId, setSelectedMethodId] = useState("");
  const [selectedCurrency, setSelectedCurrency] = useState("USD");

  // Manual bank/mobile transfer inputs
  const [manualRef, setManualRef] = useState("");
  const [manualReceiptUrl, setManualReceiptUrl] = useState("");
  const [uploadingReceipt, setUploadingReceipt] = useState(false);
  const receiptInputRef = useRef<HTMLInputElement>(null);

  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const [successMsg, setSuccessMsg] = useState("");

  useEffect(() => {
    apiFetch<{
      methods: PublicPaymentMethodDTO[];
      settings: PublicPaymentSettingsDTO;
    }>("/payments/methods")
      .then((res) => {
        const list = res.methods || [];
        setMethods(list);
        setPaySettings(res.settings || null);
        if (list.length > 0) {
          setSelectedMethodId(list[0].id);
          setSelectedCurrency(list[0].supported_currencies?.[0] || "USD");
        }
      })
      .catch(() => {});
  }, []);

  const selectedMethod = methods.find((m) => m.id === selectedMethodId) || methods[0] || null;

  const isPaidMember =
    subscription && subscription.status === "active" && subscription.tier !== "free";

  const tierUSD = (tier: SubscriptionTier) => {
    if (tier === "monthly") return plan.monthly_price_cents || 500;
    if (tier === "annual") return plan.annual_price_cents || 5000;
    if (tier === "founding") return plan.founding_price_cents || 15000;
    return 0;
  };

  const convertedMinor = (usdCents: number, currency: string) => {
    const cur = (currency || "USD").toUpperCase();
    if (cur === "USD") return usdCents;
    const rate = paySettings?.exchange_rates?.[cur] || 1;
    return Math.round(usdCents * rate);
  };

  const handleSelectMethod = (m: PublicPaymentMethodDTO) => {
    setSelectedMethodId(m.id);
    setSelectedCurrency(m.supported_currencies?.[0] || "USD");
    setError("");
  };

  const handleReceiptUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setUploadingReceipt(true);
    try {
      const url = await uploadImageFile(file);
      setManualReceiptUrl(url);
    } catch {
      setError("Could not upload receipt image");
    } finally {
      setUploadingReceipt(false);
    }
  };

  const handleCheckout = async (tier: SubscriptionTier) => {
    if (!user) {
      router.push("/login");
      return;
    }
    if (tier !== "free" && selectedMethod?.provider_type === "manual_bank" && !manualRef.trim()) {
      setError("Please enter your bank or mobile transfer reference number.");
      return;
    }

    setSubmitting(true);
    setError("");
    setSuccessMsg("");
    try {
      const res = await apiFetch<{
        status: string;
        checkout_url?: string;
        reference?: string;
        message?: string;
      }>("/payments/checkout", {
        method: "POST",
        body: JSON.stringify({
          writer_username: writer.username,
          tier,
          gateway_id: selectedMethod?.id || "",
          gateway_code: selectedMethod?.code || "",
          currency: selectedCurrency,
          source_article_id: sourceArticleId || null,
          return_path: pathname || `/u/${writer.username}`,
          manual_reference: manualRef.trim(),
          manual_receipt_url: manualReceiptUrl,
        }),
      });

      if (res.checkout_url) {
        // On local HTTP dev, Chapa v2 cannot redirect back to http://localhost, so open
        // checkout in a new tab and keep this tab on /payments/callback to verify live!
        if (window.location.protocol === "http:" && res.reference) {
          window.open(res.checkout_url, "_blank", "noopener");
          const next = encodeURIComponent(pathname || `/u/${writer.username}`);
          const co = encodeURIComponent(res.checkout_url);
          router.push(`/payments/callback?ref=${encodeURIComponent(res.reference)}&next=${next}&checkout=${co}`);
          return;
        }
        window.location.href = res.checkout_url;
        return;
      }
      if (res.status === "pending_review") {
        setSuccessMsg(
          res.message ||
            "Transfer reference submitted! Your subscription unlocks once verified by admin."
        );
        setManualRef("");
        setManualReceiptUrl("");
        return;
      }
      setSuccessMsg(
        res.message ||
          (tier === "free"
            ? `Subscribed to ${writer.display_name}'s free essays.`
            : `Welcome! You're now a ${tier} subscriber to ${writer.display_name}.`)
      );
      onSubscribed();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Could not complete checkout");
    } finally {
      setSubmitting(false);
    }
  };

  const handleCancel = async () => {
    if (!confirm(`Cancel your ${subscription?.tier} subscription to ${writer.display_name}?`)) return;
    setSubmitting(true);
    try {
      await apiFetch(`/writers/${writer.username}/unsubscribe`, { method: "POST" });
      onSubscribed();
    } finally {
      setSubmitting(false);
    }
  };

  const monthlySavings =
    plan.monthly_price_cents > 0 && plan.annual_price_cents > 0
      ? Math.max(
          0,
          Math.round((1 - plan.annual_price_cents / (plan.monthly_price_cents * 12)) * 100)
        )
      : 17;

  if (variant === "profile" && isPaidMember) {
    return (
      <div className="tibeb-card p-5 bg-[#FFFDF9] flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <span className="w-10 h-10 rounded-xl bg-[#252E5B] text-[#FAF6EE] flex items-center justify-center">
            <Crown className="w-5 h-5" />
          </span>
          <div>
            <p className="text-sm font-bold text-[#1E1914] capitalize">
              Active {subscription.tier} subscriber
            </p>
            <p className="text-xs text-[#5C5349]">
              Full access to {writer.display_name}&apos;s paid essays &amp; PDF editions.
            </p>
          </div>
        </div>
        <button
          type="button"
          disabled={submitting}
          onClick={handleCancel}
          className="btn-outline !min-h-[38px] !px-3.5 text-xs text-red-700"
        >
          Cancel subscription
        </button>
      </div>
    );
  }

  const activeAmountMinor = convertedMinor(tierUSD(selectedTier), selectedCurrency);
  const writerSharePct = paySettings?.writer_share_percent ?? 90;
  const platformFeePct = paySettings?.platform_fee_percent ?? 10;

  const tiers = [
    {
      id: "monthly" as SubscriptionTier,
      name: "Monthly",
      price: formatMinor(convertedMinor(plan.monthly_price_cents || 500, selectedCurrency), selectedCurrency),
      usdHint: selectedCurrency !== "USD" ? formatUSD(plan.monthly_price_cents || 500, false) : "",
      cadence: "/ month",
      badge: "",
      desc: "Billed monthly · Cancel anytime",
    },
    {
      id: "annual" as SubscriptionTier,
      name: "Annual",
      price: formatMinor(convertedMinor(plan.annual_price_cents || 5000, selectedCurrency), selectedCurrency),
      usdHint: selectedCurrency !== "USD" ? formatUSD(plan.annual_price_cents || 5000, false) : "",
      cadence: "/ year",
      badge: monthlySavings > 0 ? `Save ${monthlySavings}%` : "Popular",
      desc: "Best value for regular readers",
    },
    ...(paySettings?.allow_founding_tier !== false
      ? [
          {
            id: "founding" as SubscriptionTier,
            name: "Founding Member",
            price: formatMinor(
              convertedMinor(plan.founding_price_cents || 15000, selectedCurrency),
              selectedCurrency
            ),
            usdHint:
              selectedCurrency !== "USD" ? formatUSD(plan.founding_price_cents || 15000, false) : "",
            cadence: "/ year",
            badge: "Patron",
            desc: "Extra support for independent craft",
          },
        ]
      : []),
  ];

  return (
    <div
      className={`rounded-2xl border-2 border-[#1E1914]/25 bg-[#FFFDF9] p-6 sm:p-8 shadow-sm ${
        variant === "paywall" ? "relative -mt-8 z-10" : ""
      }`}
    >
      <div className="flex flex-wrap items-center gap-2 mb-3">
        <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#252E5B] text-[#FAF6EE] text-[11px] font-bold uppercase tracking-wider">
          {variant === "paywall" ? (
            <Lock className="w-3.5 h-3.5" />
          ) : (
            <Sparkles className="w-3.5 h-3.5" />
          )}
          {variant === "paywall" ? "Paid Subscriber Essay" : "Support Independent Writing"}
        </span>
        {subscription?.tier === "free" && subscription.status === "active" && (
          <span className="text-xs font-semibold text-[#5C5349]">
            Currently on Free tier · Upgrade to unlock
          </span>
        )}
      </div>

      <h3 className="font-display text-2xl sm:text-3xl font-bold text-[#1E1914] leading-tight">
        {paySettings?.paywall_headline ||
          (variant === "paywall"
            ? `Continue reading with a paid subscription to ${writer.display_name}`
            : `Subscribe to ${writer.display_name}`)}
      </h3>
      <p className="text-sm text-[#5C5349] mt-2 leading-relaxed max-w-2xl">
        {plan.tagline ||
          `Support ${writer.display_name}'s essays, archives, and custom print-ready PDF editions.`}
      </p>
      {plan.benefits_text && (
        <p className="text-xs text-[#5C5349] mt-2 flex items-start gap-1.5">
          <Check className="w-4 h-4 text-[#B55029] shrink-0 mt-0.5" />
          <span>{plan.benefits_text}</span>
        </p>
      )}

      {/* Step 1: Choose Tier */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 mt-6">
        {tiers.map((t) => {
          const active = selectedTier === t.id;
          return (
            <button
              key={t.id}
              type="button"
              onClick={() => setSelectedTier(t.id)}
              className={`text-left p-4 rounded-xl border-2 transition cursor-pointer ${
                active
                  ? "border-[#B55029] bg-[#FBF6EE]"
                  : "border-[#1E1914]/18 bg-white hover:border-[#1E1914]/45"
              }`}
            >
              <div className="flex items-center justify-between gap-2 mb-1">
                <span className="text-xs font-bold uppercase tracking-wider text-[#1E1914]">
                  {t.name}
                </span>
                {t.badge && (
                  <span className="text-[10px] font-bold px-2 py-0.5 rounded-full bg-[#B55029]/15 text-[#B55029]">
                    {t.badge}
                  </span>
                )}
              </div>
              <p className="font-display text-2xl font-bold text-[#1E1914]">
                {t.price}
                <span className="text-xs font-sans font-normal text-[#5C5349] ml-1">
                  {t.cadence}
                </span>
              </p>
              {t.usdHint && (
                <p className="text-[10px] text-[#7A7065]">≈ {t.usdHint} USD</p>
              )}
              <p className="text-[11px] text-[#5C5349] mt-1">{t.desc}</p>
            </button>
          );
        })}
      </div>

      {/* Step 2: Choose Admin-Configured Payment Method */}
      {methods.length > 0 ? (
        <div className="mt-5">
          <p className="text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-2">
            Payment method
          </p>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            {methods.map((m) => {
              const active = selectedMethod?.id === m.id;
              return (
                <button
                  key={m.id}
                  type="button"
                  onClick={() => handleSelectMethod(m)}
                  className={`flex items-start gap-3 p-3.5 rounded-xl border text-left transition cursor-pointer ${
                    active
                      ? "border-[#252E5B] bg-[#252E5B]/6 ring-1 ring-[#252E5B]"
                      : "border-[#1E1914]/20 bg-white hover:border-[#1E1914]/45"
                  }`}
                >
                  <span
                    className="w-8 h-8 rounded-lg text-white flex items-center justify-center shrink-0 mt-0.5"
                    style={{ backgroundColor: m.accent_color || "#252E5B" }}
                  >
                    {m.provider_type === "manual_bank" ? (
                      <Building2 className="w-4 h-4" />
                    ) : (
                      <CreditCard className="w-4 h-4" />
                    )}
                  </span>
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <span className="text-sm font-bold text-[#1E1914]">{m.display_name}</span>
                      {m.badge_text && (
                        <span className="text-[10px] font-bold uppercase px-1.5 py-0.5 rounded bg-[#EFE7D6] text-[#1E1914]">
                          {m.badge_text}
                        </span>
                      )}
                    </div>
                    <p className="text-[11px] text-[#5C5349] mt-0.5 line-clamp-2">
                      {m.description || `Pay with ${m.supported_currencies?.join(", ")}`}
                    </p>
                  </div>
                </button>
              );
            })}
          </div>

          {/* Currency selector if provider supports multiple currencies */}
          {selectedMethod && selectedMethod.supported_currencies?.length > 1 && (
            <div className="mt-3 flex items-center gap-2 text-xs">
              <span className="font-semibold text-[#5C5349]">Pay in:</span>
              {selectedMethod.supported_currencies.map((cur) => (
                <button
                  key={cur}
                  type="button"
                  onClick={() => setSelectedCurrency(cur)}
                  className={`px-2.5 py-1 rounded-lg border font-bold cursor-pointer ${
                    selectedCurrency === cur
                      ? "bg-[#1E1914] text-white border-[#1E1914]"
                      : "bg-white text-[#5C5349] border-[#1E1914]/25"
                  }`}
                >
                  {cur}
                </button>
              ))}
            </div>
          )}

          {/* Inline Manual Bank / Telebirr Instructions & Receipt Submission */}
          {selectedMethod?.provider_type === "manual_bank" && (
            <div className="mt-4 p-4 rounded-xl bg-[#F6F0E4] border border-[#1E1914]/20 space-y-3">
              <p className="text-xs font-bold uppercase tracking-wider text-[#6D3354]">
                Bank / Mobile Transfer Details
              </p>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs">
                {selectedMethod.public_config.bank_name && (
                  <p>
                    <span className="text-[#5C5349]">Bank:</span>{" "}
                    <strong>{selectedMethod.public_config.bank_name}</strong>
                  </p>
                )}
                {selectedMethod.public_config.account_name && (
                  <p>
                    <span className="text-[#5C5349]">Account Name:</span>{" "}
                    <strong>{selectedMethod.public_config.account_name}</strong>
                  </p>
                )}
                {selectedMethod.public_config.account_number && (
                  <p>
                    <span className="text-[#5C5349]">Account #:</span>{" "}
                    <strong className="font-mono">{selectedMethod.public_config.account_number}</strong>
                  </p>
                )}
                {selectedMethod.public_config.mobile_money_number && (
                  <p>
                    <span className="text-[#5C5349]">Mobile Wallet:</span>{" "}
                    <strong className="font-mono">
                      {selectedMethod.public_config.mobile_money_number}
                    </strong>
                  </p>
                )}
              </div>
              {selectedMethod.public_config.instructions && (
                <p className="text-xs text-[#5C5349]">{selectedMethod.public_config.instructions}</p>
              )}
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-1">
                <input
                  value={manualRef}
                  onChange={(e) => setManualRef(e.target.value)}
                  placeholder="Enter transaction reference (e.g. FT26120...)"
                  className="tibeb-input !min-h-[40px] !text-xs bg-white"
                />
                <div className="flex items-center gap-2">
                  <input
                    ref={receiptInputRef}
                    type="file"
                    accept="image/*"
                    onChange={handleReceiptUpload}
                    className="hidden"
                  />
                  <button
                    type="button"
                    disabled={uploadingReceipt}
                    onClick={() => receiptInputRef.current?.click()}
                    className="btn-outline !min-h-[40px] !px-3 !text-xs bg-white w-full justify-center"
                  >
                    {uploadingReceipt ? (
                      <Loader2 className="w-3.5 h-3.5 animate-spin" />
                    ) : (
                      <ImagePlus className="w-3.5 h-3.5 text-[#B55029]" />
                    )}
                    {manualReceiptUrl ? "Receipt attached ✓" : "Upload receipt (optional)"}
                  </button>
                </div>
              </div>
            </div>
          )}
        </div>
      ) : (
        <p className="mt-4 text-xs text-amber-800 bg-amber-50 border border-amber-200 rounded-xl p-3">
          No paid payment methods are currently enabled by the platform admin.
        </p>
      )}

      {error && <p className="text-sm text-red-700 font-medium mt-3">{error}</p>}
      {successMsg && <p className="text-sm text-emerald-800 font-semibold mt-3">{successMsg}</p>}

      <div className="mt-5 flex flex-wrap items-center gap-3">
        <button
          type="button"
          disabled={submitting || methods.length === 0}
          onClick={() => handleCheckout(selectedTier)}
          className="btn-clay !min-h-[46px] !px-6 text-sm"
        >
          {submitting ? (
            <Loader2 className="w-4 h-4 animate-spin" />
          ) : selectedMethod?.provider_type === "manual_bank" ? (
            <>
              Submit Transfer · {formatMinor(activeAmountMinor, selectedCurrency)}
            </>
          ) : (
            <>
              Pay {formatMinor(activeAmountMinor, selectedCurrency)} via{" "}
              {selectedMethod?.display_name || "Checkout"}
            </>
          )}
        </button>

        {variant === "profile" &&
          paySettings?.allow_free_tier !== false &&
          (!subscription || subscription.status !== "active") && (
            <button
              type="button"
              disabled={submitting}
              onClick={() => handleCheckout("free")}
              className="btn-outline !min-h-[46px] !px-5 text-sm"
            >
              Subscribe free ($0)
            </button>
          )}

        <span className="text-[11px] text-[#7A7065] ml-auto">
          {paySettings?.paywall_footer_note ||
            `${writerSharePct}% goes automatically to ${writer.display_name} · ${platformFeePct}% Tibeb platform fee`}{" "}
          ·{" "}
          <Link href="/terms" className="underline hover:text-[#1E1914]">
            Terms
          </Link>{" "}
          &amp;{" "}
          <Link href="/privacy" className="underline hover:text-[#1E1914]">
            Privacy
          </Link>
        </span>
      </div>
    </div>
  );
}
