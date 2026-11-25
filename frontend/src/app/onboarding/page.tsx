"use client";

import React, { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { BookOpen, Check, Layers, Loader2, PenTool } from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { RoleName, Topic } from "@/lib/types";
import { TibebLogo } from "@/components/TibebBrand";

const ROLE_OPTIONS: {
  id: RoleName;
  title: string;
  desc: string;
  icon: React.ComponentType<{ className?: string }>;
  locked?: boolean;
}[] = [
  {
    id: "reader",
    title: "Reader",
    desc: "Curated feed, highlights, offline library, circles, and custom PDF downloads.",
    icon: BookOpen,
    locked: true,
  },
  {
    id: "writer",
    title: "Writer",
    desc: "Publish long-form essays with inline images, drafts, and scheduled releases.",
    icon: PenTool,
  },
  {
    id: "curator",
    title: "Curator",
    desc: "Build public reading collections, bundled newsletter editions, and host circles.",
    icon: Layers,
  },
];

export default function OnboardingPage() {
  const router = useRouter();
  const { user, loading: authLoading, refreshMe } = useAuth();
  const [step, setStep] = useState<1 | 2>(1);
  const [roles, setRoles] = useState<RoleName[]>(["reader", "writer", "curator"]);
  const [topics, setTopics] = useState<Topic[]>([]);
  const [selectedTopics, setSelectedTopics] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!authLoading && !user) {
      router.replace("/login");
    }
  }, [authLoading, user, router]);

  useEffect(() => {
    apiFetch<{ topics: Topic[] }>("/topics")
      .then((res) => setTopics(res.topics || []))
      .catch(() => {});
  }, []);

  const toggleRole = (role: RoleName) => {
    if (role === "reader") return;
    setRoles((prev) =>
      prev.includes(role) ? prev.filter((r) => r !== role) : [...prev, role]
    );
  };

  const toggleTopic = (id: string) => {
    setSelectedTopics((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]
    );
  };

  const handleFinish = async () => {
    if (selectedTopics.length < 3) {
      setError("Pick at least three topics so we can curate your feed first.");
      return;
    }
    setSaving(true);
    setError("");
    try {
      await apiFetch("/me/onboarding", {
        method: "POST",
        body: JSON.stringify({ roles, topic_ids: selectedTopics }),
      });
      await refreshMe();
      router.push("/feed");
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Could not save onboarding");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="min-h-dvh bg-[#F6F0E4] flex flex-col items-center justify-center px-4 py-10">
      <div className="mb-8">
        <TibebLogo size="md" />
      </div>

      <div className="tibeb-card w-full max-w-2xl p-6 sm:p-10">
        {/* Progress bar matching Page 8 */}
        <p className="text-xs font-bold uppercase tracking-[0.14em] text-[#5C5349] mb-2">
          STEP {step} OF 2
        </p>
        <div className="grid grid-cols-2 gap-2.5 mb-8">
          <div className="h-1.5 rounded-full bg-[#B55029]" />
          <div
            className={`h-1.5 rounded-full transition-colors ${
              step === 2 ? "bg-[#B55029]" : "bg-[#D9CDB8]"
            }`}
          />
        </div>

        {step === 1 ? (
          <div>
            <h1 className="font-display text-3xl sm:text-4xl font-bold text-[#1E1914] mb-2">
              How will you use Tibeb?
            </h1>
            <p className="text-sm sm:text-base text-[#5C5349] mb-6">
              Select as many roles as you like—you can be a Reader, Writer, and Curator all at
              once, and adjust anytime in Settings.
            </p>

            <div className="space-y-3 mb-8">
              {ROLE_OPTIONS.map((opt) => {
                const Icon = opt.icon;
                const active = roles.includes(opt.id);
                return (
                  <button
                    key={opt.id}
                    type="button"
                    onClick={() => toggleRole(opt.id)}
                    className={`w-full text-left p-4 sm:p-5 rounded-xl border transition flex items-start gap-4 cursor-pointer ${
                      active
                        ? "border-[#1E1914] bg-[#FFFDF9] ring-2 ring-[#B55029]/20"
                        : "border-[#1E1914]/30 bg-[#FBF8F1] hover:border-[#1E1914]"
                    }`}
                  >
                    <div
                      className={`w-11 h-11 rounded-xl flex items-center justify-center shrink-0 ${
                        active ? "bg-[#1E1914] text-[#FAF6EE]" : "bg-[#E8DEC9] text-[#5C5349]"
                      }`}
                    >
                      <Icon className="w-5 h-5" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <div className="flex items-center gap-2">
                        <span className="font-display text-lg font-bold">{opt.title}</span>
                        {opt.locked && (
                          <span className="text-[11px] font-semibold px-2 py-0.5 rounded-full bg-[#E8DEC9] text-[#5C5349]">
                            Always included
                          </span>
                        )}
                      </div>
                      <p className="text-sm text-[#5C5349] mt-0.5">{opt.desc}</p>
                    </div>
                    <div
                      className={`w-6 h-6 rounded-full border flex items-center justify-center shrink-0 mt-1 ${
                        active
                          ? "bg-[#B55029] border-[#B55029] text-white"
                          : "border-[#1E1914]/40"
                      }`}
                    >
                      {active && <Check className="w-3.5 h-3.5" />}
                    </div>
                  </button>
                );
              })}
            </div>

            <div className="flex items-center justify-between gap-3">
              <button
                type="button"
                onClick={() => setRoles(["reader", "writer", "curator"])}
                className="text-sm font-semibold text-[#B55029] hover:underline cursor-pointer"
              >
                Select all roles
              </button>
              <button type="button" onClick={() => setStep(2)} className="btn-clay !px-8">
                Continue
              </button>
            </div>
          </div>
        ) : (
          <div>
            <h1 className="font-display text-3xl sm:text-4xl font-bold text-[#1E1914] mb-2">
              What do you love to read?
            </h1>
            <p className="text-sm sm:text-base text-[#5C5349] mb-6">
              Pick at least three. We use these to curate your home feed first—you can change them
              later.
            </p>

            {/* Topic Pills matching Page 8 */}
            <div className="flex flex-wrap gap-3 mb-8">
              {topics.map((t) => {
                const active = selectedTopics.includes(t.id);
                return (
                  <button
                    key={t.id}
                    type="button"
                    onClick={() => toggleTopic(t.id)}
                    className={`min-h-[46px] px-5 rounded-xl border text-[15px] font-semibold transition cursor-pointer ${
                      active
                        ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914] shadow-sm"
                        : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/45 hover:border-[#1E1914]"
                    }`}
                  >
                    {t.name}
                  </button>
                );
              })}
            </div>

            {error && (
              <p className="text-sm text-red-700 bg-red-50 border border-red-200 rounded-xl px-4 py-2.5 mb-5">
                {error}
              </p>
            )}

            <div className="flex items-center justify-between gap-3">
              <button type="button" onClick={() => setStep(1)} className="btn-outline !px-6">
                Back
              </button>
              <button
                type="button"
                disabled={saving || selectedTopics.length < 3}
                onClick={handleFinish}
                className="btn-clay !px-8"
              >
                {saving ? (
                  <Loader2 className="w-4 h-4 animate-spin" />
                ) : (
                  `Continue (${selectedTopics.length}/3+)`
                )}
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
