"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Loader2 } from "lucide-react";
import { apiFetch, getGoogleAuthURL } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { UserDTO } from "@/lib/types";
import { TibebBorderBand, TibebLogo } from "@/components/TibebBrand";

const OAUTH_ERROR_MESSAGES: Record<string, string> = {
  google_not_configured: "Google sign-in is not enabled yet. Please sign in with email and password.",
  invalid_oauth_state: "Your Google sign-in session expired. Please try again.",
  oauth_exchange_failed: "Could not complete Google sign-in. Please try again.",
  google_profile_failed: "Could not read your Google profile. Please try again.",
  google_profile_invalid: "Your Google account did not return a valid email address.",
  session_failed: "Could not start your session. Please try again.",
};

export default function LoginPage() {
  const router = useRouter();
  const { refreshMe } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    const code = new URLSearchParams(window.location.search).get("error");
    if (code) {
      setError(OAUTH_ERROR_MESSAGES[code] || "Sign-in failed. Please try again.");
    }
  }, []);

  // Inline Forgot Password flow
  const [forgotMode, setForgotMode] = useState(false);
  const [resetSent, setResetSent] = useState(false);
  const [resetCode, setResetCode] = useState("");
  const [devCodeHint, setDevCodeHint] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [infoMsg, setInfoMsg] = useState("");

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await apiFetch<{ user: UserDTO }>("/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      await refreshMe();
      if (!res.user.onboarding_completed) {
        router.push("/onboarding");
      } else {
        router.push("/feed");
      }
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Could not sign in");
    } finally {
      setLoading(false);
    }
  };

  const handleRequestReset = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await apiFetch<{ message: string; dev_reset_code?: string }>(
        "/auth/forgot-password",
        { method: "POST", body: JSON.stringify({ email }) }
      );
      setResetSent(true);
      setInfoMsg(res.message);
      if (res.dev_reset_code) setDevCodeHint(res.dev_reset_code);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Reset request failed");
    } finally {
      setLoading(false);
    }
  };

  const handleConfirmReset = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      await apiFetch("/auth/reset-password", {
        method: "POST",
        body: JSON.stringify({ email, code: resetCode, new_password: newPassword }),
      });
      setForgotMode(false);
      setResetSent(false);
      setInfoMsg("Password updated! Sign in with your new password.");
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Could not reset password");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-dvh grid grid-cols-1 lg:grid-cols-12 bg-[#F6F0E4]">
      {/* Deep Indigo Left Brand Panel (Page 7) */}
      <aside className="hidden lg:flex lg:col-span-5 bg-[#252E5B] text-[#FAF6EE] p-12 flex-col justify-between relative overflow-hidden">
        <Link href="/">
          <TibebLogo size="md" dark />
        </Link>

        <div className="my-auto py-12">
          <div className="font-ethiopic text-7xl text-[#E39A76] mb-6 select-none">ጸ</div>
          <h1 className="font-display text-4xl font-bold leading-tight mb-4">
            Write it well.
            <br />
            Gather around it.
          </h1>
          <p className="text-[#D4DACB] text-base max-w-sm leading-relaxed">
            Long-form writing, PDFs you design yourself, and circles for the people who love your
            work.
          </p>
        </div>

        <TibebBorderBand height={10} />
      </aside>

      {/* Right Auth Form */}
      <main className="lg:col-span-7 flex flex-col justify-center px-5 py-10 sm:px-10">
        <div className="w-full max-w-md mx-auto">
          <div className="lg:hidden mb-8">
            <Link href="/">
              <TibebLogo size="md" />
            </Link>
          </div>

          <div className="tibeb-card p-6 sm:p-9">
            {!forgotMode ? (
              <>
                <h2 className="font-display text-3xl font-bold text-[#1E1914]">Welcome back</h2>
                <p className="text-sm text-[#5C5349] mt-1 mb-6">
                  Sign in to keep reading, writing, and curating
                </p>

                {infoMsg && (
                  <div className="mb-4 text-sm text-emerald-900 bg-emerald-50 border border-emerald-200 rounded-xl px-3.5 py-2.5">
                    {infoMsg}
                  </div>
                )}

                <form onSubmit={handleLogin} className="space-y-4">
                  <div>
                    <label className="block text-sm font-semibold mb-1.5">Email or username</label>
                    <input
                      type="text"
                      required
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      placeholder="you@email.com or username"
                      className="tibeb-input"
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-semibold mb-1.5">Password</label>
                    <input
                      type="password"
                      required
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      placeholder="Your password"
                      className="tibeb-input"
                    />
                    <div className="text-right mt-1.5">
                      <button
                        type="button"
                        onClick={() => {
                          setForgotMode(true);
                          setError("");
                        }}
                        className="text-xs font-semibold text-[#B55029] underline underline-offset-4 cursor-pointer"
                      >
                        Forgot password?
                      </button>
                    </div>
                  </div>

                  {error && (
                    <p className="text-sm text-red-700 bg-red-50 border border-red-200 rounded-xl px-3.5 py-2.5">
                      {error}
                    </p>
                  )}

                  <button type="submit" disabled={loading} className="btn-ink w-full !min-h-[48px]">
                    {loading ? <Loader2 className="w-4 h-4 animate-spin" /> : "Sign in"}
                  </button>
                </form>

                <div className="flex items-center gap-3 my-5 text-xs text-[#5C5349]">
                  <span className="h-px flex-1 bg-[#1E1914]/15" />
                  or
                  <span className="h-px flex-1 bg-[#1E1914]/15" />
                </div>

                <a
                  href={getGoogleAuthURL()}
                  className="btn-outline w-full !min-h-[48px] text-center"
                >
                  <span className="w-5 h-5 rounded-full border border-[#1E1914]/50 text-xs font-bold inline-flex items-center justify-center">
                    G
                  </span>
                  Continue with Google
                </a>

                <p className="text-center text-sm text-[#5C5349] mt-6">
                  New here?{" "}
                  <Link
                    href="/register"
                    className="font-semibold text-[#B55029] underline underline-offset-4"
                  >
                    Create an account
                  </Link>
                </p>
              </>
            ) : (
              <>
                <h2 className="font-display text-2xl font-bold mb-1">Reset your password</h2>
                <p className="text-sm text-[#5C5349] mb-5">
                  {resetSent
                    ? "Enter the 6-digit code and choose a new password."
                    : "Enter your account email to receive a reset code."}
                </p>

                {devCodeHint && (
                  <div className="mb-4 text-xs bg-[#E8DEC9] border border-[#1E1914]/20 rounded-xl px-3.5 py-2.5">
                    Dev reset code: <strong className="tracking-widest">{devCodeHint}</strong>
                  </div>
                )}

                {!resetSent ? (
                  <form onSubmit={handleRequestReset} className="space-y-4">
                    <input
                      type="email"
                      required
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      placeholder="you@email.com"
                      className="tibeb-input"
                    />
                    {error && <p className="text-sm text-red-700">{error}</p>}
                    <button disabled={loading} className="btn-clay w-full">
                      {loading ? <Loader2 className="w-4 h-4 animate-spin" /> : "Send reset code"}
                    </button>
                  </form>
                ) : (
                  <form onSubmit={handleConfirmReset} className="space-y-4">
                    <input
                      required
                      value={resetCode}
                      onChange={(e) => setResetCode(e.target.value)}
                      placeholder="6-digit code"
                      className="tibeb-input"
                    />
                    <input
                      type="password"
                      required
                      minLength={8}
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                      placeholder="New password (8+ characters)"
                      className="tibeb-input"
                    />
                    {error && <p className="text-sm text-red-700">{error}</p>}
                    <button disabled={loading} className="btn-clay w-full">
                      {loading ? <Loader2 className="w-4 h-4 animate-spin" /> : "Update password"}
                    </button>
                  </form>
                )}

                <button
                  type="button"
                  onClick={() => {
                    setForgotMode(false);
                    setResetSent(false);
                    setError("");
                  }}
                  className="mt-4 text-sm font-semibold text-[#5C5349] hover:text-[#1E1914] cursor-pointer"
                >
                  ← Back to sign in
                </button>
              </>
            )}
          </div>

          <p className="text-center text-xs text-[#5C5349] mt-5">
            By signing in, you agree to Tibeb&rsquo;s{" "}
            <Link
              href="/terms"
              className="font-semibold text-[#1E1914] hover:text-[#B55029] underline underline-offset-4"
            >
              Terms of Service
            </Link>{" "}
            and{" "}
            <Link
              href="/privacy"
              className="font-semibold text-[#1E1914] hover:text-[#B55029] underline underline-offset-4"
            >
              Privacy Policy
            </Link>
            .
          </p>
        </div>
      </main>
    </div>
  );
}
