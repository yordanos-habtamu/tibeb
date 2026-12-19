"use client";

import React, { Suspense, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { CheckCircle2, Clock, Loader2, XCircle } from "lucide-react";
import { apiFetch } from "@/lib/api";
import { AppShell } from "@/components/AppShell";

function CallbackInner() {
  const params = useSearchParams();
  const router = useRouter();
  const ref = params.get("ref") || params.get("tx_ref") || "";
  const nextPath = params.get("next") || "/feed";
  const checkoutUrl = params.get("checkout") || "";

  const [status, setStatus] = useState<"verifying" | "succeeded" | "pending" | "failed">("verifying");
  const [message, setMessage] = useState("Confirming your payment with Chapa…");
  const [checkingNow, setCheckingNow] = useState(false);

  const verifyOnce = async (): Promise<string> => {
    const res = await apiFetch<{ status: string }>(`/payments/checkouts/${encodeURIComponent(ref)}`);
    if (res.status === "succeeded") {
      setStatus("succeeded");
      setMessage("Payment verified! Your paid subscription is now active.");
      setTimeout(() => router.replace(nextPath), 1800);
      return "succeeded";
    }
    if (res.status === "pending_review") {
      setStatus("pending");
      setMessage("Your transfer is awaiting admin review. We will unlock access once approved.");
      return "pending_review";
    }
    if (res.status === "failed" || res.status === "canceled") {
      setStatus("failed");
      setMessage("This payment was not completed.");
      return res.status;
    }
    return "pending";
  };

  useEffect(() => {
    if (!ref) {
      setStatus("failed");
      setMessage("Missing payment reference.");
      return;
    }

    let cancelled = false;
    let attempts = 0;
    const check = async () => {
      if (cancelled) return;
      attempts++;
      try {
        const result = await verifyOnce();
        if (result !== "pending" || cancelled) return;
        if (attempts < 6) {
          setTimeout(check, 2500);
        } else {
          setStatus("pending");
          setMessage(
            checkoutUrl
              ? "Complete the payment on the Chapa tab, then click “Check payment status” below."
              : "Your payment is still processing. Click “Check payment status” shortly to unlock access."
          );
        }
      } catch {
        if (!cancelled) {
          setStatus("failed");
          setMessage("Could not verify this payment reference.");
        }
      }
    };
    check();
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ref, nextPath]);

  const handleManualCheck = async () => {
    if (!ref) return;
    setCheckingNow(true);
    try {
      const result = await verifyOnce();
      if (result === "pending") {
        setStatus("pending");
        setMessage("Still pending on Chapa — finish paying in the Chapa checkout tab and click again.");
      }
    } catch {
      setStatus("failed");
      setMessage("Could not verify this payment reference.");
    } finally {
      setCheckingNow(false);
    }
  };

  return (
    <div className="max-w-lg mx-auto px-4 py-16">
      <div className="tibeb-card p-8 text-center space-y-4">
        {status === "verifying" && <Loader2 className="w-10 h-10 text-[#B55029] animate-spin mx-auto" />}
        {status === "succeeded" && <CheckCircle2 className="w-12 h-12 text-emerald-700 mx-auto" />}
        {status === "pending" && <Clock className="w-12 h-12 text-[#252E5B] mx-auto" />}
        {status === "failed" && <XCircle className="w-12 h-12 text-red-700 mx-auto" />}

        <h1 className="font-display text-2xl font-bold text-[#1E1914]">
          {status === "verifying" && "Verifying Payment"}
          {status === "succeeded" && "Subscription Unlocked"}
          {status === "pending" && "Waiting for Payment"}
          {status === "failed" && "Payment Incomplete"}
        </h1>
        <p className="text-sm text-[#5C5349]">{message}</p>
        {ref && (
          <p className="text-xs font-mono text-[#7A7065]">Ref: {ref}</p>
        )}
        <div className="pt-2 flex flex-wrap items-center justify-center gap-3">
          {status !== "succeeded" && ref && (
            <button
              type="button"
              disabled={checkingNow}
              onClick={handleManualCheck}
              className="btn-clay"
            >
              {checkingNow ? <Loader2 className="w-4 h-4 animate-spin" /> : "Check payment status"}
            </button>
          )}
          {checkoutUrl && status !== "succeeded" && (
            <a
              href={checkoutUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="btn-outline"
            >
              Open Chapa checkout →
            </a>
          )}
          <Link href={nextPath} className={status === "succeeded" ? "btn-clay" : "btn-outline"}>
            Continue reading →
          </Link>
        </div>
      </div>
    </div>
  );
}

export default function PaymentCallbackPage() {
  return (
    <AppShell>
      <Suspense fallback={<div className="p-16 text-center text-sm text-[#5C5349]">Verifying…</div>}>
        <CallbackInner />
      </Suspense>
    </AppShell>
  );
}
