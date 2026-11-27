"use client";

import React, { useState } from "react";
import { useRouter } from "next/navigation";
import { Check, Crown, Loader2, Lock, Sparkles } from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  SubscriptionTier,
  UserDTO,
  WriterSubscriptionDTO,
  WriterSubscriptionPlanDTO,
} from "@/lib/types";
import { formatUSD } from "./AnalyticsChart";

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
  const { user } = useAuth();
  const [selectedTier, setSelectedTier] = useState<SubscriptionTier>("monthly");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const [successMsg, setSuccessMsg] = useState("");

  const isPaidMember =
    subscription &&
    subscription.status === "active" &&
    subscription.tier !== "free";

  const handleSubscribe = async (tier: SubscriptionTier) => {
    if (!user) {
      router.push("/login");
      return;
    }
    setSubmitting(true);
    setError("");
    setSuccessMsg("");
    try {
      await apiFetch(`/writers/${writer.username}/subscribe`, {
        method: "POST",
        body: JSON.stringify({
          tier,
          source_article_id: sourceArticleId || null,
        }),
      });
      setSuccessMsg(
        tier === "free"
          ? `You're now subscribed to ${writer.display_name}'s free essays.`
          : `Welcome! You're now a ${tier} subscriber to ${writer.display_name}.`
      );
      onSubscribed();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Could not complete subscription");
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

  return (
    <div
      className={`rounded-2xl border-2 border-[#1E1914]/25 bg-[#FFFDF9] p-6 sm:p-8 shadow-sm ${
        variant === "paywall" ? "relative -mt-8 z-10" : ""
      }`}
    >
      <div className="flex flex-wrap items-center gap-2 mb-3">
        <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#252E5B] text-[#FAF6EE] text-[11px] font-bold uppercase tracking-wider">
          {variant === "paywall" ? <Lock className="w-3.5 h-3.5" /> : <Sparkles className="w-3.5 h-3.5" />}
          {variant === "paywall" ? "Paid Subscriber Essay" : "Support Independent Writing"}
        </span>
        {subscription?.tier === "free" && subscription.status === "active" && (
          <span className="text-xs font-semibold text-[#5C5349]">
            Currently on Free tier · Upgrade to unlock
          </span>
        )}
      </div>

      <h3 className="font-display text-2xl sm:text-3xl font-bold text-[#1E1914] leading-tight">
        {variant === "paywall"
          ? `Continue reading with a paid subscription to ${writer.display_name}`
          : `Subscribe to ${writer.display_name}`}
      </h3>
      <p className="text-sm text-[#5C5349] mt-2 leading-relaxed max-w-2xl">
        {plan.tagline || `Support ${writer.display_name}'s essays, archives, and custom print-ready PDF editions.`}
      </p>
      {plan.benefits_text && (
        <p className="text-xs text-[#5C5349] mt-2 flex items-start gap-1.5">
          <Check className="w-4 h-4 text-[#B55029] shrink-0 mt-0.5" />
          <span>{plan.benefits_text}</span>
        </p>
      )}

      {/* Substack-Style 3 Paid Tiers Picker */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 mt-6">
        {[
          {
            id: "monthly" as SubscriptionTier,
            name: "Monthly",
            price: formatUSD(plan.monthly_price_cents, false),
            cadence: "/ month",
            badge: "",
            desc: "Billed monthly · Cancel anytime",
          },
          {
            id: "annual" as SubscriptionTier,
            name: "Annual",
            price: formatUSD(plan.annual_price_cents, false),
            cadence: "/ year",
            badge: monthlySavings > 0 ? `Save ${monthlySavings}%` : "Popular",
            desc: "Best value for regular readers",
          },
          {
            id: "founding" as SubscriptionTier,
            name: "Founding Member",
            price: formatUSD(plan.founding_price_cents, false),
            cadence: "/ year",
            badge: "Patron",
            desc: "Extra support for independent craft",
          },
        ].map((t) => {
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
              <p className="text-[11px] text-[#5C5349] mt-1">{t.desc}</p>
            </button>
          );
        })}
      </div>

      {error && <p className="text-sm text-red-700 font-medium mt-3">{error}</p>}
      {successMsg && <p className="text-sm text-emerald-800 font-semibold mt-3">{successMsg}</p>}

      <div className="mt-5 flex flex-wrap items-center gap-3">
        <button
          type="button"
          disabled={submitting}
          onClick={() => handleSubscribe(selectedTier)}
          className="btn-clay !min-h-[46px] !px-6 text-sm"
        >
          {submitting ? (
            <Loader2 className="w-4 h-4 animate-spin" />
          ) : (
            <>
              Subscribe ({selectedTier}) ·{" "}
              {selectedTier === "monthly"
                ? formatUSD(plan.monthly_price_cents, false) + "/mo"
                : selectedTier === "annual"
                ? formatUSD(plan.annual_price_cents, false) + "/yr"
                : formatUSD(plan.founding_price_cents, false) + "/yr"}
            </>
          )}
        </button>

        {variant === "profile" && (!subscription || subscription.status !== "active") && (
          <button
            type="button"
            disabled={submitting}
            onClick={() => handleSubscribe("free")}
            className="btn-outline !min-h-[46px] !px-5 text-sm"
          >
            Subscribe free ($0)
          </button>
        )}

        <span className="text-[11px] text-[#7A7065] ml-auto">
          Sandbox billing · 90% goes directly to {writer.display_name} (10% Tibeb fee)
        </span>
      </div>
    </div>
  );
}
