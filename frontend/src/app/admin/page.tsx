"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  Activity,
  ArrowLeft,
  Ban,
  BookOpen,
  CheckCircle2,
  CreditCard,
  DollarSign,
  ExternalLink,
  Eye,
  FileText,
  History,
  LayoutDashboard,
  Lock,
  LogOut,
  MessageSquare,
  Pin,
  Plus,
  Search,
  Send,
  Shield,
  Star,
  Tag,
  Trash2,
  Unlock,
  Users,
  X,
} from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  AdminArticleRow,
  AdminAuditLogRow,
  AdminOverviewPayload,
  AdminUserRow,
  AdminWriterSummary,
  RoleName,
  SubscriptionTransactionRow,
  UserDTO,
  WriterAnalyticsPayload,
  WriterEarningsPayload,
} from "@/lib/types";
import { AdminPaymentsTab } from "@/components/AdminPaymentsTab";
import { AnalyticsChart, formatUSD } from "@/components/AnalyticsChart";
import { TibebBorderBand, UserAvatar } from "@/components/TibebBrand";

type AdminTab =
  | "overview"
  | "writers"
  | "payments"
  | "stories"
  | "users"
  | "community"
  | "pdf"
  | "topics_audit";

interface AdminCircleRow {
  id: string;
  slug: string;
  name: string;
  initials: string;
  accent_color: string;
  description: string;
  members_count: number;
  channels_count: number;
  threads_count: number;
  creator: UserDTO;
  created_at: string;
}

interface AdminThreadRow {
  id: string;
  title: string;
  body: string;
  circle_name: string;
  channel_name: string;
  is_pinned: boolean;
  is_locked: boolean;
  upvotes_count: number;
  replies_count: number;
  author: UserDTO;
  created_at: string;
}

interface AdminCommentRow {
  id: string;
  body: string;
  kind: string;
  upvotes_count: number;
  author: UserDTO;
  created_at: string;
}

interface AdminTemplateRow {
  id: string;
  name: string;
  slug: string;
  description: string;
  is_system_preset: boolean;
  is_public: boolean;
  usage_count: number;
  config_json: {
    page_size?: string;
    columns?: number;
    accent_color?: string;
  };
  owner?: UserDTO | null;
  created_at: string;
}

interface AdminExportRow {
  id: string;
  title: string;
  template_name: string;
  file_size_bytes: number;
  article_ids: string[];
  user: UserDTO;
  created_at: string;
}

interface AdminTopicRow {
  id: string;
  slug: string;
  name: string;
  description: string;
  articles_count: number;
  followers_count: number;
}

