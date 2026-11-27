"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import {
  ArrowLeft,
  Bookmark,
  BookmarkCheck,
  Check,
  Download,
  Heart,
  Highlighter,
  Loader2,
  Lock,
  Sparkles,
  Star,
  Trash2,
  Unlock,
  WifiOff,
} from "lucide-react";
import { apiFetch, downloadPDFBlob } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  getOfflineArticleBySlug,
  isArticleSavedOffline,
  removeArticleOffline,
  saveArticleOffline,
} from "@/lib/offline";
import {
  ArticleCardDTO,
  CircleDTO,
  CommentNodeDTO,
  Highlight,
  PDFTemplateDTO,
  WriterSubscriptionDTO,
  WriterSubscriptionPlanDTO,
} from "@/lib/types";
import { AppShell } from "@/components/AppShell";
import { CommentTree } from "@/components/CommentTree";
import { PDFDownloadSheet } from "@/components/PDFDownloadSheet";
import { SubscribePaywallCard } from "@/components/SubscribePaywallCard";
import { UserAvatar } from "@/components/TibebBrand";

export default function ArticleDetailPage() {
  const params = useParams();
  const slug = String(params.slug || "");
  const router = useRouter();
  const { user } = useAuth();

  const [article, setArticle] = useState<ArticleCardDTO | null>(null);
  const [circle, setCircle] = useState<CircleDTO | null>(null);
  const [isFollowing, setIsFollowing] = useState(false);
  const [isCircleMember, setIsCircleMember] = useState(false);
  const [writerPlan, setWriterPlan] = useState<WriterSubscriptionPlanDTO | null>(null);
  const [readerSub, setReaderSub] = useState<WriterSubscriptionDTO | null>(null);
  const [highlights, setHighlights] = useState<Highlight[]>([]);
  const [comments, setComments] = useState<CommentNodeDTO[]>([]);
  const [templates, setTemplates] = useState<PDFTemplateDTO[]>([]);
  const [selectedTpl, setSelectedTpl] = useState("");
  const [includeCover, setIncludeCover] = useState(true);
  const [downloading, setDownloading] = useState(false);
  const [offlineSaved, setOfflineSaved] = useState(false);
  const [isOfflineMode, setIsOfflineMode] = useState(false);
  const [loading, setLoading] = useState(true);

  const [mobilePdfOpen, setMobilePdfOpen] = useState(false);
  const [hlText, setHlText] = useState("");
  const [hlNote, setHlNote] = useState("");
  const [hlOpen, setHlOpen] = useState(false);

  const loadComments = useCallback(async (articleId: string) => {
    try {
      const res = await apiFetch<{ comments: CommentNodeDTO[] }>(
        `/articles/${articleId}/comments`
      );
      setComments(res.comments || []);
    } catch {}
  }, []);

  const loadArticle = useCallback(() => {
    setLoading(true);
    apiFetch<{
      article: ArticleCardDTO;
      circle: CircleDTO | null;
      is_following_author: boolean;
      is_circle_member: boolean;
      highlights: Highlight[];
      writer_plan?: WriterSubscriptionPlanDTO | null;
      reader_subscription?: WriterSubscriptionDTO | null;
    }>(`/articles/${slug}`)
      .then((res) => {
        setArticle(res.article);
        setCircle(res.circle);
        setIsFollowing(res.is_following_author);
        setIsCircleMember(res.is_circle_member);
        setHighlights(res.highlights || []);
        setWriterPlan(res.writer_plan || null);
        setReaderSub(res.reader_subscription || null);
        setOfflineSaved(isArticleSavedOffline(res.article.id));
        setIsOfflineMode(false);
        loadComments(res.article.id);
      })
      .catch(() => {
        const cached = getOfflineArticleBySlug(slug);
        if (cached) {
          setArticle(cached);
          setOfflineSaved(true);
          setIsOfflineMode(true);
        }
      })
      .finally(() => setLoading(false));
  }, [slug, loadComments]);

  useEffect(() => {
    loadArticle();

    apiFetch<{ templates: PDFTemplateDTO[] }>("/pdf-templates")
      .then((res) => {
        setTemplates(res.templates || []);
        if (res.templates?.length) setSelectedTpl(res.templates[0].id);
      })
      .catch(() => {});
  }, [loadArticle]);

  const handleSidebarDownload = async () => {
    if (!article) return;
    setDownloading(true);
    try {
      await downloadPDFBlob(
        "/newsletters/export",
        {
          title: article.title,
          article_ids: [article.id],
          template_id: selectedTpl || undefined,
          include_cover: includeCover,
        },
        `${article.slug}.pdf`
      );
    } finally {
      setDownloading(false);
    }
  };

  const toggleOffline = () => {
    if (!article) return;
    if (offlineSaved) {
      removeArticleOffline(article.id);
      setOfflineSaved(false);
    } else {
      saveArticleOffline(article);
      setOfflineSaved(true);
    }
  };

  const toggleReact = async () => {
    if (!user || !article) return router.push("/login");
    const res = await apiFetch<{ reacted: boolean }>(`/articles/${article.id}/react`, {
      method: "POST",
    });
    setArticle({
      ...article,
      is_reacted: res.reacted,
      reactions_count: article.reactions_count + (res.reacted ? 1 : -1),
    });
  };

  const toggleBookmark = async () => {
    if (!user || !article) return router.push("/login");
    const res = await apiFetch<{ bookmarked: boolean }>(`/articles/${article.id}/bookmark`, {
      method: "POST",
    });
    if (res.bookmarked) {
      saveArticleOffline(article);
      setOfflineSaved(true);
    }
    setArticle({ ...article, is_bookmarked: res.bookmarked });
  };

  const toggleFollow = async () => {
    if (!user || !article) return router.push("/login");
    const res = await apiFetch<{ following: boolean }>(
      `/users/${article.author.username}/follow`,
      { method: "POST" }
    );
    setIsFollowing(res.following);
  };

  const toggleJoinCircle = async () => {
    if (!user || !circle) return router.push("/login");
    const res = await apiFetch<{ is_member: boolean }>(`/circles/${circle.slug}/join`, {
      method: "POST",
    });
    setIsCircleMember(res.is_member);
  };

  const captureSelectionForHighlight = () => {
    const sel = window.getSelection()?.toString().trim() || "";
    if (sel.length >= 3) setHlText(sel);
    setHlOpen(true);
  };

  const saveHighlight = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user || !article || !hlText.trim()) return;
    const res = await apiFetch<{ highlight: Highlight }>(`/articles/${article.id}/highlights`, {
      method: "POST",
      body: JSON.stringify({ selected_text: hlText.trim(), note: hlNote.trim() }),
    });
    setHighlights((prev) => [res.highlight, ...prev]);
    setHlText("");
    setHlNote("");
    setHlOpen(false);
  };

  const deleteHighlight = async (hid: string) => {
    if (!article) return;
    await apiFetch(`/articles/${article.id}/highlights/${hid}`, { method: "DELETE" });
    setHighlights((prev) => prev.filter((h) => h.id !== hid));
  };

  const toggleAuthorPaywall = async () => {
    if (!article) return;
    const next = article.audience === "paid" ? "free" : "paid";
    const res = await apiFetch<{ article: ArticleCardDTO }>(`/articles/${article.id}/audience`, {
      method: "PATCH",
      body: JSON.stringify({ audience: next }),
    });
    setArticle((prev) => (prev ? { ...prev, audience: res.article.audience } : prev));
  };

  const toggleAdminBoost = async () => {
    if (!article || !user?.is_admin) return;
    const next = !article.is_featured;
    await apiFetch(`/admin/articles/${article.id}`, {
      method: "PATCH",
      body: JSON.stringify({ is_featured: next }),
    });
    setArticle((prev) => (prev ? { ...prev, is_featured: next } : prev));
  };

  if (loading) {
    return (
      <AppShell>
        <div className="max-w-5xl mx-auto px-4 py-12 animate-pulse space-y-4">
          <div className="h-4 w-32 bg-[#E8DEC9] rounded" />
          <div className="h-12 w-3/4 bg-[#E8DEC9] rounded" />
          <div className="h-64 w-full bg-[#E8DEC9] rounded-xl" />
        </div>
      </AppShell>
    );
  }

  if (!article) {
    return (
      <AppShell>
        <div className="max-w-xl mx-auto px-4 py-16 text-center">
          <h1 className="font-display text-3xl font-bold mb-3">Essay not found</h1>
          <Link href="/feed" className="btn-clay">
            Back to feed
          </Link>
        </div>
      </AppShell>
    );
  }

  return (
    <AppShell>
      <div className="max-w-7xl mx-auto px-4 sm:px-6 pt-6 sm:pt-10">
        <div className="mb-5 flex items-center justify-between">
          <Link
            href="/feed"
            className="inline-flex items-center gap-1.5 text-sm font-semibold text-[#5C5349] hover:text-[#1E1914] underline underline-offset-4"
          >
            <ArrowLeft className="w-4 h-4" />
            Back
          </Link>
          {isOfflineMode && (
            <span className="inline-flex items-center gap-1.5 text-xs font-semibold px-3 py-1 rounded-full bg-[#252E5B] text-[#FAF6EE]">
              <WifiOff className="w-3.5 h-3.5" />
              Reading offline copy
            </span>
          )}
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
          {/* Main Essay Reading Column (Page 6 & Page 13) */}
          <article className="lg:col-span-8">
            <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
              <div className="flex flex-wrap items-center gap-2">
                <p className="text-xs font-bold uppercase tracking-[0.15em] text-[#B55029]">
                  {article.category} · {article.reading_time_mins} MIN READ
                </p>
                {article.is_featured && (
                  <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-[#B55029]/12 text-[#B55029] text-[11px] font-bold">
                    <Star className="w-3 h-3 fill-current" />
                    Staff Pick
                  </span>
                )}
                {article.audience === "paid" && (
                  <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-[#252E5B]/12 text-[#252E5B] text-[11px] font-bold">
                    <Lock className="w-3 h-3" />
                    Paid Subscribers
                  </span>
                )}
              </div>

              <div className="flex items-center gap-2">
                {user && (user.id === article.author.id || user.is_admin) && (
                  <button
                    type="button"
                    onClick={toggleAuthorPaywall}
                    className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border text-xs font-semibold cursor-pointer transition ${
                      article.audience === "paid"
                        ? "bg-[#252E5B] text-[#FAF6EE] border-[#252E5B]"
                        : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/30 hover:border-[#252E5B]"
                    }`}
                    title="Put behind paywall or make free anytime"
                  >
                    {article.audience === "paid" ? (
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
                )}
                {user?.is_admin && (
                  <button
                    type="button"
                    onClick={toggleAdminBoost}
                    className={`inline-flex items-center gap-1 px-3 py-1.5 rounded-xl border text-xs font-bold cursor-pointer transition ${
                      article.is_featured
                        ? "bg-[#B55029] text-white border-[#B55029]"
                        : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/30 hover:border-[#B55029]"
                    }`}
                  >
                    <Star className={`w-3.5 h-3.5 ${article.is_featured ? "fill-current" : ""}`} />
                    {article.is_featured ? "Boosted" : "Boost"}
                  </button>
                )}
              </div>
            </div>

            <h1 className="font-display text-3xl sm:text-5xl font-bold leading-[1.08] tracking-tight text-[#1E1914]">
              {article.title}
            </h1>

            {article.subtitle && (
              <p className="mt-4 font-reading text-xl text-[#5C5349] leading-relaxed">
                {article.subtitle}
              </p>
            )}

            {/* Author Bar (Page 13) */}
            <div className="mt-6 pb-6 border-b border-[#1E1914]/15 flex flex-wrap items-center justify-between gap-4">
              <Link href={`/u/${article.author.username}`} className="flex items-center gap-3">
                <UserAvatar
                  name={article.author.display_name}
                  avatarUrl={article.author.avatar_url}
                  size="md"
                  tone="clay"
                />
                <div>
                  <p className="font-semibold text-[#1E1914] leading-tight">
                    {article.author.display_name}
                  </p>
                  <p className="text-xs text-[#5C5349] mt-0.5">
                    Published{" "}
                    {new Date(article.published_at || article.created_at).toLocaleDateString(
                      undefined,
                      { month: "short", day: "numeric", year: "numeric" }
                    )}
                  </p>
                </div>
              </Link>

              <div className="flex items-center gap-2.5">
                {user?.id !== article.author.id && (
                  <button
                    onClick={toggleFollow}
                    className={`btn-outline !min-h-[40px] !px-4 !text-sm ${
                      isFollowing ? "!bg-[#1E1914] !text-[#FAF6EE]" : ""
                    }`}
                  >
                    {isFollowing ? "Following" : "Follow"}
                  </button>
                )}
                {circle && (
                  <button
                    onClick={toggleJoinCircle}
                    className="btn-ink !min-h-[40px] !px-4 !text-sm"
                  >
                    {isCircleMember ? "In circle" : "Join the circle"}
                  </button>
                )}
              </div>
            </div>

            {article.cover_image_url && (
              <img
                src={article.cover_image_url}
                alt={article.title}
                className="w-full max-h-[440px] object-cover rounded-2xl border border-[#1E1914]/15 my-7"
              />
            )}

            {/* Essay Body */}
            <div className="relative">
              <div
                className={`tibeb-prose mt-7 ${article.is_paywalled ? "max-h-[340px] overflow-hidden" : ""}`}
                dangerouslySetInnerHTML={{
                  __html:
                    article.content_html ||
                    `<p>${article.excerpt}</p>`,
                }}
              />
              {article.is_paywalled && (
                <div className="pointer-events-none h-28 -mt-28 relative z-[5] bg-gradient-to-b from-transparent to-[#F6F0E4]" />
              )}
            </div>

            {article.is_paywalled && writerPlan && (
              <div className="mt-4 mb-10">
                <SubscribePaywallCard
                  writer={article.author}
                  plan={writerPlan}
                  subscription={readerSub}
                  sourceArticleId={article.id}
                  variant="paywall"
                  onSubscribed={loadArticle}
                />
              </div>
            )}

            {/* Reader Engagement & Highlight Toolbar */}
            <div className="mt-10 py-4 border-y border-[#1E1914]/15 flex flex-wrap items-center gap-2.5">
              <button
                onClick={toggleReact}
                className={`btn-outline !min-h-[42px] !px-4 !text-sm ${
                  article.is_reacted ? "!border-[#B55029] !text-[#B55029]" : ""
                }`}
              >
                <Heart className={`w-4 h-4 ${article.is_reacted ? "fill-[#B55029]" : ""}`} />
                {article.reactions_count}
              </button>

              <button
                onClick={toggleBookmark}
                className={`btn-outline !min-h-[42px] !px-4 !text-sm ${
                  article.is_bookmarked ? "!bg-[#1E1914] !text-[#FAF6EE]" : ""
                }`}
              >
                {article.is_bookmarked ? (
                  <BookmarkCheck className="w-4 h-4" />
                ) : (
                  <Bookmark className="w-4 h-4" />
                )}
                {article.is_bookmarked ? "Saved" : "Save"}
              </button>

              <button
                onClick={toggleOffline}
                className={`btn-outline !min-h-[42px] !px-4 !text-sm ${
                  offlineSaved ? "!border-[#252E5B] !text-[#252E5B]" : ""
                }`}
              >
                <Check className="w-4 h-4" />
                {offlineSaved ? "Offline ready" : "Save offline"}
              </button>

              {user && (
                <button
                  onClick={captureSelectionForHighlight}
                  className="btn-outline !min-h-[42px] !px-4 !text-sm"
                >
                  <Highlighter className="w-4 h-4 text-[#B55029]" />
                  Highlight quote
                </button>
              )}

              <button
                onClick={() => setMobilePdfOpen(true)}
                className="lg:hidden btn-clay !min-h-[42px] !px-4 !text-sm ml-auto"
              >
                <Download className="w-4 h-4" />
                PDF
              </button>
            </div>

            {/* Highlight Capture Panel */}
            {hlOpen && user && (
              <form onSubmit={saveHighlight} className="tibeb-card p-5 mt-5 space-y-3">
                <p className="text-xs font-bold uppercase tracking-wider text-[#B55029]">
                  Save a quote & note (included in your PDF exports!)
                </p>
                <textarea
                  required
                  rows={2}
                  value={hlText}
                  onChange={(e) => setHlText(e.target.value)}
                  placeholder="Paste or select a favorite sentence from the essay…"
                  className="tibeb-input !min-h-[72px]"
                />
                <input
                  value={hlNote}
                  onChange={(e) => setHlNote(e.target.value)}
                  placeholder="Optional margin note…"
                  className="tibeb-input"
                />
                <div className="flex items-center gap-2 justify-end">
                  <button
                    type="button"
                    onClick={() => setHlOpen(false)}
                    className="btn-outline !min-h-[40px]"
                  >
                    Cancel
                  </button>
                  <button type="submit" className="btn-clay !min-h-[40px]">
                    Save highlight
                  </button>
                </div>
              </form>
            )}

            {/* Saved Highlights */}
            {highlights.length > 0 && (
              <section className="mt-8">
                <h2 className="font-display text-xl font-bold mb-3">Your highlights</h2>
                <div className="space-y-3">
                  {highlights.map((h) => (
                    <div
                      key={h.id}
                      className="bg-[#FBF8F1] border-l-4 border-[#B55029] rounded-r-xl p-4 flex items-start justify-between gap-3"
                    >
                      <div>
                        <p className="font-reading italic text-base">“{h.selected_text}”</p>
                        {h.note && <p className="text-xs text-[#5C5349] mt-1.5">Note: {h.note}</p>}
                      </div>
                      {user?.id === h.user_id && (
                        <button
                          onClick={() => deleteHighlight(h.id)}
                          className="p-2 text-[#5C5349] hover:text-red-700 cursor-pointer"
                          aria-label="Remove highlight"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      )}
                    </div>
                  ))}
                </div>
              </section>
            )}

            {/* Threaded Article Discussion */}
            {!isOfflineMode && (
              <section className="mt-12">
                <h2 className="font-display text-2xl font-bold mb-4">Discussion</h2>
                <CommentTree
                  comments={comments}
                  postEndpoint={`/articles/${article.id}/comments`}
                  onChanged={() => loadComments(article.id)}
                  placeholder="Share a reflection or question on this essay…"
                />
              </section>
            )}
          </article>

          {/* Desktop Right Sidebar (Matching Page 13) */}
          <aside className="hidden lg:block lg:col-span-4 space-y-5 sticky top-24">
            <div className="tibeb-card p-6">
              <h2 className="font-display text-xl font-bold">Download as PDF</h2>
              <p className="text-xs text-[#5C5349] mt-0.5 mb-4">Choose one of your templates</p>

              <div className="space-y-2.5 mb-4 max-h-60 overflow-y-auto">
                {templates.map((tpl) => {
                  const active = selectedTpl === tpl.id;
                  return (
                    <button
                      key={tpl.id}
                      type="button"
                      onClick={() => setSelectedTpl(tpl.id)}
                      className={`w-full text-left px-4 py-3 rounded-xl border text-sm font-semibold transition flex items-center justify-between cursor-pointer ${
                        active
                          ? "border-[#B55029] bg-[#FFFDF9] ring-2 ring-[#B55029]/15"
                          : "border-[#1E1914]/45 bg-[#FBF8F1] hover:border-[#1E1914]"
                      }`}
                    >
                      <span>{tpl.name}</span>
                      <span
                        className="w-3 h-3 rounded-full"
                        style={{ backgroundColor: tpl.config_json?.accent_color || "#B55029" }}
                      />
                    </button>
                  );
                })}
              </div>

              <label className="flex items-center gap-2.5 text-sm text-[#1E1914] mb-4 cursor-pointer select-none">
                <input
                  type="checkbox"
                  checked={includeCover}
                  onChange={(e) => setIncludeCover(e.target.checked)}
                  className="w-4 h-4 accent-[#B55029]"
                />
                Include cover page
              </label>

              <button
                onClick={handleSidebarDownload}
                disabled={downloading}
                className="btn-clay w-full"
              >
                {downloading ? (
                  <>
                    <Loader2 className="w-4 h-4 animate-spin" />
                    Building PDF…
                  </>
                ) : (
                  <>
                    <Download className="w-4 h-4" />
                    Download PDF
                  </>
                )}
              </button>

              <div className="mt-3 text-center">
                <Link
                  href="/studio/templates"
                  className="inline-flex items-center gap-1 text-xs font-semibold text-[#B55029] underline underline-offset-4"
                >
                  <Sparkles className="w-3.5 h-3.5" />
                  Customise templates
                </Link>
              </div>
            </div>

            {circle && (
              <div className="rounded-2xl bg-[#252E5B] text-[#FAF6EE] p-6 shadow-md">
                <h3 className="font-display text-xl font-bold mb-1.5">{circle.name}</h3>
                <p className="text-sm text-[#D4DACB] leading-relaxed mb-5">{circle.description}</p>
                <Link
                  href={`/circles?circle=${circle.slug}`}
                  className="inline-flex items-center justify-center w-full min-h-[44px] rounded-xl bg-[#FAF6EE] text-[#1E1914] font-semibold text-sm hover:bg-white transition"
                >
                  {isCircleMember ? "Open circle" : "Join free"}
                </Link>
              </div>
            )}
          </aside>
        </div>
      </div>

      {/* Mobile Slide-Up PDF Sheet (Page 6) */}
      <PDFDownloadSheet
        open={mobilePdfOpen}
        onClose={() => setMobilePdfOpen(false)}
        articleIds={[article.id]}
        defaultTitle={article.title}
      />
    </AppShell>
  );
}
