"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { CheckCircle2, Loader2 } from "lucide-react";
import { apiFetch, getGoogleAuthURL } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { UserDTO } from "@/lib/types";
import { TibebBorderBand, TibebLogo } from "@/components/TibebBrand";

export default function RegisterPage() {
  const router = useRouter();
  const { refreshMe } = useAuth();

  const [displayName, setDisplayName] = useState("");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [agreed, setAgreed] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  // Step 2: optional 6-digit email verification code (Page 1 user flow)
  const [verifyStep, setVerifyStep] = useState(false);
  const [code, setCode] = useState("");
  const [devCode, setDevCode] = useState("");

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!agreed) {
      setError("Please agree to the Terms and Privacy Policy.");
      return;
    }
    setError("");
    setLoading(true);
    try {
      const res = await apiFetch<{ user: UserDTO; dev_verification_code?: string }>(
        "/auth/register",
        {
          method: "POST",
          body: JSON.stringify({
            display_name: displayName,
            username: username || displayName.toLowerCase().replace(/[^a-z0-9]+/g, ""),
            email,
            password,
          }),
        }
      );
      await refreshMe();
      if (res.dev_verification_code) {
        setDevCode(res.dev_verification_code);
      }
      setVerifyStep(true);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Could not create account");
    } finally {
      setLoading(false);
    }
  };

  const handleVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      await apiFetch("/auth/verify-email", {
        method: "POST",
        body: JSON.stringify({ code }),
      });
      await refreshMe();
      router.push("/onboarding");
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Invalid verification code");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-dvh grid grid-cols-1 lg:grid-cols-12 bg-[#F6F0E4]">
      <aside className="hidden lg:flex lg:col-span-5 bg-[#252E5B] text-[#FAF6EE] p-12 flex-col justify-between">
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
            Read, write, curate editions, design custom PDF print templates, and join slow-moving
            circles.
          </p>
        </div>

        <TibebBorderBand height={10} />
      </aside>

      <main className="lg:col-span-7 flex flex-col justify-center px-5 py-10 sm:px-10">
        <div className="w-full max-w-md mx-auto">
          <div className="lg:hidden mb-8">
            <Link href="/">
              <TibebLogo size="md" />
            </Link>
          </div>

          <div className="tibeb-card p-6 sm:p-9">
            {!verifyStep ? (
              <>
                <h2 className="font-display text-3xl font-bold text-[#1E1914]">
                  Create your account
                </h2>
                <p className="text-sm text-[#5C5349] mt-1 mb-6">
                  Read, write, curate and join circles
                </p>

                <form onSubmit={handleRegister} className="space-y-4">
                  <div>
                    <label className="block text-sm font-semibold mb-1.5">Full name</label>
                    <input
                      required
                      value={displayName}
                      onChange={(e) => setDisplayName(e.target.value)}
                      placeholder="Your name"
                      className="tibeb-input"
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-semibold mb-1.5">Username</label>
                    <input
                      required
                      value={username}
                      onChange={(e) => setUsername(e.target.value)}
                      placeholder="e.g. creed47"
                      className="tibeb-input"
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-semibold mb-1.5">Email</label>
                    <input
                      type="email"
                      required
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      placeholder="you@email.com"
                      className="tibeb-input"
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-semibold mb-1.5">Password</label>
                    <input
                      type="password"
                      required
                      minLength={8}
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      placeholder="At least 8 characters"
                      className="tibeb-input"
                    />
                  </div>

                  <label className="flex items-start gap-2.5 text-xs text-[#5C5349] cursor-pointer py-1 leading-relaxed">
                    <input
                      type="checkbox"
                      checked={agreed}
                      onChange={(e) => setAgreed(e.target.checked)}
                      className="w-4 h-4 mt-0.5 accent-[#B55029] shrink-0"
                    />
                    <span>
                      I agree to the{" "}
                      <Link
                        href="/terms"
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-semibold text-[#B55029] underline underline-offset-4 hover:text-[#983F1D]"
                      >
                        Terms of Service
                      </Link>{" "}
                      and{" "}
                      <Link
                        href="/privacy"
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-semibold text-[#B55029] underline underline-offset-4 hover:text-[#983F1D]"
                      >
                        Privacy Policy
                      </Link>
                      .
                    </span>
                  </label>

                  {error && (
                    <p className="text-sm text-red-700 bg-red-50 border border-red-200 rounded-xl px-3.5 py-2.5">
                      {error}
                    </p>
                  )}

                  <button type="submit" disabled={loading} className="btn-clay w-full !min-h-[48px]">
                    {loading ? <Loader2 className="w-4 h-4 animate-spin" /> : "Create account"}
                  </button>
                </form>

                <div className="flex items-center gap-3 my-5 text-xs text-[#5C5349]">
                  <span className="h-px flex-1 bg-[#1E1914]/15" />
                  or
                  <span className="h-px flex-1 bg-[#1E1914]/15" />
                </div>

                <a href={getGoogleAuthURL()} className="btn-outline w-full !min-h-[48px]">
                  <span className="w-5 h-5 rounded-full border border-[#1E1914]/50 text-xs font-bold inline-flex items-center justify-center">
                    G
                  </span>
                  Sign up with Google
                </a>

                <p className="text-center text-sm text-[#5C5349] mt-6">
                  Have an account?{" "}
                  <Link
                    href="/login"
                    className="font-semibold text-[#B55029] underline underline-offset-4"
                  >
                    Sign in
                  </Link>
                </p>
              </>
            ) : (
              <div>
                <div className="w-11 h-11 rounded-full bg-[#B55029]/12 text-[#B55029] flex items-center justify-center mb-4">
                  <CheckCircle2 className="w-6 h-6" />
                </div>
                <h2 className="font-display text-2xl font-bold mb-1">Verify your email</h2>
                <p className="text-sm text-[#5C5349] mb-4">
                  Enter the 6-digit verification code sent to <strong>{email}</strong>.
                </p>

                {devCode && (
                  <div className="mb-4 rounded-xl bg-[#E8DEC9] border border-[#1E1914]/20 px-4 py-3 text-sm">
                    Verification code (dev preview):{" "}
                    <strong className="tracking-widest font-mono text-base">{devCode}</strong>
                  </div>
                )}

                <form onSubmit={handleVerify} className="space-y-4">
                  <input
                    required
                    value={code}
                    onChange={(e) => setCode(e.target.value)}
                    placeholder="Enter 6-digit code"
                    className="tibeb-input text-center tracking-[0.25em] font-mono text-lg"
                  />
                  {error && <p className="text-sm text-red-700">{error}</p>}
                  <button disabled={loading} className="btn-clay w-full !min-h-[48px]">
                    {loading ? <Loader2 className="w-4 h-4 animate-spin" /> : "Verify & continue"}
                  </button>
                </form>

                <button
                  type="button"
                  onClick={() => router.push("/onboarding")}
                  className="w-full text-center text-xs font-semibold text-[#5C5349] hover:text-[#1E1914] mt-4 py-2 cursor-pointer"
                >
                  Skip for now → Choose topics & roles
                </button>
              </div>
            )}
          </div>
        </div>
      </main>
    </div>
  );
}
