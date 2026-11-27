"use client";

import React, { Suspense, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { ImagePlus, Loader2, SlidersHorizontal, X } from "lucide-react";
import { apiFetch, uploadImageFile } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { ArticleCardDTO, CircleDTO, PDFTemplateDTO, Topic } from "@/lib/types";
import { RichEditor } from "@/components/RichEditor";
import { TibebBorderBand } from "@/components/TibebBrand";

function EditorInner() {
  const router = useRouter();
  const params = useSearchParams();
  const editId = params.get("id");
  const { user, loading: authLoading } = useAuth();

  const [articleId, setArticleId] = useState<string | null>(editId);
  const [title, setTitle] = useState("");
  const [subtitle, setSubtitle] = useState("");
  const [category, setCategory] = useState("ESSAY");
  const [coverUrl, setCoverUrl] = useState("");
  const [contentJSON, setContentJSON] = useState<Record<string, unknown>>({
    type: "doc",
    content: [{ type: "paragraph" }],
  });
  const [contentHTML, setContentHTML] = useState("");
  const [audience, setAudience] = useState<"free" | "paid" | "circle">("free");
  const [defaultTemplateId, setDefaultTemplateId] = useState("");
  const [circleId, setCircleId] = useState("");
  const [shareToCircle, setShareToCircle] = useState(true);
  const [scheduleAt, setScheduleAt] = useState("");
  const [selectedTopicIds, setSelectedTopicIds] = useState<string[]>([]);

  const [topics, setTopics] = useState<Topic[]>([]);
  const [templates, setTemplates] = useState<PDFTemplateDTO[]>([]);
  const [circles, setCircles] = useState<CircleDTO[]>([]);
  const [saveState, setSaveState] = useState<"idle" | "saving" | "saved">("idle");
  const [publishing, setPublishing] = useState(false);
  const [loadedInitial, setLoadedInitial] = useState(!editId);
  const [mobileSettingsOpen, setMobileSettingsOpen] = useState(false);
  const coverRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!authLoading && !user) router.replace("/login");
  }, [authLoading, user, router]);

  useEffect(() => {
    apiFetch<{ topics: Topic[] }>("/topics").then((r) => setTopics(r.topics || [])).catch(() => {});
    apiFetch<{ templates: PDFTemplateDTO[] }>("/pdf-templates")
      .then((r) => {
        setTemplates(r.templates || []);
        if (r.templates?.length && !defaultTemplateId) setDefaultTemplateId(r.templates[0].id);
      })
      .catch(() => {});
    apiFetch<{ circles: CircleDTO[] }>("/circles")
      .then((r) => setCircles(r.circles || []))
      .catch(() => {});
  }, [defaultTemplateId]);

  useEffect(() => {
    if (!editId) return;
    apiFetch<{ article: ArticleCardDTO }>(`/articles/${editId}`)
      .then((res) => {
        const a = res.article;
        setArticleId(a.id);
        setTitle(a.title);
        setSubtitle(a.subtitle || "");
        setCategory(a.category || "ESSAY");
        setCoverUrl(a.cover_image_url || "");
        if (a.content_json) setContentJSON(a.content_json);
        setContentHTML(a.content_html || "");
        setAudience(a.audience || "free");
        setDefaultTemplateId(a.default_template_id || "");
        setCircleId(a.circle_id || "");
        setSelectedTopicIds((a.topics || []).map((t) => t.id));
        setLoadedInitial(true);
      })
      .catch(() => setLoadedInitial(true));
  }, [editId]);

  const persist = async (status: "draft" | "published" | "scheduled") => {
    setSaveState("saving");
    const payload = {
      title: title.trim() || "Untitled draft",
      subtitle: subtitle.trim(),
      category: category.trim() || "ESSAY",
      cover_image_url: coverUrl,
      content_json: contentJSON,
      content_html: contentHTML,
      status,
      audience,
      default_template_id: defaultTemplateId || null,
      circle_id: circleId || null,
      topic_ids: selectedTopicIds,
      scheduled_at: status === "scheduled" && scheduleAt ? new Date(scheduleAt).toISOString() : null,
      share_to_circle: shareToCircle,
    };

    if (!articleId) {
      const res = await apiFetch<{ article: ArticleCardDTO }>("/articles", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      setArticleId(res.article.id);
      setSaveState("saved");
      return res.article;
    } else {
      const res = await apiFetch<{ article: ArticleCardDTO }>(`/articles/${articleId}`, {
        method: "PATCH",
        body: JSON.stringify(payload),
      });
      setSaveState("saved");
      return res.article;
    }
  };

  const handlePublish = async () => {
    setPublishing(true);
    try {
      const status = scheduleAt ? "scheduled" : "published";
      const art = await persist(status);
      if (status === "published") {
        router.push(`/articles/${art.slug}`);
      } else {
        router.push("/studio");
      }
    } catch (e) {
      alert(e instanceof Error ? e.message : "Could not publish essay");
    } finally {
      setPublishing(false);
    }
  };

  const handleCoverUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    const url = await uploadImageFile(file);
    setCoverUrl(url);
  };

  const settingsContent = (
    <div className="space-y-5">
      <h2 className="font-display text-xl font-bold">Publish settings</h2>

      <div>
        <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-2">
          Category
        </label>
        <input
          value={category}
          onChange={(e) => setCategory(e.target.value)}
          className="tibeb-input !min-h-[40px] !text-sm"
          placeholder="ESSAY"
        />
      </div>

      <div>
        <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-2">
          Audience
        </label>
        <div className="space-y-2">
          {[
            { id: "free", label: "Free for everyone" },
            { id: "paid", label: "Paid subscribers only (Paywall)" },
            { id: "circle", label: "Circle members" },
          ].map((opt) => (
            <label key={opt.id} className="flex items-center gap-2.5 text-sm cursor-pointer">
              <input
                type="radio"
                name="audience"
                checked={audience === opt.id}
                onChange={() => setAudience(opt.id as "free" | "paid" | "circle")}
                className="accent-[#B55029] w-4 h-4"
              />
              {opt.label}
            </label>
          ))}
        </div>
      </div>

      <div>
        <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-2">
          Topics
        </label>
        <div className="flex flex-wrap gap-1.5">
          {topics.map((t) => {
            const active = selectedTopicIds.includes(t.id);
            return (
              <button
                key={t.id}
                type="button"
                onClick={() =>
                  setSelectedTopicIds((prev) =>
                    active ? prev.filter((x) => x !== t.id) : [...prev, t.id]
                  )
                }
                className={`px-3 py-1 rounded-full text-xs font-semibold border cursor-pointer ${
                  active
                    ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                    : "bg-[#FBF8F1] text-[#5C5349] border-[#1E1914]/30"
                }`}
              >
                {t.name}
              </button>
            );
          })}
        </div>
      </div>

      <div>
        <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-1.5">
          Default PDF template
        </label>
        <select
          value={defaultTemplateId}
          onChange={(e) => setDefaultTemplateId(e.target.value)}
          className="tibeb-input !min-h-[42px] !text-sm"
        >
          {templates.map((t) => (
            <option key={t.id} value={t.id}>
              {t.name}
            </option>
          ))}
        </select>
      </div>

      <div>
        <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-1.5">
          Circle
        </label>
        <select
          value={circleId}
          onChange={(e) => setCircleId(e.target.value)}
          className="tibeb-input !min-h-[42px] !text-sm"
        >
          <option value="">None</option>
          {circles.map((ci) => (
            <option key={ci.id} value={ci.id}>
              {ci.name}
            </option>
          ))}
        </select>
        {circleId && (
          <label className="flex items-center gap-2 text-xs text-[#5C5349] mt-2 cursor-pointer">
            <input
              type="checkbox"
              checked={shareToCircle}
              onChange={(e) => setShareToCircle(e.target.checked)}
              className="accent-[#B55029]"
            />
            Share to the circle when published
          </label>
        )}
      </div>

      <div>
        <label className="block text-xs font-bold uppercase tracking-wider text-[#5C5349] mb-1.5">
          Schedule (leave blank to publish now)
        </label>
        <input
          type="datetime-local"
          value={scheduleAt}
          onChange={(e) => setScheduleAt(e.target.value)}
          className="tibeb-input !min-h-[42px] !text-sm"
        />
      </div>
    </div>
  );

  return (
    <div className="min-h-dvh bg-[#F6F0E4] flex flex-col">
      {/* Top Bar matching Pages 9 & 12 */}
      <header className="sticky top-0 z-40 bg-[#F6F0E4]/95 backdrop-blur-md">
        <div className="px-4 sm:px-6 h-16 flex items-center justify-between gap-3">
          <div className="flex items-center gap-4">
            <Link
              href="/studio"
              className="text-sm font-semibold underline underline-offset-4 text-[#1E1914]"
            >
              Back
            </Link>
            <span className="text-xs sm:text-sm text-[#5C5349]">
              {saveState === "saving"
                ? "Saving draft…"
                : saveState === "saved"
                ? "Draft · saved"
                : "Draft"}
            </span>
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => setMobileSettingsOpen(true)}
              className="lg:hidden btn-outline !min-h-[40px] !px-3"
              aria-label="Publish settings"
            >
              <SlidersHorizontal className="w-4 h-4" />
            </button>
            <button
              type="button"
              onClick={() => persist("draft")}
              className="btn-outline !min-h-[40px] !px-4 !text-sm"
            >
              Save draft
            </button>
            <button
              type="button"
              disabled={publishing}
              onClick={handlePublish}
              className="btn-clay !min-h-[40px] !px-5 !text-sm"
            >
              {publishing ? (
                <Loader2 className="w-4 h-4 animate-spin" />
              ) : scheduleAt ? (
                "Schedule"
              ) : (
                "Publish"
              )}
            </button>
          </div>
        </div>
        <TibebBorderBand height={9} />
      </header>

      <div className="flex-1 grid grid-cols-1 lg:grid-cols-12">
        {/* Left Calm Editor Canvas */}
        <div className="lg:col-span-8 xl:col-span-9 px-5 sm:px-12 py-8 sm:py-10 pb-28 max-w-4xl w-full mx-auto">
          <div className="mb-4">
            {coverUrl ? (
              <div className="relative mb-5">
                <img
                  src={coverUrl}
                  alt="Cover"
                  className="w-full max-h-64 object-cover rounded-2xl border border-[#1E1914]/20"
                />
                <button
                  type="button"
                  onClick={() => setCoverUrl("")}
                  className="absolute top-3 right-3 bg-[#1E1914]/80 text-white p-1.5 rounded-full cursor-pointer"
                >
                  <X className="w-4 h-4" />
                </button>
              </div>
            ) : (
              <button
                type="button"
                onClick={() => coverRef.current?.click()}
                className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#5C5349] hover:text-[#B55029] mb-4 cursor-pointer"
              >
                <ImagePlus className="w-4 h-4" />
                Add cover image
              </button>
            )}
            <input
              ref={coverRef}
              type="file"
              accept="image/*"
              className="hidden"
              onChange={handleCoverUpload}
            />
          </div>

          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Title"
            className="w-full bg-transparent font-display text-4xl sm:text-5xl font-bold text-[#1E1914] placeholder:text-[#7D7266] focus:outline-none mb-3"
          />

          <input
            value={subtitle}
            onChange={(e) => setSubtitle(e.target.value)}
            placeholder="Add a brief subtitle (optional)…"
            className="w-full bg-transparent font-reading text-xl text-[#5C5349] placeholder:text-[#968A7D] focus:outline-none mb-6"
          />

          {loadedInitial && (
            <RichEditor
              initialContent={contentJSON}
              onChange={(json, html) => {
                setContentJSON(json);
                setContentHTML(html);
              }}
            />
          )}
        </div>

        {/* Desktop Right Publish Settings Sidebar (Page 9) */}
        <aside className="hidden lg:block lg:col-span-4 xl:col-span-3 border-l border-[#1E1914]/20 bg-[#FBF8F1]/60 p-6">
          {settingsContent}
        </aside>
      </div>

      {/* Mobile Settings Sheet */}
      {mobileSettingsOpen && (
        <div
          className="lg:hidden fixed inset-0 z-50 bg-black/50 flex items-end"
          onClick={() => setMobileSettingsOpen(false)}
        >
          <div
            className="w-full max-h-[82dvh] overflow-y-auto bg-[#FBF8F1] rounded-t-3xl p-6 safe-bottom"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex justify-end mb-2">
              <button onClick={() => setMobileSettingsOpen(false)} className="p-1">
                <X className="w-5 h-5" />
              </button>
            </div>
            {settingsContent}
          </div>
        </div>
      )}
    </div>
  );
}

export default function StudioEditorPage() {
  return (
    <Suspense fallback={<div className="min-h-dvh bg-[#F6F0E4]" />}>
      <EditorInner />
    </Suspense>
  );
}
