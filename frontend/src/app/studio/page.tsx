"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  BarChart3,
  DollarSign,
  FileText,
  Layers,
  LayoutDashboard,
  Lock,
  LogOut,
  Monitor,
  PenSquare,
  Plus,
  Settings,
  Shield,
  Star,
  Trash2,
  Unlock,
  Users,
} from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  ArticleCardDTO,
  CuratedCollectionDTO,
  RoleName,
  SessionDTO,
  WriterAnalyticsPayload,
  WriterEarningsPayload,
} from "@/lib/types";
import { AnalyticsChart, formatUSD } from "@/components/AnalyticsChart";
import { TibebBorderBand, UserAvatar } from "@/components/TibebBrand";

type StudioSection = "overview" | "posts" | "analytics" | "earnings" | "curated" | "settings";

export default function StudioPage() {
  const router = useRouter();
  const { user, loading: authLoading, hasRole, refreshMe, logout } = useAuth();

  const [section, setSection] = useState<StudioSection>("overview");
  const [stats, setStats] = useState({
    readers: 0,
    followers: 0,
    pdf_downloads: 0,
    circle_activity: 0,
    collections_count: 0,
    templates_count: 0,
  });
  const [posts, setPosts] = useState<ArticleCardDTO[]>([]);
  const [collections, setCollections] = useState<CuratedCollectionDTO[]>([]);
  const [allArticles, setAllArticles] = useState<ArticleCardDTO[]>([]);
  const [sessions, setSessions] = useState<SessionDTO[]>([]);

  // Substack-style Writer Analytics & Earnings state
  const [analyticsDays, setAnalyticsDays] = useState(30);
  const [analytics, setAnalytics] = useState<WriterAnalyticsPayload | null>(null);
  const [earnings, setEarnings] = useState<WriterEarningsPayload | null>(null);
  const [subFilter, setSubFilter] = useState<"all" | "paid" | "founding" | "free" | "canceled">("all");
  const [togglingPaywallId, setTogglingPaywallId] = useState<string | null>(null);

  // Plan config form state
  const [planEnabled, setPlanEnabled] = useState(false);
  const [planTagline, setPlanTagline] = useState("");
  const [planBenefits, setPlanBenefits] = useState("");
  const [monthlyDollars, setMonthlyDollars] = useState("5");
  const [annualDollars, setAnnualDollars] = useState("50");
  const [foundingDollars, setFoundingDollars] = useState("150");
  const [planMsg, setPlanMsg] = useState("");

  // Writer Automated Payout Account state
  const [payoutMethod, setPayoutMethod] = useState("sandbox");
  const [payoutAccountId, setPayoutAccountId] = useState("");
  const [payoutBankCode, setPayoutBankCode] = useState("");
  const [payoutBankName, setPayoutBankName] = useState("");
  const [payoutHolder, setPayoutHolder] = useState("");
  const [payoutAcctNum, setPayoutAcctNum] = useState("");
  const [payoutCurrency, setPayoutCurrency] = useState("USD");
  const [payoutAutoOn, setPayoutAutoOn] = useState(true);
  const [payoutMsg, setPayoutMsg] = useState("");

  // Profile & Multi-role Settings state
  const [displayName, setDisplayName] = useState("");
  const [bio, setBio] = useState("");
  const [selectedRoles, setSelectedRoles] = useState<RoleName[]>(["reader"]);
  const [saveMsg, setSaveMsg] = useState("");

  // Curated collection creation
  const [colTitle, setColTitle] = useState("");
  const [colDesc, setColDesc] = useState("");
  const [colArticleIds, setColArticleIds] = useState<string[]>([]);

  useEffect(() => {
    if (!authLoading && !user) {
      router.replace("/login");
    }
  }, [authLoading, user, router]);

  const loadAnalytics = useCallback(
    (days: number) => {
      if (!user) return;
      apiFetch<WriterAnalyticsPayload>(`/studio/analytics?days=${days}`)
        .then((res) => setAnalytics(res))
        .catch(() => {});
    },
    [user]
  );

  const loadEarnings = useCallback(() => {
    if (!user) return;
    apiFetch<WriterEarningsPayload>("/studio/earnings")
      .then((res) => {
        setEarnings(res);
        if (res.plan) {
          setPlanEnabled(res.plan.enabled);
          setPlanTagline(res.plan.tagline || "");
          setPlanBenefits(res.plan.benefits_text || "");
          setMonthlyDollars(String(Math.round((res.plan.monthly_price_cents || 500) / 100)));
          setAnnualDollars(String(Math.round((res.plan.annual_price_cents || 5000) / 100)));
          setFoundingDollars(String(Math.round((res.plan.founding_price_cents || 15000) / 100)));
        }
        if (res.payout_account) {
          setPayoutMethod(res.payout_account.payout_method || "sandbox");
          setPayoutAccountId(res.payout_account.provider_account_id || "");
          setPayoutBankCode(res.payout_account.bank_code || "");
          setPayoutBankName(res.payout_account.bank_name || "");
          setPayoutHolder(res.payout_account.account_holder_name || "");
          setPayoutCurrency(res.payout_account.currency || "USD");
          setPayoutAutoOn(res.payout_account.auto_payout_enabled);
        }
      })
      .catch(() => {});
  }, [user]);

  const loadData = useCallback(async () => {
    if (!user) return;
    setDisplayName(user.display_name);
    setBio(user.bio || "");
    setSelectedRoles(user.roles.filter((r) => r !== "admin"));

    apiFetch<{ stats: typeof stats; recent_posts: ArticleCardDTO[] }>("/studio/overview")
      .then((res) => {
        setStats(res.stats);
        setPosts(res.recent_posts || []);
      })
      .catch(() => {});

    apiFetch<{ collections: CuratedCollectionDTO[] }>("/collections?mine=true")
      .then((res) => setCollections(res.collections || []))
      .catch(() => {});

    apiFetch<{ articles: ArticleCardDTO[] }>("/feed?tab=for_you")
      .then((res) => setAllArticles(res.articles || []))
      .catch(() => {});

    apiFetch<{ sessions: SessionDTO[] }>("/auth/sessions")
      .then((res) => setSessions(res.sessions || []))
      .catch(() => {});

    loadAnalytics(analyticsDays);
    loadEarnings();
  }, [user, analyticsDays, loadAnalytics, loadEarnings]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleTogglePaywall = async (articleId: string, currentAudience: string) => {
    const nextAudience = currentAudience === "paid" ? "free" : "paid";
    setTogglingPaywallId(articleId);
    try {
      await apiFetch(`/articles/${articleId}/audience`, {
        method: "PATCH",
        body: JSON.stringify({ audience: nextAudience }),
      });
      setPosts((prev) =>
        prev.map((p) =>
          p.id === articleId
            ? { ...p, audience: nextAudience as "free" | "paid" | "circle" }
            : p
        )
      );
      setAnalytics((prev) =>
        prev
          ? {
              ...prev,
              posts: prev.posts.map((p) =>
                p.id === articleId
                  ? { ...p, audience: nextAudience as "free" | "paid" | "circle" }
                  : p
              ),
            }
          : prev
      );
      loadEarnings();
    } finally {
      setTogglingPaywallId(null);
    }
  };

  const handleSavePlan = async (e: React.FormEvent) => {
    e.preventDefault();
    setPlanMsg("");
    await apiFetch("/studio/plan", {
      method: "PATCH",
      body: JSON.stringify({
        enabled: planEnabled,
        tagline: planTagline,
        benefits_text: planBenefits,
        monthly_price_cents: Math.max(1, Math.round(Number(monthlyDollars) || 5)) * 100,
        annual_price_cents: Math.max(5, Math.round(Number(annualDollars) || 50)) * 100,
        founding_price_cents: Math.max(10, Math.round(Number(foundingDollars) || 150)) * 100,
      }),
    });
    setPlanMsg("Subscription tiers saved!");
    loadEarnings();
  };

  const handleSavePayoutAccount = async (e: React.FormEvent) => {
    e.preventDefault();
    setPayoutMsg("");
    await apiFetch("/studio/payout-account", {
      method: "PATCH",
      body: JSON.stringify({
        payout_method: payoutMethod,
        provider_account_id: payoutAccountId,
        bank_code: payoutBankCode,
        bank_name: payoutBankName,
        account_holder_name: payoutHolder,
        account_number: payoutAcctNum,
        currency: payoutCurrency,
        auto_payout_enabled: payoutAutoOn,
      }),
    });
    setPayoutAcctNum("");
    setPayoutMsg("Automated payout destination saved!");
    loadEarnings();
  };

  const handleDeletePost = async (id: string) => {
    if (!confirm("Delete this post?")) return;
    await apiFetch(`/articles/${id}`, { method: "DELETE" });
    loadData();
  };

  const handleSaveProfileAndRoles = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaveMsg("");
    await apiFetch("/me/profile", {
      method: "PATCH",
      body: JSON.stringify({ display_name: displayName, bio }),
    });
    await apiFetch("/me/roles", {
      method: "PATCH",
      body: JSON.stringify({ roles: selectedRoles }),
    });
    await refreshMe();
    setSaveMsg("Profile and roles saved!");
  };

  const toggleRole = (r: RoleName) => {
    if (r === "reader") return;
    setSelectedRoles((prev) =>
      prev.includes(r) ? prev.filter((x) => x !== r) : [...prev, r]
    );
  };

  const handleCreateCollection = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!colTitle.trim()) return;
    await apiFetch("/collections", {
      method: "POST",
      body: JSON.stringify({
        title: colTitle.trim(),
        description: colDesc.trim(),
        article_ids: colArticleIds,
        is_public: true,
      }),
    });
    setColTitle("");
    setColDesc("");
    setColArticleIds([]);
    loadData();
  };

  const handleRevokeSession = async (id: string) => {
    await apiFetch(`/auth/sessions/${id}`, { method: "DELETE" });
    setSessions((prev) => prev.filter((s) => s.id !== id));
  };

  if (authLoading || !user) {
    return <div className="min-h-dvh bg-[#F6F0E4]" />;
  }

  const sidebarLinks: { id: StudioSection; label: string; icon: React.ComponentType<{ className?: string }> }[] = [
    { id: "overview", label: "Overview", icon: LayoutDashboard },
    { id: "posts", label: "Posts & Paywalls", icon: PenSquare },
    { id: "analytics", label: "Analytics", icon: BarChart3 },
    { id: "earnings", label: "Earnings & Plans", icon: DollarSign },
    { id: "curated", label: "Curated", icon: Layers },
    { id: "settings", label: "Settings", icon: Settings },
  ];

  const filteredSubscribers = (analytics?.subscribers || []).filter((s) => {
    if (subFilter === "all") return true;
    if (subFilter === "canceled") return s.status === "canceled";
    if (subFilter === "paid") return s.status === "active" && s.tier !== "free";
    if (subFilter === "founding") return s.status === "active" && s.tier === "founding";
    if (subFilter === "free") return s.status === "active" && s.tier === "free";
    return true;
  });

  return (
    <div className="min-h-dvh bg-[#F6F0E4] flex flex-col md:flex-row">
      {/* Dark Espresso Left Studio Sidebar */}
      <aside className="hidden md:flex w-64 bg-[#1C1713] text-[#FAF6EE] flex-col p-6 shrink-0">
        <Link href="/feed" className="font-display text-2xl font-bold tracking-tight mb-8">
          Tibeb Studio
        </Link>

        <nav className="space-y-1.5 flex-1">
          {sidebarLinks.map((item) => {
            const Icon = item.icon;
            const active = section === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setSection(item.id)}
                className={`w-full text-left px-3.5 py-2.5 rounded-xl text-sm font-medium flex items-center gap-3 transition cursor-pointer ${
                  active
                    ? "text-[#E39A76] bg-white/10 font-semibold"
                    : "text-[#D4CBC0] hover:text-white hover:bg-white/5"
                }`}
              >
                <Icon className="w-4 h-4" />
                {item.label}
              </button>
            );
          })}

          <Link
            href="/studio/templates"
            className="w-full text-left px-3.5 py-2.5 rounded-xl text-sm font-medium flex items-center gap-3 text-[#D4CBC0] hover:text-white hover:bg-white/5"
          >
            <FileText className="w-4 h-4" />
            PDF templates
          </Link>

          <Link
            href="/circles"
            className="w-full text-left px-3.5 py-2.5 rounded-xl text-sm font-medium flex items-center gap-3 text-[#D4CBC0] hover:text-white hover:bg-white/5"
          >
            <Users className="w-4 h-4" />
            Circles
          </Link>

          {user.is_admin && (
            <div className="pt-3 mt-3 border-t border-white/10">
              <Link
                href="/admin"
                className="w-full text-left px-3.5 py-2.5 rounded-xl text-sm font-bold flex items-center gap-3 bg-[#252E5B] text-[#FAF6EE] hover:bg-[#313d75] transition"
              >
                <Shield className="w-4 h-4 text-[#E39A76]" />
                Admin Command Center
              </Link>
            </div>
          )}
        </nav>

        <div className="pt-4 border-t border-white/10 space-y-2">
          <Link
            href={`/u/${user.username}`}
            className="flex items-center gap-2.5 px-2 py-1.5 rounded-lg hover:bg-white/5"
          >
            <UserAvatar name={user.display_name} size="sm" tone="clay" />
            <div className="min-w-0">
              <p className="text-xs font-semibold truncate">{user.display_name}</p>
              <p className="text-[11px] text-[#A89E92] truncate">@{user.username}</p>
            </div>
          </Link>
          <button
            onClick={async () => {
              await logout();
              router.push("/");
            }}
            className="w-full text-left px-3 py-2 rounded-lg text-xs font-semibold text-[#D4CBC0] hover:text-white hover:bg-white/5 flex items-center gap-2 cursor-pointer"
          >
            <LogOut className="w-3.5 h-3.5" />
            Sign out
          </button>
        </div>
      </aside>

      {/* Mobile Studio Header */}
      <div className="md:hidden bg-[#1C1713] text-[#FAF6EE]">
        <div className="px-4 h-14 flex items-center justify-between">
          <Link href="/feed" className="font-display text-xl font-bold">
            Tibeb Studio
          </Link>
          <div className="flex items-center gap-2">
            {user.is_admin && (
              <Link
                href="/admin"
                className="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[#252E5B] text-white text-xs font-bold"
              >
                <Shield className="w-3.5 h-3.5" />
                Admin
              </Link>
            )}
            {hasRole("writer") && (
              <Link href="/studio/editor" className="btn-clay !min-h-[36px] !px-3 !text-xs">
                New post
              </Link>
            )}
            <Link href="/feed" className="text-xs text-[#E39A76] font-semibold px-1.5">
              Feed
            </Link>
            <button
              type="button"
              onClick={async () => {
                await logout();
                router.push("/login");
              }}
              className="p-1.5 rounded-lg text-[#D4CBC0] hover:text-white cursor-pointer"
              aria-label="Sign out"
              title="Sign out"
            >
              <LogOut className="w-4 h-4" />
            </button>
          </div>
        </div>
        <div className="flex items-center gap-2 overflow-x-auto px-4 pb-3">
          {sidebarLinks.map((item) => (
            <button
              key={item.id}
              onClick={() => setSection(item.id)}
              className={`px-3.5 py-1.5 rounded-full text-xs font-semibold shrink-0 ${
                section === item.id
                  ? "bg-[#B55029] text-white"
                  : "bg-white/10 text-[#D4CBC0]"
              }`}
            >
              {item.label}
            </button>
          ))}
          <Link
            href="/studio/templates"
            className="px-3.5 py-1.5 rounded-full text-xs font-semibold shrink-0 bg-white/10 text-[#D4CBC0]"
          >
            PDF templates
          </Link>
        </div>
        <TibebBorderBand height={7} />
      </div>

      {/* Main Studio Content */}
      <main className="flex-1 p-5 sm:p-8 lg:p-10 max-w-6xl w-full">
        {/* OVERVIEW & POSTS WITH ONE-CLICK PAYWALL TOGGLE */}
        {(section === "overview" || section === "posts") && (
          <>
            <div className="flex flex-wrap items-center justify-between gap-4 mb-7">
              <div>
                <h1 className="font-display text-3xl sm:text-4xl font-bold">
                  {section === "overview" ? "Overview" : "Your posts & paywalls"}
                </h1>
                <p className="text-xs text-[#5C5349] mt-1">
                  Active roles:{" "}
                  <strong className="capitalize">{user.roles.join(" · ")}</strong>
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-2.5">
                <Link href="/studio/templates" className="btn-outline !min-h-[42px] text-sm">
                  PDF templates
                </Link>
                {hasRole("writer") ? (
                  <Link href="/studio/editor" className="btn-clay !min-h-[42px] text-sm">
                    <Plus className="w-4 h-4" />
                    New post
                  </Link>
                ) : (
                  <button
                    onClick={() => setSection("settings")}
                    className="btn-clay !min-h-[42px] text-sm"
                  >
                    Enable Writer role
                  </button>
                )}
              </div>
            </div>

            {section === "overview" && (
              <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-7">
                {[
                  {
                    label: "Readers / Views",
                    value: stats.readers.toLocaleString(),
                    sub: `${stats.followers} followers`,
                  },
                  {
                    label: "Gross ARR",
                    value: formatUSD(earnings?.summary.arr_cents || 0, false),
                    sub: `${earnings?.summary.paid_subscribers || 0} paid · ${earnings?.summary.free_subscribers || 0} free subs`,
                  },
                  {
                    label: "PDF Downloads",
                    value: stats.pdf_downloads.toLocaleString(),
                    sub: `${stats.templates_count} custom templates`,
                  },
                  {
                    label: "Pending Payout",
                    value: formatUSD(earnings?.summary.pending_payout_cents || 0),
                    sub: `Net ${formatUSD(earnings?.summary.lifetime_net_cents || 0)} lifetime`,
                  },
                ].map((k) => (
                  <div key={k.label} className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349] mb-1.5">{k.label}</p>
                    <p className="font-display text-2xl sm:text-3xl font-bold text-[#1E1914]">
                      {k.value}
                    </p>
                    <p className="text-[11px] text-[#7A7065] mt-1">{k.sub}</p>
                  </div>
                ))}
              </div>
            )}

            <div className="tibeb-card p-6">
              <div className="flex flex-wrap items-center justify-between gap-2 mb-4">
                <div>
                  <h2 className="font-display text-xl font-bold">
                    {section === "overview" ? "Recent posts" : "All posts"}
                  </h2>
                  <p className="text-xs text-[#5C5349] mt-0.5">
                    Toggle any essay behind your paid paywall or pull it down to free at any time.
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => setSection("analytics")}
                  className="text-xs font-semibold text-[#B55029] hover:underline cursor-pointer"
                >
                  View full Substack-style analytics →
                </button>
              </div>
              {posts.length === 0 ? (
                <p className="text-sm text-[#5C5349] py-4">
                  You haven&apos;t written any posts yet.{" "}
                  {hasRole("writer") && (
                    <Link href="/studio/editor" className="text-[#B55029] font-semibold underline">
                      Start your first essay →
                    </Link>
                  )}
                </p>
              ) : (
                <div className="divide-y divide-[#1E1914]/15">
                  {posts.map((p) => {
                    const isPaid = p.audience === "paid";
                    return (
                      <div
                        key={p.id}
                        className="py-4 flex flex-wrap items-center justify-between gap-3"
                      >
                        <div className="min-w-0 flex-1">
                          <div className="flex flex-wrap items-center gap-2">
                            <Link
                              href={
                                p.status === "published"
                                  ? `/articles/${p.slug}`
                                  : `/studio/editor?id=${p.id}`
                              }
                              className="font-semibold text-[#1E1914] hover:text-[#B55029]"
                            >
                              {p.title}
                            </Link>
                            {p.is_featured && (
                              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-[#B55029]/12 text-[#B55029] text-[10px] font-bold">
                                <Star className="w-3 h-3 fill-current" />
                                Staff Pick
                              </span>
                            )}
                            <span
                              className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold uppercase ${
                                isPaid
                                  ? "bg-[#252E5B] text-[#FAF6EE]"
                                  : "bg-[#EFE7D6] text-[#5C5349]"
                              }`}
                            >
                              {isPaid && <Lock className="w-2.5 h-2.5" />}
                              {p.audience}
                            </span>
                          </div>
                          <p className="text-xs text-[#5C5349] mt-1 capitalize">
                            {p.status} · {p.views_count} views · {p.reactions_count} reactions ·{" "}
                            {p.pdf_downloads_count} PDF downloads
                          </p>
                        </div>

                        <div className="flex flex-wrap items-center gap-2.5">
                          <button
                            type="button"
                            disabled={togglingPaywallId === p.id}
                            onClick={() => handleTogglePaywall(p.id, p.audience)}
                            className={`inline-flex items-center gap-1.5 min-h-[38px] px-3 rounded-xl border text-xs font-semibold cursor-pointer transition ${
                              isPaid
                                ? "bg-[#FBF8F1] text-[#1E1914] border-[#252E5B]/40 hover:bg-[#EFE7D6]"
                                : "bg-[#252E5B] text-[#FAF6EE] border-[#252E5B] hover:bg-[#1E254B]"
                            }`}
                          >
                            {isPaid ? (
                              <>
                                <Unlock className="w-3.5 h-3.5" />
                                Pull down paywall
                              </>
                            ) : (
                              <>
                                <Lock className="w-3.5 h-3.5" />
                                Put behind paywall
                              </>
                            )}
                          </button>

                          <Link
                            href={`/studio/editor?id=${p.id}`}
                            className="text-sm font-semibold text-[#B55029] underline underline-offset-4 px-1"
                          >
                            Edit
                          </Link>
                          <button
                            onClick={() => handleDeletePost(p.id)}
                            className="text-[#5C5349] hover:text-red-700 p-1.5 cursor-pointer"
                            aria-label="Delete post"
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          </>
        )}

        {/* SUBSTACK-STYLE WRITER ANALYTICS TAB */}
        {section === "analytics" && (
          <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h1 className="font-display text-3xl sm:text-4xl font-bold">Writer Analytics</h1>
                <p className="text-xs text-[#5C5349] mt-1">
                  Substack-inspired growth funnel, post conversions, and subscriber directory.
                </p>
              </div>
              <button
                type="button"
                onClick={() => setSection("earnings")}
                className="btn-outline !min-h-[40px] text-sm"
              >
                <DollarSign className="w-4 h-4 text-[#B55029]" />
                Earnings &amp; Plans
              </button>
            </div>

            {analytics && (
              <>
                {/* Subscriber Funnel KPIs */}
                <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Total Subscribers</p>
                    <p className="font-display text-3xl font-bold mt-1">
                      {analytics.funnel.total_subscribers}
                    </p>
                    <p className="text-[11px] text-[#7A7065] mt-1">
                      {analytics.funnel.paid_subscribers} paid · {analytics.funnel.free_subscribers} free
                    </p>
                  </div>
                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Free → Paid Conversion</p>
                    <p className="font-display text-3xl font-bold text-[#B55029] mt-1">
                      {analytics.funnel.conversion_rate}%
                    </p>
                    <p className="text-[11px] text-[#7A7065] mt-1">
                      {analytics.funnel.founding_subscribers} founding · {analytics.funnel.canceled_subscribers} churned
                    </p>
                  </div>
                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Total Views</p>
                    <p className="font-display text-3xl font-bold mt-1">
                      {analytics.funnel.total_views.toLocaleString()}
                    </p>
                    <p className="text-[11px] text-[#7A7065] mt-1">
                      {analytics.funnel.avg_engagement_rate}% engagement rate
                    </p>
                  </div>
                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">PDF Editions Downloaded</p>
                    <p className="font-display text-3xl font-bold mt-1">
                      {analytics.funnel.total_pdf_downloads.toLocaleString()}
                    </p>
                    <p className="text-[11px] text-[#7A7065] mt-1">
                      {analytics.funnel.total_reactions} total reactions
                    </p>
                  </div>
                </div>

                {/* Interactive Growth & Revenue Chart */}
                <AnalyticsChart
                  title="Publication Growth"
                  subtitle="Daily views, subscriber growth, revenue, and PDF newsletter downloads"
                  data={analytics.series}
                  days={analyticsDays}
                  onDaysChange={(d) => {
                    setAnalyticsDays(d);
                    loadAnalytics(d);
                  }}
                  metrics={[
                    { key: "views", label: "Views", color: "#B55029" },
                    { key: "new_subs", label: "New Subs", color: "#252E5B" },
                    {
                      key: "revenue_cents",
                      label: "Revenue",
                      color: "#1B6B4F",
                      format: (v) => formatUSD(v),
                    },
                    { key: "pdf_downloads", label: "PDF Prints", color: "#6D3354" },
                  ]}
                />

                {/* Post-by-Post Performance & Paywall Table */}
                <div className="tibeb-card p-6">
                  <h2 className="font-display text-xl font-bold mb-1">Post-by-Post Performance</h2>
                  <p className="text-xs text-[#5C5349] mb-4">
                    Track views, paid conversions, attributed revenue, and flip any post&apos;s paywall in one click.
                  </p>
                  <div className="overflow-x-auto">
                    <table className="w-full text-sm text-left min-w-[740px]">
                      <thead className="border-b border-[#1E1914]/15 text-[11px] uppercase tracking-wider text-[#5C5349]">
                        <tr>
                          <th className="py-2.5 pr-4">Post</th>
                          <th className="py-2.5 px-2">Paywall</th>
                          <th className="py-2.5 px-2 text-right">Views</th>
                          <th className="py-2.5 px-2 text-right">PDFs</th>
                          <th className="py-2.5 px-2 text-right">Free Subs</th>
                          <th className="py-2.5 px-2 text-right">Paid Conv.</th>
                          <th className="py-2.5 pl-2 text-right">Revenue</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-[#1E1914]/10">
                        {analytics.posts.map((p) => (
                          <tr key={p.id} className="hover:bg-[#F6F0E4]/60">
                            <td className="py-3 pr-4">
                              <Link
                                href={p.status === "published" ? `/articles/${p.slug}` : `/studio/editor?id=${p.id}`}
                                className="font-semibold text-[#1E1914] hover:text-[#B55029]"
                              >
                                {p.title}
                              </Link>
                              <p className="text-[11px] text-[#7A7065] capitalize">
                                {p.status} · {p.engagement_rate}% engagement
                              </p>
                            </td>
                            <td className="py-3 px-2">
                              <button
                                type="button"
                                disabled={togglingPaywallId === p.id}
                                onClick={() => handleTogglePaywall(p.id, p.audience)}
                                className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition ${
                                  p.audience === "paid"
                                    ? "bg-[#252E5B] text-white"
                                    : "bg-[#EFE7D6] text-[#1E1914] hover:bg-[#E4D9C2]"
                                }`}
                                title="Click to toggle paywall up/down"
                              >
                                {p.audience === "paid" ? (
                                  <>
                                    <Lock className="w-3 h-3" /> Paid
                                  </>
                                ) : (
                                  <>
                                    <Unlock className="w-3 h-3" /> Free
                                  </>
                                )}
                              </button>
                            </td>
                            <td className="py-3 px-2 text-right font-medium">
                              {p.views_count.toLocaleString()}
                            </td>
                            <td className="py-3 px-2 text-right">{p.pdf_downloads_count}</td>
                            <td className="py-3 px-2 text-right">{p.free_signups}</td>
                            <td className="py-3 px-2 text-right font-semibold text-[#252E5B]">
                              {p.paid_conversions}
                            </td>
                            <td className="py-3 pl-2 text-right font-bold text-emerald-800">
                              {formatUSD(p.revenue_cents)}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                </div>

                {/* Subscribers Directory */}
                <div className="tibeb-card p-6">
                  <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
                    <h2 className="font-display text-xl font-bold">
                      Subscribers ({filteredSubscribers.length})
                    </h2>
                    <div className="flex flex-wrap gap-1.5">
                      {(["all", "paid", "founding", "free", "canceled"] as const).map((f) => (
                        <button
                          key={f}
                          type="button"
                          onClick={() => setSubFilter(f)}
                          className={`px-3 py-1 rounded-full text-xs font-semibold capitalize cursor-pointer ${
                            subFilter === f
                              ? "bg-[#1E1914] text-[#FAF6EE]"
                              : "bg-[#EFE7D6] text-[#5C5349]"
                          }`}
                        >
                          {f}
                        </button>
                      ))}
                    </div>
                  </div>
                  {filteredSubscribers.length === 0 ? (
                    <p className="text-sm text-[#5C5349] py-4">No subscribers match this filter yet.</p>
                  ) : (
                    <div className="divide-y divide-[#1E1914]/12">
                      {filteredSubscribers.map((s) => (
                        <div
                          key={s.id}
                          className="py-3 flex flex-wrap items-center justify-between gap-3"
                        >
                          <div className="flex items-center gap-3 min-w-0">
                            <UserAvatar name={s.user.display_name} size="sm" tone="indigo" />
                            <div className="min-w-0">
                              <p className="text-sm font-semibold truncate">
                                {s.user.display_name}{" "}
                                <span className="font-normal text-[#5C5349]">@{s.user.username}</span>
                              </p>
                              <p className="text-xs text-[#7A7065] truncate">
                                Joined {new Date(s.started_at).toLocaleDateString()}
                                {s.source_article_title && ` · via "${s.source_article_title}"`}
                              </p>
                            </div>
                          </div>
                          <div className="flex items-center gap-3">
                            <span
                              className={`text-[11px] font-bold uppercase px-2.5 py-0.5 rounded-full ${
                                s.status === "canceled"
                                  ? "bg-red-100 text-red-800"
                                  : s.tier === "founding"
                                  ? "bg-[#6D3354] text-white"
                                  : s.tier !== "free"
                                  ? "bg-[#252E5B] text-white"
                                  : "bg-[#EFE7D6] text-[#5C5349]"
                              }`}
                            >
                              {s.status === "canceled" ? "Canceled" : s.tier}
                            </span>
                            <span className="text-sm font-bold text-[#1E1914] min-w-[68px] text-right">
                              {formatUSD(s.ltv_cents)}
                            </span>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </>
            )}
          </div>
        )}

        {/* SUBSTACK-STYLE EARNINGS & PAID SUBSCRIPTION PLANS TAB */}
        {section === "earnings" && (
          <div className="space-y-6">
            <div>
              <h1 className="font-display text-3xl sm:text-4xl font-bold">
                Earnings &amp; Paid Subscriptions
              </h1>
              <p className="text-xs text-[#5C5349] mt-1">
                Substack-style recurring revenue model: you keep 90% net after Tibeb&apos;s 10% platform fee.
              </p>
            </div>

            {earnings && (
              <>
                <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
                  <div className="tibeb-card p-5 bg-[#1C1713] text-[#FAF6EE]">
                    <p className="text-xs font-semibold text-[#D4CBC0]">
                      Gross Annualized Revenue (ARR)
                    </p>
                    <p className="font-display text-3xl font-bold text-[#E39A76] mt-1">
                      {formatUSD(earnings.summary.arr_cents, false)}
                    </p>
                    <p className="text-[11px] text-[#A89E92] mt-1">
                      {earnings.summary.paid_subscribers} active paid subscribers
                    </p>
                  </div>
                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">
                      Monthly Recurring (MRR)
                    </p>
                    <p className="font-display text-3xl font-bold mt-1">
                      {formatUSD(earnings.summary.mrr_cents)}
                    </p>
                    <p className="text-[11px] text-[#7A7065] mt-1">Normalized monthly run-rate</p>
                  </div>
                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Lifetime Net Earnings</p>
                    <p className="font-display text-3xl font-bold text-emerald-800 mt-1">
                      {formatUSD(earnings.summary.lifetime_net_cents)}
                    </p>
                    <p className="text-[11px] text-[#7A7065] mt-1">
                      Gross {formatUSD(earnings.summary.lifetime_gross_cents)} −{" "}
                      {formatUSD(earnings.summary.lifetime_fee_cents)} fee (10%)
                    </p>
                  </div>
                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Pending Payout Balance</p>
                    <p className="font-display text-3xl font-bold text-[#B55029] mt-1">
                      {formatUSD(earnings.summary.pending_payout_cents)}
                    </p>
                    <p className="text-[11px] text-[#7A7065] mt-1">
                      {formatUSD(earnings.summary.paid_out_cents)} already paid out
                    </p>
                  </div>
                </div>

                {/* Paid Subscription Tier Config Form */}
                <form onSubmit={handleSavePlan} className="tibeb-card p-6 space-y-4">
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <div>
                      <h2 className="font-display text-xl font-bold">
                        Subscription Tiers &amp; Pricing
                      </h2>
                      <p className="text-xs text-[#5C5349]">
                        Shown on your public profile and paywall cards when you put essays behind the paywall.
                      </p>
                    </div>
                    <label className="inline-flex items-center gap-2.5 text-sm font-semibold cursor-pointer">
                      <input
                        type="checkbox"
                        checked={planEnabled}
                        onChange={(e) => setPlanEnabled(e.target.checked)}
                        className="w-4 h-4 accent-[#B55029]"
                      />
                      Paid subscriptions enabled
                    </label>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                    <div>
                      <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-1">
                        Monthly ($ / mo)
                      </label>
                      <input
                        type="number"
                        min={1}
                        value={monthlyDollars}
                        onChange={(e) => setMonthlyDollars(e.target.value)}
                        className="tibeb-input"
                      />
                    </div>
                    <div>
                      <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-1">
                        Annual ($ / yr)
                      </label>
                      <input
                        type="number"
                        min={5}
                        value={annualDollars}
                        onChange={(e) => setAnnualDollars(e.target.value)}
                        className="tibeb-input"
                      />
                    </div>
                    <div>
                      <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-1">
                        Founding Member ($ / yr)
                      </label>
                      <input
                        type="number"
                        min={10}
                        value={foundingDollars}
                        onChange={(e) => setFoundingDollars(e.target.value)}
                        className="tibeb-input"
                      />
                    </div>
                  </div>

                  <div>
                    <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-1">
                      Publication pitch / tagline
                    </label>
                    <input
                      value={planTagline}
                      onChange={(e) => setPlanTagline(e.target.value)}
                      placeholder="Weekly essays on craft, slow work, and custom PDF editions…"
                      className="tibeb-input"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-1">
                      Paid subscriber benefits
                    </label>
                    <textarea
                      rows={2}
                      value={planBenefits}
                      onChange={(e) => setPlanBenefits(e.target.value)}
                      placeholder="Full archive access, subscriber-only essays, circle discussions, and print-ready PDFs."
                      className="tibeb-input !min-h-[72px]"
                    />
                  </div>

                  {planMsg && <p className="text-sm font-semibold text-emerald-800">{planMsg}</p>}
                  <button type="submit" className="btn-clay">
                    Save subscription plan
                  </button>
                </form>

                {/* Automated Payout Destination Setup */}
                <form onSubmit={handleSavePayoutAccount} className="tibeb-card p-6 space-y-4">
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <div>
                      <h2 className="font-display text-xl font-bold">
                        Automated Payout Account
                      </h2>
                      <p className="text-xs text-[#5C5349]">
                        Your net share ({Math.max(0, 100 - (earnings.summary.platform_fee_percent || 10))}%) is disbursed automatically ({earnings.summary.payout_cadence || "instant"} cadence · min{" "}
                        {formatUSD(earnings.summary.min_payout_cents || 500, false)}).
                      </p>
                    </div>
                    <label className="inline-flex items-center gap-2 text-sm font-semibold cursor-pointer">
                      <input
                        type="checkbox"
                        checked={payoutAutoOn}
                        onChange={(e) => setPayoutAutoOn(e.target.checked)}
                        className="w-4 h-4 accent-[#B55029]"
                      />
                      Auto-payouts active
                    </label>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
                    <div>
                      <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                        Payout Rail
                      </label>
                      <select
                        value={payoutMethod}
                        onChange={(e) => setPayoutMethod(e.target.value)}
                        className="tibeb-input !min-h-[42px] !text-sm"
                      >
                        <option value="sandbox">Instant Auto-Payout (Demo)</option>
                        <option value="stripe_connect">Stripe Connect Account</option>
                        <option value="chapa_bank">Ethiopian Bank (Chapa Transfer)</option>
                        <option value="telebirr">Telebirr Mobile Wallet</option>
                        <option value="paypal">PayPal Payouts Email</option>
                        <option value="flutterwave_bank">Flutterwave Bank / M-Pesa</option>
                        <option value="paystack_bank">Paystack Transfer Recipient</option>
                        <option value="bank_wire">Direct Bank Account</option>
                      </select>
                    </div>
                    <div>
                      <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                        Account Holder Name
                      </label>
                      <input
                        value={payoutHolder}
                        onChange={(e) => setPayoutHolder(e.target.value)}
                        className="tibeb-input !min-h-[42px] !text-sm"
                      />
                    </div>
                    <div>
                      <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                        Payout Currency
                      </label>
                      <select
                        value={payoutCurrency}
                        onChange={(e) => setPayoutCurrency(e.target.value)}
                        className="tibeb-input !min-h-[42px] !text-sm font-mono"
                      >
                        <option value="USD">USD</option>
                        <option value="ETB">ETB</option>
                        <option value="EUR">EUR</option>
                        <option value="GBP">GBP</option>
                        <option value="KES">KES</option>
                        <option value="NGN">NGN</option>
                      </select>
                    </div>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
                    <div>
                      <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                        Connect / Subaccount / PayPal ID
                      </label>
                      <input
                        value={payoutAccountId}
                        onChange={(e) => setPayoutAccountId(e.target.value)}
                        placeholder="acct_... / subacct / you@paypal.com"
                        className="tibeb-input !min-h-[42px] !text-xs font-mono"
                      />
                    </div>
                    <div>
                      <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                        Bank Name / Code
                      </label>
                      <div className="grid grid-cols-2 gap-2">
                        <input
                          value={payoutBankName}
                          onChange={(e) => setPayoutBankName(e.target.value)}
                          placeholder="e.g. CBE"
                          className="tibeb-input !min-h-[42px] !text-xs"
                        />
                        <input
                          value={payoutBankCode}
                          onChange={(e) => setPayoutBankCode(e.target.value)}
                          placeholder="Code"
                          className="tibeb-input !min-h-[42px] !text-xs font-mono"
                        />
                      </div>
                    </div>
                    <div>
                      <label className="block text-xs font-bold uppercase text-[#5C5349] mb-1">
                        Account / Telebirr Number
                      </label>
                      <input
                        type="password"
                        value={payoutAcctNum}
                        onChange={(e) => setPayoutAcctNum(e.target.value)}
                        placeholder={
                          earnings.payout_account?.account_number_masked
                            ? `Saved: ${earnings.payout_account.account_number_masked}`
                            : "Enter account or phone number"
                        }
                        className="tibeb-input !min-h-[42px] !text-xs font-mono"
                      />
                    </div>
                  </div>

                  {payoutMsg && <p className="text-sm font-semibold text-emerald-800">{payoutMsg}</p>}
                  <button type="submit" className="btn-ink !min-h-[42px] text-sm">
                    Save payout account
                  </button>
                </form>

                {/* Transactions & Payouts Ledgers */}
                <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
                  <div className="lg:col-span-8 tibeb-card p-6">
                    <h2 className="font-display text-xl font-bold mb-4">Recent Payments</h2>
                    {earnings.transactions.length === 0 ? (
                      <p className="text-sm text-[#5C5349]">No paid transactions yet.</p>
                    ) : (
                      <div className="overflow-x-auto">
                        <table className="w-full text-sm text-left min-w-[540px]">
                          <thead className="border-b border-[#1E1914]/15 text-[11px] uppercase tracking-wider text-[#5C5349]">
                            <tr>
                              <th className="py-2 pr-3">Subscriber</th>
                              <th className="py-2 px-2">Tier &amp; Method</th>
                              <th className="py-2 px-2 text-right">Gross</th>
                              <th className="py-2 px-2 text-right">
                                Fee ({earnings.summary.platform_fee_percent}%)
                              </th>
                              <th className="py-2 pl-2 text-right">Your Net</th>
                            </tr>
                          </thead>
                          <tbody className="divide-y divide-[#1E1914]/10">
                            {earnings.transactions.map((t) => (
                              <tr key={t.id}>
                                <td className="py-2.5 pr-3">
                                  <p className="font-semibold text-[#1E1914]">
                                    {t.subscriber.display_name}
                                  </p>
                                  <p className="text-[11px] text-[#7A7065]">
                                    {new Date(t.created_at).toLocaleDateString()}
                                    {t.article_title && ` · ${t.article_title}`}
                                  </p>
                                </td>
                                <td className="py-2.5 px-2">
                                  <span className="capitalize font-medium block">{t.tier}</span>
                                  <span className="text-[10px] font-mono text-[#7A7065]">
                                    {t.gateway_name || t.gateway_code || "sandbox"}
                                  </span>
                                </td>
                                <td className="py-2.5 px-2 text-right">
                                  {formatUSD(t.gross_cents)}
                                </td>
                                <td className="py-2.5 px-2 text-right text-[#7A7065]">
                                  −{formatUSD(t.platform_fee_cents)}
                                </td>
                                <td className="py-2.5 pl-2 text-right font-bold text-emerald-800">
                                  {formatUSD(t.writer_net_cents)}
                                </td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                    )}
                  </div>

                  <div className="lg:col-span-4 tibeb-card p-6">
                    <h2 className="font-display text-xl font-bold mb-4">Automated Payouts</h2>
                    {earnings.payouts.length === 0 ? (
                      <p className="text-sm text-[#5C5349]">
                        No payouts settled yet. Automatic payouts run once your cleared balance meets the minimum threshold.
                      </p>
                    ) : (
                      <div className="divide-y divide-[#1E1914]/12">
                        {earnings.payouts.map((p) => (
                          <div key={p.id} className="py-3 flex items-center justify-between gap-2">
                            <div className="min-w-0">
                              <p className="text-sm font-semibold truncate">
                                {p.period_label || "Auto Payout"}
                              </p>
                              <p className="text-[11px] text-[#7A7065] truncate">
                                {new Date(p.paid_at || p.created_at).toLocaleDateString()}
                                {p.destination_summary && ` · ${p.destination_summary}`}
                              </p>
                              {p.provider_transfer_id && (
                                <p className="text-[10px] font-mono text-[#7A7065] truncate">
                                  {p.provider_transfer_id}
                                </p>
                              )}
                            </div>
                            <div className="text-right shrink-0">
                              <p className="font-bold text-emerald-800">
                                {formatUSD(p.amount_cents)}
                              </p>
                              <span
                                className={`text-[10px] font-bold uppercase px-2 py-0.5 rounded-full ${
                                  p.status === "paid"
                                    ? "bg-emerald-100 text-emerald-800"
                                    : p.status === "failed"
                                    ? "bg-red-100 text-red-800"
                                    : "bg-amber-100 text-amber-900"
                                }`}
                              >
                                {p.mode || "auto"} · {p.status}
                              </span>
                            </div>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                </div>
              </>
            )}
          </div>
        )}

        {/* Curated Collections Manager (for Curators) */}
        {section === "curated" && (
          <div className="space-y-6">
            <h1 className="font-display text-3xl font-bold">Curated Editions</h1>
            {!hasRole("curator") ? (
              <div className="tibeb-card p-6">
                <p className="text-sm text-[#5C5349] mb-4">
                  Enable the <strong>Curator</strong> role in Settings to curate public collections
                  and bundled editions.
                </p>
                <button onClick={() => setSection("settings")} className="btn-clay">
                  Go to Settings &amp; Roles
                </button>
              </div>
            ) : (
              <>
                <form onSubmit={handleCreateCollection} className="tibeb-card p-6 space-y-4">
                  <h2 className="font-display text-xl font-bold">Create a curated collection</h2>
                  <input
                    required
                    value={colTitle}
                    onChange={(e) => setColTitle(e.target.value)}
                    placeholder="Edition title (e.g. Autumn Craft Essays)"
                    className="tibeb-input"
                  />
                  <textarea
                    rows={2}
                    value={colDesc}
                    onChange={(e) => setColDesc(e.target.value)}
                    placeholder="Short curatorial introduction…"
                    className="tibeb-input !min-h-[72px]"
                  />
                  <div>
                    <p className="text-xs font-semibold text-[#5C5349] mb-2">
                      Pick essays to include:
                    </p>
                    <div className="space-y-1.5 max-h-48 overflow-y-auto">
                      {allArticles.map((a) => {
                        const checked = colArticleIds.includes(a.id);
                        return (
                          <label
                            key={a.id}
                            className="flex items-center gap-2.5 text-sm p-2 rounded-lg hover:bg-[#EFE7D6] cursor-pointer"
                          >
                            <input
                              type="checkbox"
                              checked={checked}
                              onChange={() =>
                                setColArticleIds((prev) =>
                                  checked ? prev.filter((x) => x !== a.id) : [...prev, a.id]
                                )
                              }
                              className="w-4 h-4 accent-[#B55029]"
                            />
                            <span className="font-medium">{a.title}</span>
                          </label>
                        );
                      })}
                    </div>
                  </div>
                  <button type="submit" className="btn-clay">
                    Publish collection
                  </button>
                </form>

                <div className="space-y-3">
                  {collections.map((c) => (
                    <div
                      key={c.id}
                      className="tibeb-card p-5 flex items-center justify-between gap-4"
                    >
                      <div>
                        <h3 className="font-display text-lg font-bold">{c.title}</h3>
                        <p className="text-xs text-[#5C5349]">
                          {c.items.length} essays · {c.description}
                        </p>
                      </div>
                      <button
                        onClick={async () => {
                          await apiFetch(`/collections/${c.id}`, { method: "DELETE" });
                          loadData();
                        }}
                        className="btn-outline !min-h-[38px] !px-3 text-red-700"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                  ))}
                </div>
              </>
            )}
          </div>
        )}

        {/* Settings, Multi-Role Toggle & Active Sessions */}
        {section === "settings" && (
          <div className="space-y-6">
            <h1 className="font-display text-3xl font-bold">Profile, Roles &amp; Sessions</h1>

            <form onSubmit={handleSaveProfileAndRoles} className="tibeb-card p-6 space-y-5">
              <div>
                <label className="block text-sm font-semibold mb-1.5">Display name</label>
                <input
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                  className="tibeb-input"
                />
              </div>

              <div>
                <label className="block text-sm font-semibold mb-1.5">Bio</label>
                <textarea
                  rows={3}
                  value={bio}
                  onChange={(e) => setBio(e.target.value)}
                  className="tibeb-input !min-h-[84px]"
                  placeholder="Tell readers what you write or curate…"
                />
              </div>

              <div>
                <label className="block text-sm font-semibold mb-2">
                  Your Roles (you can hold all three at once)
                </label>
                <div className="flex flex-wrap gap-2.5">
                  {(["reader", "writer", "curator"] as RoleName[]).map((r) => {
                    const active = selectedRoles.includes(r);
                    return (
                      <button
                        key={r}
                        type="button"
                        onClick={() => toggleRole(r)}
                        className={`min-h-[44px] px-5 rounded-xl border text-sm font-semibold capitalize cursor-pointer transition ${
                          active
                            ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                            : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/45"
                        }`}
                      >
                        {r} {r === "reader" ? "(always on)" : active ? "✓" : "+"}
                      </button>
                    );
                  })}
                </div>
              </div>

              {saveMsg && <p className="text-sm font-semibold text-emerald-800">{saveMsg}</p>}

              <div className="flex flex-wrap items-center gap-3">
                <button type="submit" className="btn-clay">
                  Save changes
                </button>
                <Link href="/onboarding" className="btn-outline">
                  Update reading topics
                </Link>
              </div>
            </form>

            {/* Active Sessions */}
            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-3">Active sessions</h2>
              <div className="divide-y divide-[#1E1914]/15">
                {sessions.map((s) => (
                  <div key={s.id} className="py-3 flex items-center justify-between gap-3">
                    <div className="flex items-center gap-3 min-w-0">
                      <Monitor className="w-4 h-4 text-[#5C5349] shrink-0" />
                      <div className="min-w-0">
                        <p className="text-sm font-medium truncate">
                          {s.user_agent || "Browser session"}
                        </p>
                        <p className="text-xs text-[#5C5349]">
                          IP: {s.ip_address || "local"} · Last active{" "}
                          {new Date(s.last_active_at).toLocaleString()}
                        </p>
                      </div>
                    </div>
                    <button
                      onClick={() => handleRevokeSession(s.id)}
                      className="text-xs font-semibold text-red-700 hover:underline shrink-0 cursor-pointer"
                    >
                      Revoke
                    </button>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}
      </main>
    </div>
  );
}
