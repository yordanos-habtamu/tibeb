"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { Check, Download, FileText, Loader2, Sparkles, X } from "lucide-react";
import { apiFetch, downloadPDFBlob } from "@/lib/api";
import { PDFTemplateDTO } from "@/lib/types";

export function PDFDownloadSheet({
  open,
  onClose,
  articleIds,
  defaultTitle,
}: {
  open: boolean;
  onClose: () => void;
  articleIds: string[];
  defaultTitle: string;
}) {
  const [templates, setTemplates] = useState<PDFTemplateDTO[]>([]);
  const [selectedId, setSelectedId] = useState<string>("");
  const [includeCover, setIncludeCover] = useState(true);
  const [customTitle, setCustomTitle] = useState(defaultTitle);
  const [downloading, setDownloading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    setCustomTitle(defaultTitle);
  }, [defaultTitle]);

  useEffect(() => {
    if (!open) return;
    apiFetch<{ templates: PDFTemplateDTO[] }>("/pdf-templates")
      .then((res) => {
        setTemplates(res.templates || []);
        if (res.templates?.length && !selectedId) {
          setSelectedId(res.templates[0].id);
        }
      })
      .catch(() => {});
  }, [open, selectedId]);

  if (!open) return null;

  const handleDownload = async () => {
    if (!articleIds.length) return;
    setDownloading(true);
    setError("");
    try {
      await downloadPDFBlob(
        "/newsletters/export",
        {
          title: customTitle.trim() || defaultTitle,
          article_ids: articleIds,
          template_id: selectedId || undefined,
          include_cover: includeCover,
        },
        "tibeb-edition.pdf"
      );
      onClose();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to generate PDF");
    } finally {
      setDownloading(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-[#1E1914]/55 backdrop-blur-[2px] p-0 sm:p-4"
      onClick={onClose}
    >
      <div
        className="w-full sm:max-w-md bg-[#FBF8F1] border-t sm:border border-[#1E1914]/60 rounded-t-3xl sm:rounded-2xl p-6 shadow-2xl safe-bottom animate-in slide-in-from-bottom duration-200"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Mobile drag indicator */}
        <div className="w-10 h-1 rounded-full bg-[#1E1914]/20 mx-auto mb-4 sm:hidden" />

        <div className="flex items-start justify-between gap-3 mb-4">
          <div>
            <h2 className="font-display text-2xl font-bold text-[#1E1914]">Download as PDF</h2>
            <p className="text-sm text-[#5C5349] mt-0.5">
              {articleIds.length > 1
                ? `Bundling ${articleIds.length} essays into a custom digital newsletter`
                : "Choose one of your templates"}
            </p>
          </div>
          <button
            onClick={onClose}
            className="w-10 h-10 rounded-full flex items-center justify-center hover:bg-[#E8DEC9] text-[#5C5349]"
            aria-label="Close"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {articleIds.length > 1 && (
          <div className="mb-4">
            <label className="block text-xs font-semibold uppercase tracking-wider text-[#5C5349] mb-1.5">
              Edition title
            </label>
            <input
              value={customTitle}
              onChange={(e) => setCustomTitle(e.target.value)}
              className="tibeb-input"
              placeholder="Sunday Slow Reading"
            />
          </div>
        )}

        <div className="space-y-2.5 max-h-60 overflow-y-auto pr-1 mb-4">
          {templates.map((tpl) => {
            const active = selectedId === tpl.id;
            return (
              <button
                key={tpl.id}
                type="button"
                onClick={() => setSelectedId(tpl.id)}
                className={`w-full text-left px-4 py-3.5 rounded-xl border transition flex items-center justify-between gap-3 cursor-pointer ${
                  active
                    ? "border-[#B55029] bg-[#FFFDF9] ring-2 ring-[#B55029]/20"
                    : "border-[#1E1914]/40 bg-[#FBF8F1] hover:border-[#1E1914]"
                }`}
              >
                <div className="flex items-center gap-3 min-w-0">
                  <span
                    className="w-3.5 h-3.5 rounded-full shrink-0 border border-black/15"
                    style={{ backgroundColor: tpl.config_json?.accent_color || "#B55029" }}
                  />
                  <div className="min-w-0">
                    <div className="font-semibold text-[15px] text-[#1E1914] truncate flex items-center gap-2">
                      <span>{tpl.name}</span>
                      {!tpl.is_system_preset && (
                        <span className="text-[11px] font-medium px-1.5 py-0.5 rounded bg-[#E8DEC9] text-[#5C5349]">
                          Custom
                        </span>
                      )}
                    </div>
                    <p className="text-xs text-[#5C5349] truncate">
                      {tpl.config_json?.page_size || "A4"} · {tpl.config_json?.columns || 1}-col ·{" "}
                      {tpl.config_json?.heading_font || "Fraunces"}
                    </p>
                  </div>
                </div>
                {active && <Check className="w-4 h-4 text-[#B55029] shrink-0" />}
              </button>
            );
          })}
        </div>

        <label className="flex items-center gap-3 mb-5 cursor-pointer select-none min-h-[44px]">
          <input
            type="checkbox"
            checked={includeCover}
            onChange={(e) => setIncludeCover(e.target.checked)}
            className="w-5 h-5 accent-[#B55029] rounded"
          />
          <span className="text-sm font-medium text-[#1E1914]">Include cover page & masthead</span>
        </label>

        {error && (
          <p className="text-sm text-red-700 bg-red-50 border border-red-200 rounded-lg px-3 py-2 mb-3">
            {error}
          </p>
        )}

        <button
          onClick={handleDownload}
          disabled={downloading}
          className="btn-clay w-full !min-h-[48px] text-base"
        >
          {downloading ? (
            <>
              <Loader2 className="w-4 h-4 animate-spin" />
              Typesetting PDF…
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
            onClick={onClose}
            className="inline-flex items-center gap-1.5 text-sm font-semibold text-[#B55029] underline underline-offset-4 hover:text-[#983F1D] py-1.5"
          >
            <Sparkles className="w-3.5 h-3.5" />
            Customise or create PDF templates
          </Link>
        </div>
      </div>
    </div>
  );
}
