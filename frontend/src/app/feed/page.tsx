"use client";

import React, { Suspense, useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import {
  Bookmark,
  BookmarkCheck,
  Download,
  FileText,
  Layers,
  Lock,
  Shield,
  Sparkles,
  Star,
  Users,
} from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { saveArticleOffline } from "@/lib/offline";
import {
  ArticleCardDTO,
  CircleDTO,
  CuratedCollectionDTO,
  Topic,
  UserDTO,
} from "@/lib/types";
import { AppShell } from "@/components/AppShell";
import { PDFDownloadSheet } from "@/components/PDFDownloadSheet";
import { UserAvatar } from "@/components/TibebBrand";

function FeedInner() {
  const router = useRouter();
  const params = useSearchParams();
  const { user, loading: authLoading, preferredTopics } = useAuth();

  const [tab, setTab] = useState<"for_you" | "following" | "circles" | "curated">("for_you");
  const [topicFilter, setTopicFilter] = useState<string>("");
  const [searchQ, setSearchQ] = useState<string>(params.get("q") || "");
  const [articles, setArticles] = useState<ArticleCardDTO[]>([]);
  const [collections, setCollections] = useState<CuratedCollectionDTO[]>([]);
  const [topics, setTopics] = useState<Topic[]>([]);
  const [writers, setWriters] = useState<{ user: UserDTO; is_following: boolean }[]>([]);
  const [circles, setCircles] = useState<CircleDTO[]>([]);
  const [loading, setLoading] = useState(true);

  const [pdfSheet, setPdfSheet] = useState<{
    open: boolean;
    articleIds: string[];
    title: string;
  }>({ open: false, articleIds: [], title: "" });

  // Guide new signed-in users through onboarding first so feed curation is personalized
  useEffect(() => {
    if (!authLoading && user && !user.onboarding_completed) {
      router.replace("/onboarding");
    }
  }, [authLoading, user, router]);

  const loadFeed = useCallback(async () => {
    setLoading(true);
    try {
      if (tab === "curated") {
        const res = await apiFetch<{ collections: CuratedCollectionDTO[] }>("/collections");
        setCollections(res.collections || []);
      } else {
        const qs = new URLSearchParams({ tab });
        if (topicFilter) qs.set("topic", topicFilter);
        if (searchQ.trim()) qs.set("q", searchQ.trim());
        const res = await apiFetch<{ articles: ArticleCardDTO[] }>(`/feed?${qs.toString()}`);
        setArticles(res.articles || []);
      }
    } catch {
      setArticles([]);
    } finally {
      setLoading(false);
    }
  }, [tab, topicFilter, searchQ]);

  useEffect(() => {
    loadFeed();
  }, [loadFeed]);

  useEffect(() => {
    apiFetch<{ topics: Topic[] }>("/topics")
      .then((r) => setTopics(r.topics || []))
      .catch(() => {});
    apiFetch<{ writers: { user: UserDTO; is_following: boolean }[] }>("/writers/suggested")
      .then((r) => setWriters(r.writers || []))
      .catch(() => {});
    apiFetch<{ circles: CircleDTO[] }>("/circles")
      .then((r) => setCircles(r.circles || []))
      .catch(() => {});
  }, [user]);

  const toggleSave = async (art: ArticleCardDTO) => {
    if (!user) {
      router.push("/login");
      return;
    }
    const res = await apiFetch<{ bookmarked: boolean }>(`/articles/${art.id}/bookmark`, {
      method: "POST",
    });
    if (res.bookmarked) {
      // Also fetch full content & cache for offline PWA reading
      apiFetch<{ article: ArticleCardDTO }>(`/articles/${art.slug}`)
        .then((d) => saveArticleOffline(d.article))
        .catch(() => saveArticleOffline(art));
    }
    setArticles((prev) =>
      prev.map((a) => (a.id === art.id ? { ...a, is_bookmarked: res.bookmarked } : a))
    );
  };

  const toggleFollowWriter = async (username: string) => {
    if (!user) {
      router.push("/login");
      return;
    }
    const res = await apiFetch<{ following: boolean }>(`/users/${username}/follow`, {
      method: "POST",
    });
    setWriters((prev) =>
      prev.map((w) =>
        w.user.username === username ? { ...w, is_following: res.following } : w
      )
    );
  };

  const toggleBoost = async (art: ArticleCardDTO) => {
    if (!user?.is_admin) return;
    const next = !art.is_featured;
    await apiFetch(`/admin/articles/${art.id}`, {
      method: "PATCH",
      body: JSON.stringify({ is_featured: next }),
    });
    setArticles((prev) =>
      prev.map((a) => (a.id === art.id ? { ...a, is_featured: next } : a))
    );
  };

  return (
    <AppShell onSearch={(q) => setSearchQ(q)}>
      <div className="max-w-7xl mx-auto px-4 sm:px-6 pt-6 sm:pt-8">
        {/* Immediate Admin Command Bar when signed in as platform admin */}
        {user?.is_admin && (
          <div className="mb-6 rounded-2xl bg-[#1C1713] text-[#FAF6EE] px-4 sm:px-5 py-3.5 flex flex-wrap items-center justify-between gap-3 border border-[#B55029]/40">
            <div className="flex items-center gap-2.5 text-sm">
              <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-[#B55029] text-white text-[11px] font-bold uppercase tracking-wider">
                <Shield className="w-3.5 h-3.5" />
                Admin Mode
              </span>
              <span className="text-[#D4CBC0] text-xs sm:text-sm">
                View platform metrics, writer earnings, paid subscriptions &amp; boost stories.
              </span>
            </div>
            <Link
              href="/admin"
              className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#FAF6EE] text-[#1E1914] text-xs sm:text-sm font-bold hover:bg-[#EFE7D6] transition"
            >
              Open Admin Command Center →
            </Link>
          </div>
        )}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
          {/* Left / Center Feed Column */}
          <div className="lg:col-span-8">
            {/* Primary Tabs matching Pages 5 & 14 */}
            <div className="flex items-center gap-2.5 overflow-x-auto pb-2 mb-4 no-scrollbar">
              {[
                { id: "for_you", label: "For you" },
                { id: "following", label: "Following" },
                { id: "circles", label: "Circles" },
                { id: "curated", label: "Curated" },
              ].map((t) => (
                <button
                  key={t.id}
                  type="button"
                  onClick={() => setTab(t.id as typeof tab)}
                  className={`min-h-[42px] px-5 rounded-xl border text-sm font-semibold shrink-0 transition cursor-pointer ${
                    tab === t.id
                      ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914] shadow-xs"
                      : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/45 hover:border-[#1E1914]"
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>

            {/* Topic Filter Strip */}
            {tab !== "curated" && topics.length > 0 && (
              <div className="flex items-center gap-2 overflow-x-auto pb-3 mb-4">
                <button
                  type="button"
                  onClick={() => setTopicFilter("")}
                  className={`px-3.5 py-1.5 rounded-full text-xs font-semibold border shrink-0 cursor-pointer ${
                    topicFilter === ""
                      ? "bg-[#B55029] text-white border-[#B55029]"
                      : "bg-[#FBF8F1] text-[#5C5349] border-[#1E1914]/25 hover:border-[#1E1914]"
                  }`}
                >
                  All topics
                </button>
                {topics.map((t) => (
                  <button
                    key={t.id}
                    type="button"
                    onClick={() => setTopicFilter(topicFilter === t.slug ? "" : t.slug)}
                    className={`px-3.5 py-1.5 rounded-full text-xs font-semibold border shrink-0 cursor-pointer ${
                      topicFilter === t.slug
                        ? "bg-[#B55029] text-white border-[#B55029]"
                        : "bg-[#FBF8F1] text-[#5C5349] border-[#1E1914]/25 hover:border-[#1E1914]"
                    }`}
                  >
                    {t.name}
                  </button>
                ))}
              </div>
            )}

            {/* Personalized curation callout */}
            {tab === "for_you" && user && preferredTopics.length > 0 && !topicFilter && (
              <div className="mb-4 px-4 py-2.5 rounded-xl bg-[#FBF8F1] border border-[#1E1914]/20 flex items-center justify-between gap-2 text-xs text-[#5C5349]">
                <span className="inline-flex items-center gap-1.5">
                  <Sparkles className="w-3.5 h-3.5 text-[#B55029]" />
                  Curated for your interests:{" "}
                  <strong className="text-[#1E1914]">
                    {preferredTopics.map((t) => t.name).join(", ")}
                  </strong>
                </span>
                <Link href="/onboarding" className="text-[#B55029] font-semibold hover:underline shrink-0">
                  Tune
                </Link>
              </div>
            )}

            {/* Curated Collections Tab */}
            {tab === "curated" ? (
              <div className="space-y-4">
                {collections.map((col) => (
                  <div key={col.id} className="tibeb-card p-6">
                    <div className="flex items-start justify-between gap-4 mb-3">
                      <div>
                        <p className="text-xs font-bold uppercase tracking-wider text-[#B55029] mb-1">
                          Curated by {col.curator.display_name} · {col.items.length} essays
                        </p>
                        <h2 className="font-display text-2xl font-bold">{col.title}</h2>
                        <p className="text-sm text-[#5C5349] mt-1">{col.description}</p>
                      </div>
                      <button
                        type="button"
                        onClick={() =>
                          setPdfSheet({
                            open: true,
                            articleIds: col.items.map((it) => it.article_id),
                            title: col.title,
                          })
                        }
                        className="btn-clay !min-h-[42px] shrink-0 text-xs sm:text-sm"
                      >
                        <Download className="w-4 h-4" />
                        PDF Edition
                      </button>
                    </div>
                    <div className="divide-y divide-[#1E1914]/12 mt-4">
                      {col.items.map((it, idx) => (
                        <Link
                          key={it.article_id}
                          href={`/articles/${it.article.slug}`}
                          className="py-3 flex items-baseline justify-between gap-3 group"
                        >
                          <div>
                            <span className="text-xs font-mono text-[#B55029] mr-2">
                              0{idx + 1}
                            </span>
                            <span className="font-display font-bold group-hover:text-[#B55029] transition">
                              {it.article.title}
                            </span>
                            {it.curator_note && (
                              <p className="text-xs italic text-[#5C5349] ml-6 mt-0.5">
                                “{it.curator_note}”
                              </p>
                            )}
                          </div>
                          <span className="text-xs text-[#5C5349] shrink-0">
                            {it.article.reading_time_mins} min
                          </span>
                        </Link>
                      ))}
                    </div>
                  </div>
                ))}
                {!loading && collections.length === 0 && (
                  <div className="tibeb-card p-10 text-center text-[#5C5349]">
                    No curated collections yet.
                  </div>
                )}
              </div>
            ) : loading ? (
              <div className="space-y-4">
                {[1, 2, 3].map((n) => (
                  <div key={n} className="tibeb-card p-6 animate-pulse">
                    <div className="h-3 w-40 bg-[#E8DEC9] rounded mb-3" />
                    <div className="h-7 w-3/4 bg-[#E8DEC9] rounded mb-3" />
                    <div className="h-4 w-full bg-[#E8DEC9] rounded mb-5" />
                    <div className="flex gap-2">
                      <div className="h-10 w-24 bg-[#E8DEC9] rounded-xl" />
                      <div className="h-10 w-32 bg-[#E8DEC9] rounded-xl" />
                    </div>
                  </div>
                ))}
              </div>
            ) : articles.length === 0 ? (
              <div className="tibeb-card p-10 text-center">
                <p className="font-display text-xl font-bold mb-2">Nothing here yet</p>
                <p className="text-sm text-[#5C5349] mb-5">
                  {tab === "following"
                    ? "Follow writers from the sidebar to see their essays here."
                    : tab === "circles"
                    ? "Join a community circle to follow its essays and discussions."
                    : "Try clearing your topic or search filter."}
                </p>
                <button
                  onClick={() => {
                    setTab("for_you");
                    setTopicFilter("");
                    setSearchQ("");
                  }}
                  className="btn-outline"
                >
                  Show all essays
                </button>
              </div>
            ) : (
              <div className="space-y-4">
                {articles.map((art) => (
                  <article key={art.id} className="tibeb-card tibeb-card-interactive p-5 sm:p-6">
                    <div className="flex items-center justify-between gap-2 text-xs sm:text-sm text-[#5C5349] mb-2">
                      <div className="flex flex-wrap items-center gap-2 min-w-0">
                        <Link
                          href={`/u/${art.author.username}`}
                          className="font-semibold text-[#1E1914] hover:text-[#B55029] truncate"
                        >
                          {art.author.display_name}
                        </Link>
                        <span>·</span>
                        <span className="uppercase tracking-wider text-[11px] font-semibold text-[#B55029]">
                          {art.category}
                        </span>
                        <span>·</span>
                        <span>{art.reading_time_mins} min</span>
                        {art.is_featured && (
                          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-[#B55029]/12 text-[#B55029] text-[11px] font-bold">
                            <Star className="w-3 h-3 fill-current" />
                            Staff Pick
                          </span>
                        )}
                        {art.audience === "paid" && (
                          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-[#252E5B]/12 text-[#252E5B] text-[11px] font-bold">
                            <Lock className="w-3 h-3" />
                            Paid
                          </span>
                        )}
                      </div>
                      {user?.is_admin && (
                        <button
                          type="button"
                          onClick={() => toggleBoost(art)}
                          className={`shrink-0 inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-bold border transition cursor-pointer ${
                            art.is_featured
                              ? "bg-[#B55029] text-white border-[#B55029]"
                              : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/30 hover:border-[#B55029]"
                          }`}
                          title="Admin: Toggle Medium-style Staff Pick Boost"
                        >
                          <Star className={`w-3 h-3 ${art.is_featured ? "fill-current" : ""}`} />
                          {art.is_featured ? "Boosted" : "Boost"}
                        </button>
                      )}
                    </div>

                    <Link href={`/articles/${art.slug}`} className="block group">
                      <h2 className="font-display text-2xl sm:text-[1.65rem] font-bold leading-snug text-[#1E1914] group-hover:text-[#B55029] transition">
                        {art.title}
                      </h2>
                      <p className="mt-2 text-[15px] text-[#5C5349] leading-relaxed line-clamp-2">
                        {art.excerpt}
                      </p>
                    </Link>

                    {/* Mobile & Desktop touch-friendly Save + PDF actions (Pages 5 & 14) */}
                    <div className="mt-5 flex flex-wrap items-center gap-2.5">
                      <button
                        type="button"
                        onClick={() => toggleSave(art)}
                        className={`btn-outline !min-h-[42px] !px-4 !text-sm ${
                          art.is_bookmarked
                            ? "!bg-[#1E1914] !text-[#FAF6EE] !border-[#1E1914]"
                            : ""
                        }`}
                      >
                        {art.is_bookmarked ? (
                          <>
                            <BookmarkCheck className="w-4 h-4" />
                            Saved
                          </>
                        ) : (
                          <>
                            <Bookmark className="w-4 h-4" />
                            Save
                          </>
                        )}
                      </button>

                      <button
                        type="button"
                        onClick={() =>
                          setPdfSheet({
                            open: true,
                            articleIds: [art.id],
                            title: art.title,
                          })
                        }
                        className="btn-outline !min-h-[42px] !px-4 !text-sm"
                      >
                        <FileText className="w-4 h-4 text-[#B55029]" />
                        Download PDF
                      </button>

                      {art.topics?.slice(0, 2).map((tp) => (
                        <span
                          key={tp.id}
                          className="hidden sm:inline-block ml-auto first-of-type:ml-auto text-xs px-2.5 py-1 rounded-full bg-[#EFE7D6] text-[#5C5349] font-medium"
                        >
                          {tp.name}
                        </span>
                      ))}
                    </div>
                  </article>
                ))}
              </div>
            )}
          </div>

          {/* Right Sidebar matching Page 14 */}
          <aside className="hidden lg:block lg:col-span-4 space-y-5 sticky top-24">
            <div className="tibeb-card p-5">
              <h3 className="font-display text-lg font-bold mb-4">Writers to follow</h3>
              <div className="space-y-3.5">
                {writers.map((w) => (
                  <div key={w.user.id} className="flex items-center justify-between gap-3">
                    <Link
                      href={`/u/${w.user.username}`}
                      className="flex items-center gap-2.5 min-w-0 group"
                    >
                      <UserAvatar name={w.user.display_name} size="sm" tone="clay" />
                      <div className="min-w-0">
                        <p className="text-sm font-semibold truncate group-hover:text-[#B55029]">
                          {w.user.display_name}
                        </p>
                        <p className="text-xs text-[#5C5349] truncate">@{w.user.username}</p>
                      </div>
                    </Link>
                    <button
                      type="button"
                      onClick={() => toggleFollowWriter(w.user.username)}
                      className={`min-h-[36px] px-3.5 rounded-lg border text-xs font-semibold cursor-pointer transition ${
                        w.is_following
                          ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                          : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/50 hover:border-[#1E1914]"
                      }`}
                    >
                      {w.is_following ? "Following" : "Follow"}
                    </button>
                  </div>
                ))}
              </div>
            </div>

            <div className="tibeb-card p-5">
              <div className="flex items-center justify-between mb-3">
                <h3 className="font-display text-lg font-bold">Your circles</h3>
                <Link href="/circles" className="text-xs font-semibold text-[#B55029] hover:underline">
                  All circles
                </Link>
              </div>
              <div className="space-y-2.5">
                {circles.slice(0, 4).map((ci) => (
                  <Link
                    key={ci.id}
                    href={`/circles?circle=${ci.slug}`}
                    className="flex items-center gap-3 p-2 -mx-2 rounded-xl hover:bg-[#EFE7D6] transition"
                  >
                    <span
                      className="w-9 h-9 rounded-lg text-xs font-bold text-white flex items-center justify-center shrink-0"
                      style={{ backgroundColor: ci.accent_color || "#252E5B" }}
                    >
                      {ci.initials}
                    </span>
                    <div className="min-w-0">
                      <p className="text-sm font-semibold truncate">{ci.name}</p>
                      <p className="text-xs text-[#5C5349]">
                        {ci.members_count} members · {ci.channels?.length || 0} channels
                      </p>
                    </div>
                  </Link>
                ))}
              </div>
            </div>

            <div className="rounded-2xl bg-[#252E5B] text-[#FAF6EE] p-5 shadow-md">
              <div className="flex items-center gap-2 text-[#E39A76] text-xs font-bold uppercase tracking-wider mb-1.5">
                <Layers className="w-4 h-4" />
                Personal Press
              </div>
              <h3 className="font-display text-xl font-bold mb-1.5">
                Design your own PDF edition
              </h3>
              <p className="text-xs text-[#D4DACB] leading-relaxed mb-4">
                Create custom print templates and bundle any essays from your Library into one
                magazine-grade PDF newsletter.
              </p>
              <Link
                href="/studio/templates"
                className="inline-flex items-center justify-center w-full min-h-[42px] rounded-xl bg-[#FAF6EE] text-[#1E1914] font-semibold text-sm hover:bg-white transition"
              >
                Open PDF Studio
              </Link>
            </div>
          </aside>
        </div>
      </div>

      <PDFDownloadSheet
        open={pdfSheet.open}
        onClose={() => setPdfSheet((p) => ({ ...p, open: false }))}
        articleIds={pdfSheet.articleIds}
        defaultTitle={pdfSheet.title}
      />
    </AppShell>
  );
}

export default function FeedPage() {
  return (
    <Suspense fallback={<div className="min-h-dvh bg-[#F6F0E4]" />}>
      <FeedInner />
    </Suspense>
  );
}
