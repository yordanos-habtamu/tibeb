"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import {
  CheckSquare,
  Download,
  FileText,
  Layers,
  Square,
  Trash2,
  WifiOff,
} from "lucide-react";
import { apiFetch, downloadPDFBlob } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import {
  getOfflineArticles,
  OfflineArticleRecord,
  removeArticleOffline,
} from "@/lib/offline";
import { ArticleCardDTO, NewsletterExportDTO } from "@/lib/types";
import { AppShell } from "@/components/AppShell";
import { PDFDownloadSheet } from "@/components/PDFDownloadSheet";

export default function LibraryPage() {
  const { user } = useAuth();
  const [tab, setTab] = useState<"saved" | "pdfs" | "offline" | "digest">("saved");
  const [savedArticles, setSavedArticles] = useState<ArticleCardDTO[]>([]);
  const [allArticles, setAllArticles] = useState<ArticleCardDTO[]>([]);
  const [exports, setExports] = useState<NewsletterExportDTO[]>([]);
  const [offlineList, setOfflineList] = useState<OfflineArticleRecord[]>([]);
  const [selectedDigestIds, setSelectedDigestIds] = useState<string[]>([]);
  const [digestTitle, setDigestTitle] = useState("My Tibeb Weekly Edition");

  const [pdfSheet, setPdfSheet] = useState<{
    open: boolean;
    articleIds: string[];
    title: string;
  }>({ open: false, articleIds: [], title: "" });

  useEffect(() => {
    setOfflineList(getOfflineArticles());
    apiFetch<{ articles: ArticleCardDTO[] }>("/feed?tab=for_you")
      .then((res) => setAllArticles(res.articles || []))
      .catch(() => {});

    if (user) {
      apiFetch<{ articles: ArticleCardDTO[] }>("/me/bookmarks")
        .then((res) => setSavedArticles(res.articles || []))
        .catch(() => {});
      apiFetch<{ exports: NewsletterExportDTO[] }>("/newsletters/history")
        .then((res) => setExports(res.exports || []))
        .catch(() => {});
    }
  }, [user]);

  const toggleDigestPick = (id: string) => {
    setSelectedDigestIds((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]
    );
  };

  return (
    <AppShell>
      <div className="max-w-5xl mx-auto px-4 sm:px-6 pt-7">
        <div className="flex flex-wrap items-end justify-between gap-4 mb-6">
          <div>
            <h1 className="font-display text-3xl sm:text-4xl font-bold">Your library</h1>
            <p className="text-sm text-[#5C5349] mt-1">
              Saved essays, offline PWA reading copies, past PDFs, and custom newsletter digests.
            </p>
          </div>
          <button
            type="button"
            onClick={() => setTab("digest")}
            className="btn-clay !min-h-[42px] text-sm"
          >
            <Layers className="w-4 h-4" />
            Build PDF Digest
          </button>
        </div>

        {/* Filter Pills matching Pages 11 & 19 */}
        <div className="flex items-center gap-2.5 overflow-x-auto pb-2 mb-6">
          {[
            { id: "saved", label: "Saved" },
            { id: "pdfs", label: "PDF downloads" },
            { id: "offline", label: "Available offline" },
            { id: "digest", label: "Bundle Digest" },
          ].map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => setTab(t.id as typeof tab)}
              className={`min-h-[42px] px-4 rounded-xl border text-sm font-semibold shrink-0 cursor-pointer transition ${
                tab === t.id
                  ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                  : "bg-[#FBF8F1] text-[#1E1914] border-[#1E1914]/45 hover:border-[#1E1914]"
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>

        {/* Saved Articles */}
        {tab === "saved" && (
          <div className="space-y-3.5">
            {!user ? (
              <div className="tibeb-card p-8 text-center">
                <p className="font-display text-xl font-bold mb-2">Sign in to sync your library</p>
                <p className="text-sm text-[#5C5349] mb-4">
                  Your offline reading copies are still available under “Available offline”.
                </p>
                <Link href="/login" className="btn-clay">
                  Sign in
                </Link>
              </div>
            ) : savedArticles.length === 0 ? (
              <div className="tibeb-card p-8 text-center text-[#5C5349]">
                <p className="font-display text-xl font-bold text-[#1E1914] mb-1">
                  No saved essays yet
                </p>
                <p className="text-sm mb-4">
                  Tap Save on any essay in your feed to keep it here and ready for PDF printing.
                </p>
                <Link href="/feed" className="btn-outline">
                  Browse feed
                </Link>
              </div>
            ) : (
              savedArticles.map((art) => (
                <div
                  key={art.id}
                  className="tibeb-card p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
                >
                  <div className="min-w-0">
                    <Link
                      href={`/articles/${art.slug}`}
                      className="font-display text-xl font-bold hover:text-[#B55029] transition block"
                    >
                      {art.title}
                    </Link>
                    <p className="text-xs text-[#5C5349] mt-1">
                      {art.author.display_name} · {art.reading_time_mins} min · Offline ready
                    </p>
                  </div>
                  <button
                    onClick={() =>
                      setPdfSheet({ open: true, articleIds: [art.id], title: art.title })
                    }
                    className="btn-outline !min-h-[42px] shrink-0"
                  >
                    <Download className="w-4 h-4 text-[#B55029]" />
                    Download PDF
                  </button>
                </div>
              ))
            )}
          </div>
        )}

        {/* PDF Downloads History */}
        {tab === "pdfs" && (
          <div className="space-y-3.5">
            {exports.length === 0 ? (
              <div className="tibeb-card p-8 text-center text-[#5C5349]">
                No PDF editions generated yet. Download any essay or build a digest to track your
                editions here.
              </div>
            ) : (
              exports.map((exp) => (
                <div
                  key={exp.id}
                  className="tibeb-card p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
                >
                  <div>
                    <div className="flex items-center gap-2">
                      <FileText className="w-4 h-4 text-[#B55029]" />
                      <h3 className="font-display text-lg font-bold">{exp.title}</h3>
                    </div>
                    <p className="text-xs text-[#5C5349] mt-1">
                      Template: <strong>{exp.template_name}</strong> ·{" "}
                      {Math.max(1, Math.round(exp.file_size_bytes / 1024))} KB ·{" "}
                      {new Date(exp.created_at).toLocaleDateString()}
                    </p>
                  </div>
                  <button
                    onClick={() =>
                      downloadPDFBlob(`/newsletters/${exp.id}/download`, undefined, `${exp.title}.pdf`)
                    }
                    className="btn-outline !min-h-[42px] shrink-0"
                  >
                    <Download className="w-4 h-4 text-[#B55029]" />
                    Download again
                  </button>
                </div>
              ))
            )}
          </div>
        )}

        {/* Available Offline (Real Local PWA Storage) */}
        {tab === "offline" && (
          <div className="space-y-3.5">
            {offlineList.length === 0 ? (
              <div className="tibeb-card p-8 text-center text-[#5C5349]">
                <WifiOff className="w-6 h-6 mx-auto mb-2 opacity-60" />
                <p className="font-display text-lg font-bold text-[#1E1914]">
                  No offline essays cached yet
                </p>
                <p className="text-sm mt-1">
                  Open any essay and tap “Save offline” to read it anytime without internet.
                </p>
              </div>
            ) : (
              offlineList.map((rec) => (
                <div
                  key={rec.article.id}
                  className="tibeb-card p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
                >
                  <div>
                    <Link
                      href={`/articles/${rec.article.slug}`}
                      className="font-display text-xl font-bold hover:text-[#B55029]"
                    >
                      {rec.article.title}
                    </Link>
                    <p className="text-xs text-[#5C5349] mt-1">
                      {rec.article.author.display_name} · Offline ready · cached{" "}
                      {new Date(rec.savedAt).toLocaleDateString()}
                    </p>
                  </div>
                  <div className="flex items-center gap-2">
                    <Link href={`/articles/${rec.article.slug}`} className="btn-outline !min-h-[42px]">
                      Read
                    </Link>
                    <button
                      onClick={() => {
                        removeArticleOffline(rec.article.id);
                        setOfflineList(getOfflineArticles());
                      }}
                      className="btn-outline !min-h-[42px] !px-3 text-[#5C5349]"
                      aria-label="Remove offline copy"
                    >
                      <Trash2 className="w-4 h-4" />
                    </button>
                  </div>
                </div>
              ))
            )}
          </div>
        )}

        {/* Custom Multi-Article Newsletter Digest Builder */}
        {tab === "digest" && (
          <div className="tibeb-card p-6">
            <h2 className="font-display text-2xl font-bold mb-1">
              Bundle your custom PDF newsletter
            </h2>
            <p className="text-sm text-[#5C5349] mb-5">
              Pick the essays you want, title your issue, and choose any saved print template to
              generate a multi-article PDF with Cover Page & Table of Contents.
            </p>

            <div className="flex flex-col sm:flex-row gap-3 mb-5">
              <input
                value={digestTitle}
                onChange={(e) => setDigestTitle(e.target.value)}
                placeholder="Edition title (e.g. Sunday Slow Reading)"
                className="tibeb-input"
              />
              <button
                type="button"
                disabled={selectedDigestIds.length === 0}
                onClick={() =>
                  setPdfSheet({
                    open: true,
                    articleIds: selectedDigestIds,
                    title: digestTitle || "Tibeb Custom Edition",
                  })
                }
                className="btn-clay shrink-0"
              >
                <Download className="w-4 h-4" />
                Export Digest ({selectedDigestIds.length})
              </button>
            </div>

            <div className="space-y-2.5">
              {(savedArticles.length > 0 ? savedArticles : allArticles).map((art) => {
                const checked = selectedDigestIds.includes(art.id);
                return (
                  <button
                    key={art.id}
                    type="button"
                    onClick={() => toggleDigestPick(art.id)}
                    className={`w-full text-left p-4 rounded-xl border transition flex items-start gap-3 cursor-pointer ${
                      checked
                        ? "border-[#B55029] bg-[#FFFDF9] ring-2 ring-[#B55029]/15"
                        : "border-[#1E1914]/30 bg-[#FBF8F1] hover:border-[#1E1914]"
                    }`}
                  >
                    {checked ? (
                      <CheckSquare className="w-5 h-5 text-[#B55029] shrink-0 mt-0.5" />
                    ) : (
                      <Square className="w-5 h-5 text-[#5C5349] shrink-0 mt-0.5" />
                    )}
                    <div>
                      <p className="font-display text-lg font-bold leading-snug">{art.title}</p>
                      <p className="text-xs text-[#5C5349] mt-0.5">
                        {art.author.display_name} · {art.category} · {art.reading_time_mins} min
                      </p>
                    </div>
                  </button>
                );
              })}
            </div>
          </div>
        )}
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