export default function AdminDashboardPage() {
  const router = useRouter();
  const { user, loading: authLoading, logout } = useAuth();

  const [tab, setTab] = useState<AdminTab>("overview");
  const [days, setDays] = useState(30);
  const [toast, setToast] = useState("");

  // Data state per tab
  const [overview, setOverview] = useState<AdminOverviewPayload | null>(null);
  const [writers, setWriters] = useState<AdminWriterSummary[]>([]);
  const [transactions, setTransactions] = useState<SubscriptionTransactionRow[]>([]);
  const [articles, setArticles] = useState<AdminArticleRow[]>([]);
  const [users, setUsers] = useState<AdminUserRow[]>([]);
  const [community, setCommunity] = useState<{
    circles: AdminCircleRow[];
    threads: AdminThreadRow[];
    comments: AdminCommentRow[];
  }>({ circles: [], threads: [], comments: [] });
  const [pdfData, setPdfData] = useState<{
    templates: AdminTemplateRow[];
    exports: AdminExportRow[];
  }>({ templates: [], exports: [] });
  const [topics, setTopics] = useState<AdminTopicRow[]>([]);
  const [auditLogs, setAuditLogs] = useState<AdminAuditLogRow[]>([]);

  // Filters
  const [storyQuery, setStoryQuery] = useState("");
  const [storyStatus, setStoryStatus] = useState("all");
  const [storyAudience, setStoryAudience] = useState("all");
  const [storyFeaturedOnly, setStoryFeaturedOnly] = useState(false);
  const [storySort, setStorySort] = useState("newest");

  const [userQuery, setUserQuery] = useState("");
  const [userRoleFilter, setUserRoleFilter] = useState("all");
  const [userStatusFilter, setUserStatusFilter] = useState("all");

  // New topic form
  const [newTopicName, setNewTopicName] = useState("");
  const [newTopicDesc, setNewTopicDesc] = useState("");

  // Writer drill-down modal
  const [inspectedWriter, setInspectedWriter] = useState<{
    writer: UserDTO;
    analytics: WriterAnalyticsPayload;
    earnings: WriterEarningsPayload;
  } | null>(null);
  const [inspectLoading, setInspectLoading] = useState(false);

  const notify = (msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(""), 3500);
  };

  useEffect(() => {
    if (!authLoading) {
      if (!user) router.replace("/login");
      else if (!user.is_admin) router.replace("/feed");
    }
  }, [authLoading, user, router]);

  const loadOverview = useCallback(
    (d: number) => {
      apiFetch<AdminOverviewPayload>(`/admin/overview?days=${d}`)
        .then(setOverview)
        .catch(() => {});
    },
    []
  );

  const loadWritersAndTxns = useCallback(() => {
    apiFetch<{ writers: AdminWriterSummary[] }>("/admin/writers")
      .then((r) => setWriters(r.writers || []))
      .catch(() => {});
    apiFetch<{ transactions: SubscriptionTransactionRow[] }>("/admin/transactions")
      .then((r) => setTransactions(r.transactions || []))
      .catch(() => {});
  }, []);

  const loadArticles = useCallback(() => {
    const qs = new URLSearchParams();
    if (storyStatus !== "all") qs.set("status", storyStatus);
    if (storyAudience !== "all") qs.set("audience", storyAudience);
    if (storyFeaturedOnly) qs.set("featured", "true");
    if (storyQuery.trim()) qs.set("q", storyQuery.trim());
    qs.set("sort", storySort);
    apiFetch<{ articles: AdminArticleRow[] }>(`/admin/articles?${qs.toString()}`)
      .then((r) => setArticles(r.articles || []))
      .catch(() => {});
  }, [storyStatus, storyAudience, storyFeaturedOnly, storyQuery, storySort]);

  const loadUsers = useCallback(() => {
    const qs = new URLSearchParams();
    if (userQuery.trim()) qs.set("q", userQuery.trim());
    if (userRoleFilter !== "all") qs.set("role", userRoleFilter);
    if (userStatusFilter !== "all") qs.set("status", userStatusFilter);
    apiFetch<{ users: AdminUserRow[] }>(`/admin/users?${qs.toString()}`)
      .then((r) => setUsers(r.users || []))
      .catch(() => {});
  }, [userQuery, userRoleFilter, userStatusFilter]);

  const loadCommunity = useCallback(() => {
    apiFetch<typeof community>("/admin/community")
      .then(setCommunity)
      .catch(() => {});
  }, []);

  const loadPDF = useCallback(() => {
    apiFetch<typeof pdfData>("/admin/pdf-analytics")
      .then(setPdfData)
      .catch(() => {});
  }, []);

  const loadTopicsAndAudit = useCallback(() => {
    apiFetch<{ topics: AdminTopicRow[] }>("/admin/topics")
      .then((r) => setTopics(r.topics || []))
      .catch(() => {});
    apiFetch<{ logs: AdminAuditLogRow[] }>("/admin/audit-logs")
      .then((r) => setAuditLogs(r.logs || []))
      .catch(() => {});
  }, []);

  useEffect(() => {
    if (!user?.is_admin) return;
    if (tab === "overview") loadOverview(days);
    if (tab === "writers") loadWritersAndTxns();
    if (tab === "stories") loadArticles();
    if (tab === "users") loadUsers();
    if (tab === "community") loadCommunity();
    if (tab === "pdf") loadPDF();
    if (tab === "topics_audit") loadTopicsAndAudit();
  }, [
    user,
    tab,
    days,
    loadOverview,
    loadWritersAndTxns,
    loadArticles,
    loadUsers,
    loadCommunity,
    loadPDF,
    loadTopicsAndAudit,
  ]);

  // Admin Actions
  const inspectWriter = async (writerId: string) => {
    setInspectLoading(true);
    try {
      const res = await apiFetch<{
        writer: UserDTO;
        analytics: WriterAnalyticsPayload;
        earnings: WriterEarningsPayload;
      }>(`/admin/writers/${writerId}/analytics?days=30`);
      setInspectedWriter(res);
    } finally {
      setInspectLoading(false);
    }
  };

  const handleSendPayout = async (w: AdminWriterSummary) => {
    if (w.pending_payout_cents <= 0) return;
    if (
      !confirm(
        `Mark payout of ${formatUSD(w.pending_payout_cents)} as sent to ${w.user.display_name} (@${w.user.username})?`
      )
    )
      return;
    await apiFetch(`/admin/writers/${w.user.id}/payout`, { method: "POST" });
    notify(`Payout marked sent to @${w.user.username}`);
    loadWritersAndTxns();
    loadOverview(days);
  };

  const handleUpdateArticle = async (
    artId: string,
    patch: { is_featured?: boolean; status?: string; audience?: string },
    msg: string
  ) => {
    await apiFetch(`/admin/articles/${artId}`, {
      method: "PATCH",
      body: JSON.stringify(patch),
    });
    notify(msg);
    loadArticles();
    if (tab === "overview") loadOverview(days);
  };

  const handleDeleteArticle = async (artId: string, title: string) => {
    if (!confirm(`Permanently delete "${title}"?`)) return;
    await apiFetch(`/admin/articles/${artId}`, { method: "DELETE" });
    notify("Article deleted");
    loadArticles();
  };

  const handleToggleUserRole = async (u: AdminUserRow, role: "reader" | "writer" | "curator") => {
    const baseRoles: RoleName[] = u.roles.filter((r) => r !== "admin");
    const next = baseRoles.includes(role)
      ? baseRoles.filter((r) => r !== role)
      : [...baseRoles, role];
    await apiFetch(`/admin/users/${u.id}/roles`, {
      method: "PATCH",
      body: JSON.stringify({ roles: next }),
    });
    notify(`Updated roles for @${u.username}`);
    loadUsers();
  };

  const handleUserStatus = async (
    u: AdminUserRow,
    patch: { is_suspended?: boolean; suspended_reason?: string; verify_email?: boolean; revoke_sessions?: boolean },
    msg: string
  ) => {
    await apiFetch(`/admin/users/${u.id}/status`, {
      method: "PATCH",
      body: JSON.stringify(patch),
    });
    notify(msg);
    loadUsers();
  };

  const handleThreadMod = async (id: string, patch: { is_pinned?: boolean; is_locked?: boolean }) => {
    await apiFetch(`/admin/threads/${id}`, {
      method: "PATCH",
      body: JSON.stringify(patch),
    });
    notify("Thread updated");
    loadCommunity();
  };

  const handleDeleteThread = async (id: string) => {
    if (!confirm("Delete this discussion thread?")) return;
    await apiFetch(`/admin/threads/${id}`, { method: "DELETE" });
    notify("Thread removed");
    loadCommunity();
  };

  const handleDeleteComment = async (id: string) => {
    if (!confirm("Remove this comment?")) return;
    await apiFetch(`/admin/comments/${id}`, { method: "DELETE" });
    notify("Comment removed");
    loadCommunity();
  };

  const handleToggleTemplatePublic = async (t: AdminTemplateRow) => {
    await apiFetch(`/admin/pdf-templates/${t.id}`, {
      method: "PATCH",
      body: JSON.stringify({ is_public: !t.is_public }),
    });
    notify(`Updated visibility for "${t.name}"`);
    loadPDF();
  };

  const handleDeleteTemplate = async (t: AdminTemplateRow) => {
    if (!confirm(`Delete custom template "${t.name}"?`)) return;
    await apiFetch(`/admin/pdf-templates/${t.id}`, { method: "DELETE" });
    notify("Template removed");
    loadPDF();
  };

  const handleCreateTopic = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newTopicName.trim()) return;
    await apiFetch("/admin/topics", {
      method: "POST",
      body: JSON.stringify({ name: newTopicName.trim(), description: newTopicDesc.trim() }),
    });
    setNewTopicName("");
    setNewTopicDesc("");
    notify("Topic created");
    loadTopicsAndAudit();
  };

  const handleDeleteTopic = async (t: AdminTopicRow) => {
    if (!confirm(`Delete topic "${t.name}"?`)) return;
    await apiFetch(`/admin/topics/${t.id}`, { method: "DELETE" });
    notify("Topic deleted");
    loadTopicsAndAudit();
  };

  if (authLoading || !user || !user.is_admin) {
    return <div className="min-h-dvh bg-[#F6F0E4]" />;
  }

  const navTabs: { id: AdminTab; label: string; icon: React.ComponentType<{ className?: string }> }[] = [
    { id: "overview", label: "Overview & KPIs", icon: LayoutDashboard },
    { id: "writers", label: "Writers & Earnings", icon: DollarSign },
    { id: "payments", label: "Payment Gateways", icon: CreditCard },
    { id: "stories", label: "Stories & Boost", icon: BookOpen },
    { id: "users", label: "Users & Access", icon: Users },
    { id: "community", label: "Circles & Moderation", icon: MessageSquare },
    { id: "pdf", label: "PDF Press", icon: FileText },
    { id: "topics_audit", label: "Topics & Audit Log", icon: History },
  ];

  const kpis = overview?.kpis;

  return (
    <div className="min-h-dvh bg-[#F6F0E4] flex flex-col md:flex-row">
      {/* Desktop Dark Espresso Admin Sidebar */}
      <aside className="hidden md:flex w-68 bg-[#1C1713] text-[#FAF6EE] flex-col p-6 shrink-0">
        <div className="mb-7">
          <div className="flex items-center gap-2 text-[#E39A76] text-[11px] font-bold uppercase tracking-[0.16em] mb-1">
            <Shield className="w-3.5 h-3.5" />
            Platform Admin
          </div>
          <Link href="/admin" className="font-display text-2xl font-bold tracking-tight block">
            Tibeb Command
          </Link>
        </div>

        <nav className="space-y-1.5 flex-1">
          {navTabs.map((item) => {
            const Icon = item.icon;
            const active = tab === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setTab(item.id)}
                className={`w-full text-left px-3.5 py-2.5 rounded-xl text-sm font-medium flex items-center gap-3 transition cursor-pointer ${
                  active
                    ? "bg-[#B55029] text-white font-semibold"
                    : "text-[#D4CBC0] hover:text-white hover:bg-white/8"
                }`}
              >
                <Icon className="w-4 h-4 shrink-0" />
                {item.label}
              </button>
            );
          })}
        </nav>

        <div className="pt-4 border-t border-white/10 space-y-2">
          <Link
            href="/feed"
            className="w-full px-3 py-2 rounded-lg text-xs font-semibold text-[#E39A76] hover:bg-white/5 flex items-center gap-2"
          >
            <ArrowLeft className="w-3.5 h-3.5" />
            Back to Feed
          </Link>
          <Link
            href="/studio"
            className="w-full px-3 py-2 rounded-lg text-xs font-semibold text-[#D4CBC0] hover:text-white hover:bg-white/5 flex items-center gap-2"
          >
            <Activity className="w-3.5 h-3.5" />
            My Writer Studio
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

      {/* Mobile Admin Header + Scrollable Tabs */}
      <div className="md:hidden bg-[#1C1713] text-[#FAF6EE]">
        <div className="px-4 h-14 flex items-center justify-between">
          <span className="inline-flex items-center gap-2 font-display text-lg font-bold">
            <Shield className="w-4 h-4 text-[#E39A76]" />
            Tibeb Admin
          </span>
          <div className="flex items-center gap-3 text-xs font-semibold">
            <Link href="/studio" className="text-[#D4CBC0]">
              Studio
            </Link>
            <Link href="/feed" className="text-[#E39A76]">
              Feed
            </Link>
            <button
              type="button"
              onClick={async () => {
                await logout();
                router.push("/login");
              }}
              className="inline-flex items-center gap-1 text-red-300 hover:text-white cursor-pointer"
              aria-label="Sign out"
            >
              <LogOut className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
        <div className="flex items-center gap-2 overflow-x-auto px-4 pb-3">
          {navTabs.map((item) => (
            <button
              key={item.id}
              type="button"
              onClick={() => setTab(item.id)}
              className={`px-3.5 py-1.5 rounded-full text-xs font-semibold shrink-0 ${
                tab === item.id ? "bg-[#B55029] text-white" : "bg-white/10 text-[#D4CBC0]"
              }`}
            >
              {item.label}
            </button>
          ))}
        </div>
        <TibebBorderBand height={7} />
      </div>

      {/* Main Command Workspace */}
      <main className="flex-1 p-5 sm:p-8 lg:p-10 max-w-7xl w-full">
        {toast && (
          <div className="mb-5 px-4 py-3 rounded-xl bg-[#1C1713] text-[#FAF6EE] text-sm font-semibold flex items-center justify-between gap-2 shadow-sm">
            <span className="inline-flex items-center gap-2">
              <CheckCircle2 className="w-4 h-4 text-[#E39A76]" />
              {toast}
            </span>
            <button onClick={() => setToast("")} className="text-[#A89E92] hover:text-white cursor-pointer">
              <X className="w-4 h-4" />
            </button>
          </div>
        )}

        {/* TAB 1: OVERVIEW & PLATFORM KPIs */}
        {tab === "overview" && (
          <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div>
                <p className="text-xs font-bold uppercase tracking-[0.15em] text-[#B55029]">
                  Editorial &amp; Platform Intelligence
                </p>
                <h1 className="font-display text-3xl sm:text-4xl font-bold mt-0.5">
                  Platform Overview
                </h1>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <button
                  type="button"
                  onClick={() => setTab("writers")}
                  className="btn-outline !min-h-[40px] text-xs sm:text-sm"
                >
                  <DollarSign className="w-4 h-4 text-[#B55029]" />
                  Writers &amp; Payouts
                </button>
                <button
                  type="button"
                  onClick={() => setTab("stories")}
                  className="btn-clay !min-h-[40px] text-xs sm:text-sm"
                >
                  <Star className="w-4 h-4" />
                  Manage Boosts
                </button>
              </div>
            </div>

            {kpis && (
              <>
                {/* 6 Executive KPI Cards */}
                <div className="grid grid-cols-2 lg:grid-cols-3 gap-4">
                  <div className="tibeb-card p-5 bg-[#1C1713] text-[#FAF6EE]">
                    <p className="text-xs font-semibold text-[#D4CBC0]">Platform ARR · MRR</p>
                    <p className="font-display text-2xl sm:text-3xl font-bold text-[#E39A76] mt-1">
                      {formatUSD(kpis.platform_arr_cents, false)}
                      <span className="text-sm font-sans font-normal text-[#A89E92] ml-1.5">
                        / yr
                      </span>
                    </p>
                    <p className="text-[11px] text-[#D4CBC0] mt-1.5">
                      MRR {formatUSD(kpis.platform_mrr_cents)} · 10% Tibeb Fee{" "}
                      <strong>{formatUSD(kpis.platform_fee_cents)}</strong>
                    </p>
                  </div>

                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Total Views &amp; Reads</p>
                    <p className="font-display text-2xl sm:text-3xl font-bold text-[#1E1914] mt-1">
                      {kpis.total_views.toLocaleString()}
                    </p>
                    <p className="text-[11px] text-[#5C5349] mt-1.5">
                      {kpis.engagement_rate}% engagement · {kpis.total_reactions} reactions
                    </p>
                  </div>

                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Community Users</p>
                    <p className="font-display text-2xl sm:text-3xl font-bold text-[#1E1914] mt-1">
                      {kpis.total_users}
                    </p>
                    <p className="text-[11px] text-[#5C5349] mt-1.5">
                      {kpis.writers_count} writers · {kpis.curators_count} curators ·{" "}
                      {kpis.active_sessions} live sessions
                    </p>
                  </div>

                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Stories &amp; Curation</p>
                    <p className="font-display text-2xl sm:text-3xl font-bold text-[#1E1914] mt-1">
                      {kpis.published_articles}{" "}
                      <span className="text-sm font-sans font-normal text-[#5C5349]">
                        / {kpis.total_articles}
                      </span>
                    </p>
                    <p className="text-[11px] text-[#5C5349] mt-1.5">
                      {kpis.featured_articles} Staff Picks · {kpis.paid_articles} Paid ·{" "}
                      {kpis.draft_articles} drafts · {kpis.scheduled_articles} scheduled
                    </p>
                  </div>

                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">PDF Newsletters Printed</p>
                    <p className="font-display text-2xl sm:text-3xl font-bold text-[#1E1914] mt-1">
                      {kpis.total_pdf_downloads.toLocaleString()}
                    </p>
                    <p className="text-[11px] text-[#5C5349] mt-1.5">
                      {kpis.total_exports} logged exports · {kpis.total_templates} templates (
                      {kpis.custom_templates} custom)
                    </p>
                  </div>

                  <div className="tibeb-card p-5">
                    <p className="text-xs font-semibold text-[#5C5349]">Paid Subscriptions &amp; Circles</p>
                    <p className="font-display text-2xl sm:text-3xl font-bold text-[#252E5B] mt-1">
                      {kpis.active_paid_subs}{" "}
                      <span className="text-sm font-sans font-normal text-[#5C5349]">
                        paid ({kpis.paid_conversion_rate}%)
                      </span>
                    </p>
                    <p className="text-[11px] text-[#5C5349] mt-1.5">
                      {kpis.circles_count} circles · {kpis.threads_count} threads ·{" "}
                      {kpis.comments_count} comments · {kpis.highlights_count} highlights
                    </p>
                  </div>
                </div>

                {/* Medium + Substack Interactive Activity Chart */}
                <AnalyticsChart
                  title="Platform Activity & Revenue"
                  subtitle="Click any metric card to inspect daily trends across Tibeb"
                  data={overview.series}
                  days={days}
                  onDaysChange={(d) => {
                    setDays(d);
                    loadOverview(d);
                  }}
                  metrics={[
                    {
                      key: "revenue_cents",
                      label: "Revenue",
                      color: "#1B6B4F",
                      format: (v) => formatUSD(v),
                    },
                    { key: "views", label: "Views", color: "#B55029" },
                    { key: "paid_subs", label: "Paid Subs", color: "#252E5B" },
                    { key: "pdf_downloads", label: "PDF Prints", color: "#6D3354" },
                    { key: "new_users", label: "Signups", color: "#8C6D2E" },
                    { key: "new_posts", label: "Posts", color: "#1E1914" },
                  ]}
                />

                {/* Topic Performance Bars + Leaderboards */}
                <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
                  <div className="lg:col-span-5 tibeb-card p-6">
                    <h2 className="font-display text-xl font-bold mb-4">Topic Performance</h2>
                    <div className="space-y-3.5">
                      {overview.topics.map((t) => {
                        const maxV = Math.max(...overview.topics.map((x) => x.views_count), 1);
                        const pct = Math.max(4, Math.round((t.views_count / maxV) * 100));
                        return (
                          <div key={t.id}>
                            <div className="flex items-center justify-between text-xs mb-1">
                              <span className="font-semibold text-[#1E1914]">{t.name}</span>
                              <span className="text-[#5C5349]">
                                {t.views_count.toLocaleString()} views · {t.articles_count} posts ·{" "}
                                {t.pdf_downloads_count} PDFs
                              </span>
                            </div>
                            <div className="h-2 rounded-full bg-[#EFE7D6] overflow-hidden">
                              <div
                                className="h-full rounded-full bg-[#B55029]"
                                style={{ width: `${pct}%` }}
                              />
                            </div>
                          </div>
                        );
                      })}
                    </div>
                  </div>

                  <div className="lg:col-span-7 space-y-6">
                    {/* Top Stories */}
                    <div className="tibeb-card p-6">
                      <div className="flex items-center justify-between mb-3">
                        <h2 className="font-display text-xl font-bold">Top Performing Stories</h2>
                        <button
                          onClick={() => setTab("stories")}
                          className="text-xs font-semibold text-[#B55029] hover:underline cursor-pointer"
                        >
                          All stories →
                        </button>
                      </div>
                      <div className="divide-y divide-[#1E1914]/12">
                        {overview.top_stories.slice(0, 5).map((s, idx) => (
                          <div
                            key={s.id}
                            className="py-2.5 flex items-center justify-between gap-3 text-sm"
                          >
                            <div className="min-w-0">
                              <div className="flex items-center gap-1.5">
                                <span className="text-xs font-mono text-[#B55029] font-bold">
                                  0{idx + 1}
                                </span>
                                <Link
                                  href={`/articles/${s.slug}`}
                                  className="font-semibold hover:text-[#B55029] truncate"
                                >
                                  {s.title}
                                </Link>
                                {s.is_featured && (
                                  <Star className="w-3.5 h-3.5 text-[#B55029] fill-current shrink-0" />
                                )}
                                {s.audience === "paid" && (
                                  <Lock className="w-3 h-3 text-[#252E5B] shrink-0" />
                                )}
                              </div>
                              <p className="text-xs text-[#5C5349] ml-5">
                                {s.author.display_name} · {s.category}
                              </p>
                            </div>
                            <div className="text-right shrink-0 text-xs">
                              <p className="font-bold text-[#1E1914]">
                                {s.views_count.toLocaleString()} views
                              </p>
                              <p className="text-[#7A7065]">{s.pdf_downloads_count} PDFs</p>
                            </div>
                          </div>
                        ))}
                      </div>
                    </div>

                    {/* Top Earning Writers */}
                    <div className="tibeb-card p-6">
                      <div className="flex items-center justify-between mb-3">
                        <h2 className="font-display text-xl font-bold">Top Earning Writers</h2>
                        <button
                          onClick={() => setTab("writers")}
                          className="text-xs font-semibold text-[#B55029] hover:underline cursor-pointer"
                        >
                          Full earnings table →
                        </button>
                      </div>
                      <div className="divide-y divide-[#1E1914]/12">
                        {overview.top_writers.map((w) => (
                          <div
                            key={w.user.id}
                            className="py-2.5 flex items-center justify-between gap-3 text-sm"
                          >
                            <div className="flex items-center gap-2.5 min-w-0">
                              <UserAvatar name={w.user.display_name} size="sm" tone="clay" />
                              <div className="min-w-0">
                                <p className="font-semibold truncate">{w.user.display_name}</p>
                                <p className="text-xs text-[#5C5349]">
                                  {w.paid_subscribers} paid · {w.free_subscribers} free ·{" "}
                                  {w.total_views.toLocaleString()} views
                                </p>
                              </div>
                            </div>
                            <div className="text-right shrink-0">
                              <p className="font-display font-bold text-emerald-800">
                                {formatUSD(w.arr_cents, false)}/yr
                              </p>
                              <p className="text-[11px] text-[#7A7065]">
                                {formatUSD(w.pending_payout_cents)} pending
                              </p>
                            </div>
                          </div>
                        ))}
                      </div>
                    </div>
                  </div>
                </div>
              </>
            )}
          </div>
        )}

        {/* TAB 2: WRITERS, ANALYTICS & SUBSTACK-STYLE EARNINGS */}
        {tab === "writers" && (
          <div className="space-y-6">
            <div>
              <p className="text-xs font-bold uppercase tracking-[0.15em] text-[#B55029]">
                Substack-Style Creator Monetization
              </p>
              <h1 className="font-display text-3xl sm:text-4xl font-bold mt-0.5">
                Writers, Subscribers &amp; Earnings
              </h1>
              <p className="text-xs text-[#5C5349] mt-1">
                Inspect every writer&apos;s audience funnel, recurring revenue, 10% platform fee split, and settle payouts.
              </p>
            </div>

            {/* Platform Monetization Summary Strip */}
            {(() => {
              const gmv = writers.reduce((a, w) => a + w.lifetime_gross_cents, 0);
              const fee = writers.reduce((a, w) => a + w.platform_fee_cents, 0);
              const net = writers.reduce((a, w) => a + w.lifetime_net_cents, 0);
              const pending = writers.reduce((a, w) => a + w.pending_payout_cents, 0);
              const arr = writers.reduce((a, w) => a + w.arr_cents, 0);
              const paidSubs = writers.reduce((a, w) => a + w.paid_subscribers, 0);
              return (
                <div className="grid grid-cols-2 lg:grid-cols-5 gap-3.5">
                  <div className="tibeb-card p-4 bg-[#1C1713] text-[#FAF6EE]">
                    <p className="text-[11px] uppercase tracking-wider text-[#D4CBC0]">Platform ARR</p>
                    <p className="font-display text-2xl font-bold text-[#E39A76] mt-1">
                      {formatUSD(arr, false)}
                    </p>
                  </div>
                  <div className="tibeb-card p-4">
                    <p className="text-[11px] uppercase tracking-wider text-[#5C5349]">Gross Volume (GMV)</p>
                    <p className="font-display text-2xl font-bold mt-1">{formatUSD(gmv)}</p>
                  </div>
                  <div className="tibeb-card p-4">
                    <p className="text-[11px] uppercase tracking-wider text-[#5C5349]">Tibeb Fee (10%)</p>
                    <p className="font-display text-2xl font-bold text-[#252E5B] mt-1">
                      {formatUSD(fee)}
                    </p>
                  </div>
                  <div className="tibeb-card p-4">
                    <p className="text-[11px] uppercase tracking-wider text-[#5C5349]">Writers Net (90%)</p>
                    <p className="font-display text-2xl font-bold text-emerald-800 mt-1">
                      {formatUSD(net)}
                    </p>
                  </div>
                  <div className="tibeb-card p-4">
                    <p className="text-[11px] uppercase tracking-wider text-[#5C5349]">
                      Pending Payouts · {paidSubs} Paid
                    </p>
                    <p className="font-display text-2xl font-bold text-[#B55029] mt-1">
                      {formatUSD(pending)}
                    </p>
                  </div>
                </div>
              );
            })()}

            {/* Writers Performance & Earnings Table */}
            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4">All Writers ({writers.length})</h2>
              <div className="overflow-x-auto">
                <table className="w-full text-sm text-left min-w-[900px]">
                  <thead className="border-b border-[#1E1914]/15 text-[11px] uppercase tracking-wider text-[#5C5349]">
                    <tr>
                      <th className="py-2.5 pr-3">Writer</th>
                      <th className="py-2.5 px-2 text-right">Posts (Paid)</th>
                      <th className="py-2.5 px-2 text-right">Views / PDFs</th>
                      <th className="py-2.5 px-2 text-right">Subs (Paid/Free)</th>
                      <th className="py-2.5 px-2 text-right">Conv %</th>
                      <th className="py-2.5 px-2 text-right">ARR</th>
                      <th className="py-2.5 px-2 text-right">Net Earned</th>
                      <th className="py-2.5 px-2 text-right">Pending</th>
                      <th className="py-2.5 pl-3 text-right">Actions</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#1E1914]/10">
                    {writers.map((w) => (
                      <tr key={w.user.id} className="hover:bg-[#F6F0E4]/60">
                        <td className="py-3 pr-3">
                          <div className="flex items-center gap-2.5">
                            <UserAvatar name={w.user.display_name} size="sm" tone="clay" />
                            <div>
                              <p className="font-semibold text-[#1E1914]">{w.user.display_name}</p>
                              <p className="text-xs text-[#5C5349]">
                                @{w.user.username} ·{" "}
                                {w.plan.enabled
                                  ? `${formatUSD(w.plan.monthly_price_cents, false)}/mo`
                                  : "Free only"}
                              </p>
                            </div>
                          </div>
                        </td>
                        <td className="py-3 px-2 text-right">
                          <span className="font-semibold">{w.published_posts}</span>{" "}
                          <span className="text-xs text-[#252E5B]">({w.paid_posts} paid)</span>
                        </td>
                        <td className="py-3 px-2 text-right">
                          <p className="font-medium">{w.total_views.toLocaleString()}</p>
                          <p className="text-[11px] text-[#7A7065]">{w.total_pdf_downloads} PDFs</p>
                        </td>
                        <td className="py-3 px-2 text-right">
                          <span className="font-bold text-[#252E5B]">{w.paid_subscribers}</span>
                          <span className="text-[#7A7065]"> / {w.free_subscribers}</span>
                        </td>
                        <td className="py-3 px-2 text-right font-semibold">
                          {w.conversion_rate}%
                        </td>
                        <td className="py-3 px-2 text-right font-bold text-[#1E1914]">
                          {formatUSD(w.arr_cents, false)}
                        </td>
                        <td className="py-3 px-2 text-right font-semibold text-emerald-800">
                          {formatUSD(w.lifetime_net_cents)}
                        </td>
                        <td className="py-3 px-2 text-right font-bold text-[#B55029]">
                          {formatUSD(w.pending_payout_cents)}
                        </td>
                        <td className="py-3 pl-3 text-right">
                          <div className="inline-flex items-center gap-1.5">
                            <button
                              type="button"
                              onClick={() => inspectWriter(w.user.id)}
                              className="px-2.5 py-1.5 rounded-lg border border-[#1E1914]/25 bg-white text-xs font-semibold hover:border-[#B55029] cursor-pointer inline-flex items-center gap-1"
                            >
                              <Eye className="w-3.5 h-3.5" />
                              Inspect
                            </button>
                            {w.pending_payout_cents > 0 && (
                              <button
                                type="button"
                                onClick={() => handleSendPayout(w)}
                                className="px-2.5 py-1.5 rounded-lg bg-emerald-800 text-white text-xs font-semibold hover:bg-emerald-900 cursor-pointer inline-flex items-center gap-1"
                              >
                                <Send className="w-3 h-3" />
                                Pay out
                              </button>
                            )}
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            {/* Platform-wide Subscription Transactions Ledger */}
            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4">
                Platform Subscription Ledger ({transactions.length})
              </h2>
              <div className="overflow-x-auto">
                <table className="w-full text-sm text-left min-w-[700px]">
                  <thead className="border-b border-[#1E1914]/15 text-[11px] uppercase tracking-wider text-[#5C5349]">
                    <tr>
                      <th className="py-2 pr-3">Date</th>
                      <th className="py-2 px-2">Subscriber</th>
                      <th className="py-2 px-2">Writer</th>
                      <th className="py-2 px-2">Tier</th>
                      <th className="py-2 px-2 text-right">Gross</th>
                      <th className="py-2 px-2 text-right">Fee (10%)</th>
                      <th className="py-2 pl-2 text-right">Writer Net</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#1E1914]/10">
                    {transactions.map((t) => (
                      <tr key={t.id}>
                        <td className="py-2.5 pr-3 text-xs text-[#5C5349]">
                          {new Date(t.created_at).toLocaleDateString()}
                        </td>
                        <td className="py-2.5 px-2 font-medium">
                          {t.subscriber.display_name}{" "}
                          <span className="text-xs text-[#7A7065]">@{t.subscriber.username}</span>
                        </td>
                        <td className="py-2.5 px-2">
                          {t.writer?.display_name || "—"}{" "}
                          {t.article_title && (
                            <span className="block text-[11px] text-[#7A7065] truncate max-w-[200px]">
                              via {t.article_title}
                            </span>
                          )}
                        </td>
                        <td className="py-2.5 px-2 capitalize font-semibold">{t.tier}</td>
                        <td className="py-2.5 px-2 text-right">{formatUSD(t.gross_cents)}</td>
                        <td className="py-2.5 px-2 text-right text-[#252E5B] font-medium">
                          {formatUSD(t.platform_fee_cents)}
                        </td>
                        <td className="py-2.5 pl-2 text-right font-bold text-emerald-800">
                          {formatUSD(t.writer_net_cents)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        )}

        {/* TAB 2B: ADMIN PAYMENT GATEWAYS & AUTOMATED PAYOUTS */}
        {tab === "payments" && <AdminPaymentsTab onNotify={notify} />}

        {/* TAB 3: STORIES & MEDIUM-STYLE BOOST / MODERATION */}
        {tab === "stories" && (
          <div className="space-y-6">
            <div>
              <p className="text-xs font-bold uppercase tracking-[0.15em] text-[#B55029]">
                Editorial Curation &amp; Moderation
              </p>
              <h1 className="font-display text-3xl sm:text-4xl font-bold mt-0.5">
                Stories &amp; Staff Pick Boosts
              </h1>
            </div>

            {/* Filters Bar */}
            <div className="tibeb-card p-4 flex flex-wrap items-center gap-3">
              <div className="relative flex-1 min-w-[220px]">
                <Search className="w-4 h-4 text-[#5C5349] absolute left-3 top-1/2 -translate-y-1/2" />
                <input
                  value={storyQuery}
                  onChange={(e) => setStoryQuery(e.target.value)}
                  placeholder="Search stories by title or category…"
                  className="tibeb-input !pl-9 !min-h-[40px] !text-sm"
                />
              </div>

              <select
                value={storyStatus}
                onChange={(e) => setStoryStatus(e.target.value)}
                className="tibeb-input !w-auto !min-h-[40px] !text-sm"
              >
                <option value="all">All statuses</option>
                <option value="published">Published</option>
                <option value="draft">Draft</option>
                <option value="scheduled">Scheduled</option>
                <option value="archived">Archived</option>
              </select>

              <select
                value={storyAudience}
                onChange={(e) => setStoryAudience(e.target.value)}
                className="tibeb-input !w-auto !min-h-[40px] !text-sm"
              >
                <option value="all">All audiences</option>
                <option value="free">Free</option>
                <option value="paid">Paid only</option>
                <option value="circle">Circle</option>
              </select>

              <select
                value={storySort}
                onChange={(e) => setStorySort(e.target.value)}
                className="tibeb-input !w-auto !min-h-[40px] !text-sm"
              >
                <option value="newest">Sort: Newest</option>
                <option value="views">Sort: Most Viewed</option>
                <option value="pdf_downloads">Sort: Most PDFs</option>
                <option value="reactions">Sort: Most Reacted</option>
              </select>

              <label className="inline-flex items-center gap-2 text-xs font-semibold cursor-pointer px-2">
                <input
                  type="checkbox"
                  checked={storyFeaturedOnly}
                  onChange={(e) => setStoryFeaturedOnly(e.target.checked)}
                  className="accent-[#B55029]"
                />
                Staff Picks only
              </label>
            </div>

            {/* Stories List */}
            <div className="tibeb-card divide-y divide-[#1E1914]/12">
              {articles.map((a) => (
                <div
                  key={a.id}
                  className="p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2 mb-1">
                      <span className="text-[11px] font-bold uppercase tracking-wider text-[#B55029]">
                        {a.category}
                      </span>
                      <span
                        className={`text-[10px] font-bold uppercase px-2 py-0.5 rounded-full ${
                          a.status === "published"
                            ? "bg-emerald-100 text-emerald-800"
                            : a.status === "archived"
                            ? "bg-red-100 text-red-800"
                            : "bg-[#EFE7D6] text-[#5C5349]"
                        }`}
                      >
                        {a.status}
                      </span>
                      <span
                        className={`inline-flex items-center gap-1 text-[10px] font-bold uppercase px-2 py-0.5 rounded-full ${
                          a.audience === "paid"
                            ? "bg-[#252E5B] text-white"
                            : "bg-[#EFE7D6] text-[#5C5349]"
                        }`}
                      >
                        {a.audience === "paid" && <Lock className="w-2.5 h-2.5" />}
                        {a.audience}
                      </span>
                      {a.is_featured && (
                        <span className="inline-flex items-center gap-1 text-[10px] font-bold px-2 py-0.5 rounded-full bg-[#B55029] text-white">
                          <Star className="w-3 h-3 fill-current" />
                          Staff Pick
                        </span>
                      )}
                    </div>

                    <Link
                      href={`/articles/${a.slug}`}
                      className="font-display text-lg font-bold hover:text-[#B55029] inline-flex items-center gap-1.5"
                    >
                      {a.title}
                      <ExternalLink className="w-3.5 h-3.5 text-[#7A7065]" />
                    </Link>

                    <p className="text-xs text-[#5C5349] mt-1">
                      By <strong>{a.author.display_name}</strong> (@{a.author.username}) ·{" "}
                      <strong>{a.views_count.toLocaleString()}</strong> views ·{" "}
                      <strong>{a.reactions_count}</strong> reactions ·{" "}
                      <strong>{a.comments_count}</strong> comments ·{" "}
                      <strong>{a.pdf_downloads_count}</strong> PDFs ·{" "}
                      <strong className="text-[#252E5B]">{a.paid_conversions}</strong> paid conv.
                    </p>
                  </div>

                  <div className="flex flex-wrap items-center gap-2 shrink-0">
                    <button
                      type="button"
                      onClick={() =>
                        handleUpdateArticle(
                          a.id,
                          { is_featured: !a.is_featured },
                          a.is_featured ? "Removed Staff Pick boost" : "Boosted as Staff Pick!"
                        )
                      }
                      className={`min-h-[38px] px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer ${
                        a.is_featured
                          ? "bg-[#B55029] text-white border-[#B55029]"
                          : "bg-white text-[#1E1914] border-[#1E1914]/25 hover:border-[#B55029]"
                      }`}
                    >
                      <Star className={`w-3.5 h-3.5 ${a.is_featured ? "fill-current" : ""}`} />
                      {a.is_featured ? "Boosted" : "Boost"}
                    </button>

                    <button
                      type="button"
                      onClick={() =>
                        handleUpdateArticle(
                          a.id,
                          { audience: a.audience === "paid" ? "free" : "paid" },
                          a.audience === "paid"
                            ? "Pulled down from paywall (Free)"
                            : "Placed behind paywall (Paid)"
                        )
                      }
                      className="min-h-[38px] px-3 rounded-xl border border-[#1E1914]/25 bg-white text-xs font-semibold hover:border-[#252E5B] inline-flex items-center gap-1 cursor-pointer"
                    >
                      {a.audience === "paid" ? (
                        <>
                          <Unlock className="w-3.5 h-3.5" /> Make Free
                        </>
                      ) : (
                        <>
                          <Lock className="w-3.5 h-3.5" /> Paywall
                        </>
                      )}
                    </button>

                    <select
                      value={a.status}
                      onChange={(e) =>
                        handleUpdateArticle(a.id, { status: e.target.value }, `Status set to ${e.target.value}`)
                      }
                      className="min-h-[38px] px-2.5 rounded-xl border border-[#1E1914]/25 bg-white text-xs font-semibold cursor-pointer"
                    >
                      <option value="published">Published</option>
                      <option value="draft">Draft</option>
                      <option value="archived">Archived</option>
                    </select>

                    <button
                      type="button"
                      onClick={() => handleDeleteArticle(a.id, a.title)}
                      className="min-h-[38px] px-2.5 rounded-xl border border-red-200 text-red-700 hover:bg-red-50 cursor-pointer"
                      aria-label="Delete article"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>
                </div>
              ))}
              {articles.length === 0 && (
                <p className="p-8 text-center text-sm text-[#5C5349]">
                  No stories match these filters.
                </p>
              )}
            </div>
          </div>
        )}

        {/* TAB 4: USERS & ACCESS CONTROL */}
        {tab === "users" && (
          <div className="space-y-6">
            <div>
              <p className="text-xs font-bold uppercase tracking-[0.15em] text-[#B55029]">
                Directory, RBAC &amp; Account Safety
              </p>
              <h1 className="font-display text-3xl sm:text-4xl font-bold mt-0.5">
                Users &amp; Access Control
              </h1>
            </div>

            <div className="tibeb-card p-4 flex flex-wrap items-center gap-3">
              <div className="relative flex-1 min-w-[220px]">
                <Search className="w-4 h-4 text-[#5C5349] absolute left-3 top-1/2 -translate-y-1/2" />
                <input
                  value={userQuery}
                  onChange={(e) => setUserQuery(e.target.value)}
                  placeholder="Search by name, @username, or email…"
                  className="tibeb-input !pl-9 !min-h-[40px] !text-sm"
                />
              </div>
              <select
                value={userRoleFilter}
                onChange={(e) => setUserRoleFilter(e.target.value)}
                className="tibeb-input !w-auto !min-h-[40px] !text-sm"
              >
                <option value="all">All roles</option>
                <option value="writer">Writers</option>
                <option value="curator">Curators</option>
                <option value="admin">Admins</option>
              </select>
              <select
                value={userStatusFilter}
                onChange={(e) => setUserStatusFilter(e.target.value)}
                className="tibeb-input !w-auto !min-h-[40px] !text-sm"
              >
                <option value="all">All statuses</option>
                <option value="suspended">Suspended</option>
                <option value="pending">Pending Onboarding</option>
              </select>
            </div>

            <div className="tibeb-card divide-y divide-[#1E1914]/12">
              {users.map((u) => (
                <div
                  key={u.id}
                  className="p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
                >
                  <div className="flex items-start gap-3 min-w-0">
                    <UserAvatar name={u.display_name} size="md" tone={u.is_admin ? "indigo" : "clay"} />
                    <div className="min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <Link
                          href={`/u/${u.username}`}
                          className="font-semibold text-[#1E1914] hover:text-[#B55029]"
                        >
                          {u.display_name}
                        </Link>
                        <span className="text-xs text-[#5C5349]">@{u.username}</span>
                        {u.is_admin && (
                          <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-[#252E5B] text-white">
                            Admin (.env)
                          </span>
                        )}
                        {u.is_suspended && (
                          <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-red-600 text-white">
                            Suspended
                          </span>
                        )}
                        {!u.email_verified && (
                          <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-amber-100 text-amber-900">
                            Unverified
                          </span>
                        )}
                        {!u.onboarding_completed && (
                          <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-[#EFE7D6] text-[#5C5349]">
                            Not onboarded
                          </span>
                        )}
                      </div>
                      <p className="text-xs text-[#5C5349] mt-0.5">{u.email}</p>
                      <p className="text-[11px] text-[#7A7065] mt-1">
                        {u.articles_count} posts · {u.total_views.toLocaleString()} views ·{" "}
                        {u.followers_count} followers · {u.pdf_exports_count} PDFs ·{" "}
                        {u.active_sessions} active sessions
                      </p>
                    </div>
                  </div>

                  {/* Inline Role Toggles + Safety Actions */}
                  <div className="flex flex-wrap items-center gap-2 shrink-0">
                    {(["writer", "curator"] as const).map((r) => {
                      const active = u.roles.includes(r);
                      return (
                        <button
                          key={r}
                          type="button"
                          onClick={() => handleToggleUserRole(u, r)}
                          className={`min-h-[36px] px-3 rounded-lg border text-xs font-bold capitalize cursor-pointer transition ${
                            active
                              ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                              : "bg-white text-[#5C5349] border-[#1E1914]/25 hover:border-[#1E1914]"
                          }`}
                        >
                          {r} {active ? "✓" : "+"}
                        </button>
                      );
                    })}

                    {!u.email_verified && (
                      <button
                        type="button"
                        onClick={() =>
                          handleUserStatus(u, { verify_email: true }, `Verified email for @${u.username}`)
                        }
                        className="min-h-[36px] px-3 rounded-lg border border-emerald-700/30 bg-emerald-50 text-emerald-900 text-xs font-semibold cursor-pointer"
                      >
                        Verify email
                      </button>
                    )}

                    {u.active_sessions > 0 && (
                      <button
                        type="button"
                        onClick={() =>
                          handleUserStatus(
                            u,
                            { revoke_sessions: true },
                            `Revoked all sessions for @${u.username}`
                          )
                        }
                        className="min-h-[36px] px-3 rounded-lg border border-[#1E1914]/25 bg-white text-xs font-semibold cursor-pointer"
                      >
                        Force sign-out
                      </button>
                    )}

                    {!u.is_admin && (
                      <button
                        type="button"
                        onClick={() =>
                          handleUserStatus(
                            u,
                            {
                              is_suspended: !u.is_suspended,
                              suspended_reason: !u.is_suspended ? "Suspended by platform admin" : "",
                            },
                            u.is_suspended
                              ? `Unsuspended @${u.username}`
                              : `Suspended @${u.username}`
                          )
                        }
                        className={`min-h-[36px] px-3 rounded-lg border text-xs font-bold inline-flex items-center gap-1 cursor-pointer ${
                          u.is_suspended
                            ? "bg-emerald-800 text-white border-emerald-800"
                            : "bg-red-50 text-red-800 border-red-200 hover:bg-red-100"
                        }`}
                      >
                        <Ban className="w-3.5 h-3.5" />
                        {u.is_suspended ? "Unsuspend" : "Suspend"}
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* TAB 5: CIRCLES, THREADS & COMMENTS MODERATION */}
        {tab === "community" && (
          <div className="space-y-6">
            <div>
              <p className="text-xs font-bold uppercase tracking-[0.15em] text-[#B55029]">
                Community Health
              </p>
              <h1 className="font-display text-3xl sm:text-4xl font-bold mt-0.5">
                Circles, Threads &amp; Comments
              </h1>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
              {community.circles.map((ci) => (
                <div key={ci.id} className="tibeb-card p-5">
                  <div className="flex items-center gap-3 mb-2">
                    <span
                      className="w-10 h-10 rounded-xl text-white font-bold text-sm flex items-center justify-center shrink-0"
                      style={{ backgroundColor: ci.accent_color || "#B55029" }}
                    >
                      {ci.initials}
                    </span>
                    <div className="min-w-0">
                      <h3 className="font-display font-bold truncate">{ci.name}</h3>
                      <p className="text-xs text-[#5C5349]">Host: @{ci.creator.username}</p>
                    </div>
                  </div>
                  <p className="text-xs text-[#5C5349] line-clamp-2 mb-3">{ci.description}</p>
                  <p className="text-xs font-semibold text-[#1E1914]">
                    {ci.members_count} members · {ci.channels_count} channels · {ci.threads_count}{" "}
                    threads
                  </p>
                </div>
              ))}
            </div>

            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4">
                Discussion Threads ({community.threads.length})
              </h2>
              <div className="divide-y divide-[#1E1914]/12">
                {community.threads.map((t) => (
                  <div
                    key={t.id}
                    className="py-3.5 flex flex-wrap items-center justify-between gap-3"
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-1.5 mb-0.5">
                        <span className="text-[11px] font-bold text-[#B55029]">
                          {t.circle_name} · #{t.channel_name}
                        </span>
                        {t.is_pinned && (
                          <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-[#B55029]/15 text-[#B55029]">
                            Pinned
                          </span>
                        )}
                        {t.is_locked && (
                          <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-[#252E5B] text-white">
                            Locked
                          </span>
                        )}
                      </div>
                      <p className="font-semibold text-sm">{t.title}</p>
                      <p className="text-xs text-[#5C5349]">
                        By @{t.author.username} · {t.upvotes_count} upvotes · {t.replies_count}{" "}
                        replies
                      </p>
                    </div>
                    <div className="flex items-center gap-2 shrink-0">
                      <button
                        type="button"
                        onClick={() => handleThreadMod(t.id, { is_pinned: !t.is_pinned })}
                        className="min-h-[36px] px-3 rounded-lg border border-[#1E1914]/25 bg-white text-xs font-semibold inline-flex items-center gap-1 cursor-pointer"
                      >
                        <Pin className="w-3.5 h-3.5" />
                        {t.is_pinned ? "Unpin" : "Pin"}
                      </button>
                      <button
                        type="button"
                        onClick={() => handleThreadMod(t.id, { is_locked: !t.is_locked })}
                        className="min-h-[36px] px-3 rounded-lg border border-[#1E1914]/25 bg-white text-xs font-semibold inline-flex items-center gap-1 cursor-pointer"
                      >
                        {t.is_locked ? (
                          <>
                            <Unlock className="w-3.5 h-3.5" /> Unlock
                          </>
                        ) : (
                          <>
                            <Lock className="w-3.5 h-3.5" /> Lock
                          </>
                        )}
                      </button>
                      <button
                        type="button"
                        onClick={() => handleDeleteThread(t.id)}
                        className="min-h-[36px] px-2.5 rounded-lg border border-red-200 text-red-700 cursor-pointer"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4">
                Recent Comments ({community.comments.length})
              </h2>
              <div className="divide-y divide-[#1E1914]/12">
                {community.comments.map((cm) => (
                  <div
                    key={cm.id}
                    className="py-3 flex items-start justify-between gap-3 text-sm"
                  >
                    <div className="min-w-0">
                      <p className="text-xs text-[#5C5349] mb-0.5">
                        <strong>@{cm.author.username}</strong> · {cm.kind} comment ·{" "}
                        {new Date(cm.created_at).toLocaleString()}
                      </p>
                      <p className="text-[#1E1914]">{cm.body}</p>
                    </div>
                    <button
                      type="button"
                      onClick={() => handleDeleteComment(cm.id)}
                      className="text-red-700 hover:bg-red-50 p-2 rounded-lg shrink-0 cursor-pointer"
                      aria-label="Delete comment"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}

        {/* TAB 6: PDF PRESS & TEMPLATE ANALYTICS */}
        {tab === "pdf" && (
          <div className="space-y-6">
            <div>
              <p className="text-xs font-bold uppercase tracking-[0.15em] text-[#B55029]">
                Tibeb Pure-Go Print Press
              </p>
              <h1 className="font-display text-3xl sm:text-4xl font-bold mt-0.5">
                PDF Templates &amp; Export Analytics
              </h1>
            </div>

            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4">
                Print Templates Leaderboard ({pdfData.templates.length})
              </h2>
              <div className="divide-y divide-[#1E1914]/12">
                {pdfData.templates.map((t) => (
                  <div
                    key={t.id}
                    className="py-3.5 flex flex-wrap items-center justify-between gap-3"
                  >
                    <div className="flex items-center gap-3 min-w-0">
                      <span
                        className="w-8 h-8 rounded-lg border border-[#1E1914]/20 shrink-0"
                        style={{ backgroundColor: t.config_json?.accent_color || "#B55029" }}
                      />
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                          <p className="font-semibold text-sm">{t.name}</p>
                          <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-[#EFE7D6] text-[#1E1914]">
                            {t.is_system_preset ? "System Preset" : `By @${t.owner?.username || "user"}`}
                          </span>
                          <span className="text-[11px] text-[#5C5349]">
                            {t.config_json?.page_size || "A4"} · {t.config_json?.columns || 1}-col
                          </span>
                        </div>
                        <p className="text-xs text-[#5C5349] truncate">{t.description}</p>
                      </div>
                    </div>

                    <div className="flex items-center gap-3 shrink-0">
                      <span className="text-sm font-bold text-[#1E1914]">
                        {t.usage_count} uses
                      </span>
                      {!t.is_system_preset && (
                        <>
                          <button
                            type="button"
                            onClick={() => handleToggleTemplatePublic(t)}
                            className="min-h-[34px] px-3 rounded-lg border border-[#1E1914]/25 bg-white text-xs font-semibold cursor-pointer"
                          >
                            {t.is_public ? "Public ✓" : "Private"}
                          </button>
                          <button
                            type="button"
                            onClick={() => handleDeleteTemplate(t)}
                            className="p-2 rounded-lg text-red-700 hover:bg-red-50 cursor-pointer"
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        </>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4">
                Recent Newsletter PDF Exports ({pdfData.exports.length})
              </h2>
              <div className="overflow-x-auto">
                <table className="w-full text-sm text-left min-w-[600px]">
                  <thead className="border-b border-[#1E1914]/15 text-[11px] uppercase tracking-wider text-[#5C5349]">
                    <tr>
                      <th className="py-2 pr-3">Edition Title</th>
                      <th className="py-2 px-2">Reader</th>
                      <th className="py-2 px-2">Template</th>
                      <th className="py-2 px-2 text-right">Size</th>
                      <th className="py-2 pl-2 text-right">Exported</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#1E1914]/10">
                    {pdfData.exports.map((ex) => (
                      <tr key={ex.id}>
                        <td className="py-2.5 pr-3 font-semibold">{ex.title}</td>
                        <td className="py-2.5 px-2 text-xs">
                          {ex.user?.display_name || "Guest"}{" "}
                          {ex.user?.username && (
                            <span className="text-[#7A7065]">@{ex.user.username}</span>
                          )}
                        </td>
                        <td className="py-2.5 px-2 text-xs">{ex.template_name}</td>
                        <td className="py-2.5 px-2 text-right text-xs font-mono">
                          {Math.max(1, Math.round((ex.file_size_bytes || 0) / 1024))} KB
                        </td>
                        <td className="py-2.5 pl-2 text-right text-xs text-[#5C5349]">
                          {new Date(ex.created_at).toLocaleDateString()}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        )}

        {/* TAB 7: TOPICS & ADMIN AUDIT LOG */}
        {tab === "topics_audit" && (
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
            <div className="lg:col-span-5 space-y-6">
              <div className="tibeb-card p-6">
                <h2 className="font-display text-xl font-bold mb-4 flex items-center gap-2">
                  <Tag className="w-5 h-5 text-[#B55029]" />
                  Topics Manager
                </h2>
                <form onSubmit={handleCreateTopic} className="space-y-3 mb-5">
                  <input
                    required
                    value={newTopicName}
                    onChange={(e) => setNewTopicName(e.target.value)}
                    placeholder="New topic name (e.g. Architecture)"
                    className="tibeb-input !min-h-[42px] !text-sm"
                  />
                  <input
                    value={newTopicDesc}
                    onChange={(e) => setNewTopicDesc(e.target.value)}
                    placeholder="Short description…"
                    className="tibeb-input !min-h-[42px] !text-sm"
                  />
                  <button type="submit" className="btn-clay !min-h-[40px] text-xs">
                    <Plus className="w-4 h-4" />
                    Add topic
                  </button>
                </form>

                <div className="divide-y divide-[#1E1914]/12">
                  {topics.map((t) => (
                    <div key={t.id} className="py-2.5 flex items-center justify-between gap-2">
                      <div>
                        <p className="font-semibold text-sm">{t.name}</p>
                        <p className="text-[11px] text-[#5C5349]">
                          {t.articles_count} articles · {t.followers_count} readers
                        </p>
                      </div>
                      <button
                        type="button"
                        onClick={() => handleDeleteTopic(t)}
                        className="p-1.5 text-[#5C5349] hover:text-red-700 cursor-pointer"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                  ))}
                </div>
              </div>
            </div>

            <div className="lg:col-span-7 tibeb-card p-6">
              <h2 className="font-display text-xl font-bold mb-4 flex items-center gap-2">
                <History className="w-5 h-5 text-[#252E5B]" />
                Admin Audit Trail
              </h2>
              <div className="divide-y divide-[#1E1914]/12">
                {auditLogs.map((l) => (
                  <div key={l.id} className="py-3 text-sm">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="font-semibold text-[#1E1914]">
                        @{l.admin.username}{" "}
                        <span className="font-mono text-xs px-2 py-0.5 rounded bg-[#EFE7D6] text-[#B55029] mx-1">
                          {l.action}
                        </span>
                        <span className="font-normal text-[#5C5349]">{l.target_label}</span>
                      </span>
                      <span className="text-[11px] text-[#7A7065]">
                        {new Date(l.created_at).toLocaleString()}
                      </span>
                    </div>
                    {l.details && <p className="text-xs text-[#5C5349] mt-1">{l.details}</p>}
                  </div>
                ))}
                {auditLogs.length === 0 && (
                  <p className="text-sm text-[#5C5349] py-6">No admin actions recorded yet.</p>
                )}
              </div>
            </div>
          </div>
        )}
      </main>

      {/* WRITER DRILL-DOWN MODAL (Substack-Style Per-Writer Analytics & Earnings) */}
      {(inspectedWriter || inspectLoading) && (
        <div
          className="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
          onClick={() => !inspectLoading && setInspectedWriter(null)}
        >
          <div
            className="bg-[#F6F0E4] rounded-2xl border border-[#1E1914]/25 max-w-4xl w-full max-h-[88vh] overflow-y-auto p-6 sm:p-7 space-y-6"
            onClick={(e) => e.stopPropagation()}
          >
            {inspectLoading || !inspectedWriter ? (
              <p className="text-center py-12 text-sm text-[#5C5349]">
                Loading writer analytics…
              </p>
            ) : (
              <>
                <div className="flex items-start justify-between gap-4 border-b border-[#1E1914]/15 pb-4">
                  <div className="flex items-center gap-3">
                    <UserAvatar name={inspectedWriter.writer.display_name} size="md" tone="clay" />
                    <div>
                      <h2 className="font-display text-2xl font-bold">
                        {inspectedWriter.writer.display_name}
                      </h2>
                      <p className="text-xs text-[#5C5349]">
                        @{inspectedWriter.writer.username} · {inspectedWriter.writer.email}
                      </p>
                    </div>
                  </div>
                  <button
                    onClick={() => setInspectedWriter(null)}
                    className="p-2 rounded-xl hover:bg-[#EFE7D6] cursor-pointer"
                  >
                    <X className="w-5 h-5" />
                  </button>
                </div>

                {/* Writer Summary Cards */}
                <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
                  <div className="tibeb-card p-4">
                    <p className="text-[11px] uppercase text-[#5C5349]">ARR</p>
                    <p className="font-display text-xl font-bold text-[#1E1914]">
                      {formatUSD(inspectedWriter.earnings.summary.arr_cents, false)}
                    </p>
                  </div>
                  <div className="tibeb-card p-4">
                    <p className="text-[11px] uppercase text-[#5C5349]">Paid / Free Subs</p>
                    <p className="font-display text-xl font-bold text-[#252E5B]">
                      {inspectedWriter.analytics.funnel.paid_subscribers} /{" "}
                      {inspectedWriter.analytics.funnel.free_subscribers}
                    </p>
                  </div>
                  <div className="tibeb-card p-4">
                    <p className="text-[11px] uppercase text-[#5C5349]">Net Earned (90%)</p>
                    <p className="font-display text-xl font-bold text-emerald-800">
                      {formatUSD(inspectedWriter.earnings.summary.lifetime_net_cents)}
                    </p>
                  </div>
                  <div className="tibeb-card p-4">
                    <p className="text-[11px] uppercase text-[#5C5349]">Pending Payout</p>
                    <p className="font-display text-xl font-bold text-[#B55029]">
                      {formatUSD(inspectedWriter.earnings.summary.pending_payout_cents)}
                    </p>
                  </div>
                </div>

                {/* Writer's Post-by-Post Stats */}
                <div className="tibeb-card p-5">
                  <h3 className="font-display text-lg font-bold mb-3">Posts Performance</h3>
                  <div className="divide-y divide-[#1E1914]/10 text-sm">
                    {inspectedWriter.analytics.posts.map((p) => (
                      <div key={p.id} className="py-2.5 flex flex-wrap items-center justify-between gap-2">
                        <div>
                          <p className="font-semibold">{p.title}</p>
                          <p className="text-xs text-[#5C5349] capitalize">
                            {p.status} · {p.audience} · {p.views_count} views · {p.pdf_downloads_count} PDFs
                          </p>
                        </div>
                        <div className="text-right text-xs">
                          <p className="font-bold text-emerald-800">{formatUSD(p.revenue_cents)}</p>
                          <p className="text-[#5C5349]">{p.paid_conversions} paid conv.</p>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>

                {/* Writer's Subscribers */}
                <div className="tibeb-card p-5">
                  <h3 className="font-display text-lg font-bold mb-3">
                    Subscribers ({inspectedWriter.analytics.subscribers.length})
                  </h3>
                  <div className="divide-y divide-[#1E1914]/10 text-sm">
                    {inspectedWriter.analytics.subscribers.map((s) => (
                      <div key={s.id} className="py-2 flex items-center justify-between gap-2">
                        <div>
                          <span className="font-semibold">{s.user.display_name}</span>{" "}
                          <span className="text-xs text-[#5C5349]">@{s.user.username}</span>
                        </div>
                        <div className="flex items-center gap-2 text-xs">
                          <span className="uppercase font-bold px-2 py-0.5 rounded-full bg-[#EFE7D6]">
                            {s.status === "canceled" ? "canceled" : s.tier}
                          </span>
                          <span className="font-bold">{formatUSD(s.ltv_cents)}</span>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              </>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
