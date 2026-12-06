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

  const [status, setStatus] = useState<"verifying" | "succeeded" | "pending" | "failed">("verifying");
  const [message, setMessage] = useState("Confirming your payment with the provider…");

  useEffect(() => {
    if (!ref) {
      setStatus("failed");
      setMessage("Missing payment reference.");
      return;
    }

    let attempts = 0;
    const check = async () => {
      attempts++;
      try {
        const res = await apiFetch<{ status: string }>(`/payments/checkouts/${encodeURIComponent(ref)}`);
        if (res.status === "succeeded") {
          setStatus("succeeded");
          setMessage("Payment verified! Your paid subscription is now active.");
          setTimeout(() => router.replace(nextPath), 1800);
          return;
        }
        if (res.status === "pending_review") {
          setStatus("pending");
          setMessage("Your transfer is awaiting admin review. We will unlock access once approved.");
          return;
        }
        if (res.status === "failed" || res.status === "canceled") {
          setStatus("failed");
          setMessage("This payment was not completed.");
          return;
        }
        if (attempts < 4) {
          setTimeout(check, 2000);
        } else {
          setStatus("pending");
          setMessage("Your payment is still processing via webhook. Refresh shortly to access unlocked essays.");
        }
      } catch {
        setStatus("failed");
        setMessage("Could not verify this payment reference.");
      }
    };
    check();
  }, [ref, nextPath, router]);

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
          {status === "pending" && "Payment Processing"}
          {status === "failed" && "Payment Incomplete"}
        </h1>
        <p className="text-sm text-[#5C5349]">{message}</p>
        {ref && (
          <p className="text-xs font-mono text-[#7A7065]">Ref: {ref}</p>
        )}
        <div className="pt-2">
          <Link href={nextPath} className="btn-clay">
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
