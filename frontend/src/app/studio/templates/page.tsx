"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Copy, Download, Loader2, Plus, Save, Trash2 } from "lucide-react";
import { apiFetch, downloadPDFBlob } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { PDFTemplateConfig, PDFTemplateDTO } from "@/lib/types";
import { PaperPreview } from "@/components/PaperPreview";
import { TibebBorderBand, TibebLogo } from "@/components/TibebBrand";

const ACCENT_SWATCHES = [
  { name: "Clay", hex: "#B55029" },
  { name: "Indigo", hex: "#252E5B" },
  { name: "Espresso", hex: "#1E1914" },
  { name: "Plum", hex: "#6D3354" },
];

const BLANK_CONFIG: PDFTemplateConfig = {
  heading_font: "Fraunces",
  body_font: "EditorialSerif",
  body_size: 11,
  line_height: 1.55,
  accent_color: "#B55029",
  background_color: "#FFFFFF",
  ink_color: "#1E1914",
  page_size: "A4",
  columns: 1,
  margin_mm: 22,
  cover_page: true,
  tibeb_border_band: true,
  page_numbers: true,
  qr_link: true,
  include_images: true,
  include_highlights: true,
  include_toc: true,
  masthead_title: "Tibeb · Edition",
  footer_label: "Tibeb",
};

export default function PDFTemplateStudioPage() {
  const router = useRouter();
  const { user } = useAuth();
  const [templates, setTemplates] = useState<PDFTemplateDTO[]>([]);
  const [activeId, setActiveId] = useState<string | null>(null);
  const [isNew, setIsNew] = useState(false);

  const [name, setName] = useState("Manuscript");
  const [isPublic, setIsPublic] = useState(false);
  const [config, setConfig] = useState<PDFTemplateConfig>(BLANK_CONFIG);

  const [saving, setSaving] = useState(false);
  const [downloading, setDownloading] = useState(false);
  const [toast, setToast] = useState("");
  const [mobileTab, setMobileTab] = useState<"preview" | "style" | "list">("preview");

  const loadTemplates = useCallback(async (selectId?: string) => {
    const res = await apiFetch<{ templates: PDFTemplateDTO[] }>("/pdf-templates");
    const list = res.templates || [];
    setTemplates(list);
    if (list.length > 0) {
      const target = list.find((t) => t.id === selectId) || list[0];
      setActiveId(target.id);
      setIsNew(false);
      setName(target.name);
      setIsPublic(target.is_public);
      setConfig({ ...BLANK_CONFIG, ...target.config_json });
    }
  }, []);

  useEffect(() => {
    loadTemplates().catch(() => {});
  }, [loadTemplates]);

  const activeTemplate = templates.find((t) => t.id === activeId) || null;
  const canEditInPlace = !!activeTemplate && !activeTemplate.is_system_preset && user?.id === activeTemplate.owner_id;

  const selectTemplate = (tpl: PDFTemplateDTO) => {
    setActiveId(tpl.id);
    setIsNew(false);
    setName(tpl.name);
    setIsPublic(tpl.is_public);
    setConfig({ ...BLANK_CONFIG, ...tpl.config_json });
    setToast("");
  };

  const startNewTemplate = () => {
    setIsNew(true);
    setActiveId(null);
    setName("My Custom Edition");
    setIsPublic(false);
    setConfig({ ...BLANK_CONFIG });
    setToast("");
    setMobileTab("style");
  };

  const handleSave = async () => {
    if (!user) {
      router.push("/login");
      return;
    }
    setSaving(true);
    setToast("");
    try {
      if (isNew || !canEditInPlace) {
        const saveName = isNew
          ? name.trim() || "Custom Edition"
          : name.includes("(Custom)")
          ? name.trim()
          : `${name.trim()} (Custom)`;
        const res = await apiFetch<{ template: PDFTemplateDTO }>("/pdf-templates", {
          method: "POST",
          body: JSON.stringify({ name: saveName, is_public: isPublic, config }),
        });
        await loadTemplates(res.template.id);
        setToast(`Saved “${res.template.name}” to your templates!`);
      } else if (activeId) {
        const res = await apiFetch<{ template: PDFTemplateDTO }>(`/pdf-templates/${activeId}`, {
          method: "PATCH",
          body: JSON.stringify({ name: name.trim(), is_public: isPublic, config }),
        });
        await loadTemplates(res.template.id);
        setToast("Template updated!");
      }
    } catch (e: unknown) {
      setToast(e instanceof Error ? e.message : "Could not save template");
    } finally {
      setSaving(false);
    }
  };

  const handleDownloadTestPDF = async () => {
    setDownloading(true);
    try {
      await downloadPDFBlob(
        "/pdf-templates/preview",
        {
          title: "What the coffee ceremony taught me about slow writing",
          config,
        },
        `${name.toLowerCase().replace(/\s+/g, "-")}-preview.pdf`
      );
    } finally {
      setDownloading(false);
    }
  };

  const handleDelete = async (id: string) => {
    if (!confirm("Delete this custom PDF template?")) return;
    await apiFetch(`/pdf-templates/${id}`, { method: "DELETE" });
    loadTemplates();
  };

  return (
    <div className="min-h-dvh bg-[#F6F0E4] flex flex-col">
      {/* Top Bar matching Page 16 */}
      <header className="sticky top-0 z-40 bg-[#F6F0E4]/95 backdrop-blur-md">
        <div className="px-4 sm:px-6 h-16 flex items-center justify-between gap-3">
          <div className="flex items-center gap-4 min-w-0">
            <Link href="/feed">
              <TibebLogo size="sm" />
            </Link>
            <span className="hidden sm:inline text-xs text-[#5C5349] truncate">
              <Link href="/studio" className="hover:underline">
                Studio
              </Link>{" "}
              / PDF templates / <strong className="text-[#1E1914]">{name}</strong>
            </span>
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={handleDownloadTestPDF}
              disabled={downloading}
              className="btn-outline !min-h-[40px] !px-3.5 !text-xs sm:!text-sm"
            >
              {downloading ? (
                <Loader2 className="w-4 h-4 animate-spin" />
              ) : (
                <Download className="w-4 h-4 text-[#B55029]" />
              )}
              <span className="hidden sm:inline">Download test PDF</span>
              <span className="sm:hidden">Test PDF</span>
            </button>
            <button
              type="button"
              onClick={handleSave}
              disabled={saving}
              className="btn-clay !min-h-[40px] !px-4 !text-xs sm:!text-sm"
            >
              {saving ? <Loader2 className="w-4 h-4 animate-spin" /> : <Save className="w-4 h-4" />}
              Save template
            </button>
          </div>
        </div>
        <TibebBorderBand height={9} />
      </header>

      {/* Mobile Tab Switcher */}
      <div className="lg:hidden grid grid-cols-3 border-b border-[#1E1914]/15 bg-[#FBF8F1]">
        {[
          { id: "list", label: "Templates" },
          { id: "preview", label: "Live Paper" },
          { id: "style", label: "Style" },
        ].map((t) => (
          <button
            key={t.id}
            onClick={() => setMobileTab(t.id as typeof mobileTab)}
            className={`py-3 text-xs font-bold uppercase tracking-wider ${
              mobileTab === t.id
                ? "text-[#B55029] border-b-2 border-[#B55029]"
                : "text-[#5C5349]"
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {/* 3-Pane Desktop Layout (Page 16) */}
      <div className="flex-1 grid grid-cols-1 lg:grid-cols-12">
        {/* Left Pane: MY TEMPLATES */}
        <aside
          className={`${
            mobileTab === "list" ? "block" : "hidden"
          } lg:block lg:col-span-3 border-r border-[#1E1914]/20 bg-[#F6F0E4] p-5`}
        >
          <p className="text-[11px] font-bold uppercase tracking-[0.14em] text-[#5C5349] mb-3">
            MY TEMPLATES
          </p>
          <div className="space-y-2.5">
            {templates.map((tpl) => {
              const selected = !isNew && activeId === tpl.id;
              return (
                <div
                  key={tpl.id}
                  onClick={() => {
                    selectTemplate(tpl);
                    setMobileTab("preview");
                  }}
                  className={`p-3.5 rounded-xl border transition cursor-pointer flex items-center justify-between gap-2 ${
                    selected
                      ? "border-[#B55029] bg-[#FFFDF9] ring-2 ring-[#B55029]/15"
                      : "border-[#1E1914]/45 bg-[#FBF8F1] hover:border-[#1E1914]"
                  }`}
                >
                  <div className="min-w-0">
                    <p className="text-sm font-semibold truncate">
                      {tpl.name}
                      {tpl.is_system_preset && tpl.slug === "manuscript" ? " · default" : ""}
                    </p>
                    <p className="text-[11px] text-[#5C5349]">
                      {tpl.is_system_preset ? "Built-in preset" : tpl.is_public ? "Public custom" : "Personal"}
                    </p>
                  </div>
                  {!tpl.is_system_preset && user?.id === tpl.owner_id && (
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        handleDelete(tpl.id);
                      }}
                      className="p-1.5 text-[#5C5349] hover:text-red-700"
                      aria-label="Delete template"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  )}
                </div>
              );
            })}

            <button
              type="button"
              onClick={startNewTemplate}
              className="w-full min-h-[44px] rounded-xl border border-dashed border-[#1E1914]/55 text-sm font-semibold text-[#1E1914] hover:bg-[#EFE7D6] flex items-center justify-center gap-1.5 cursor-pointer mt-2"
            >
              <Plus className="w-4 h-4" />
              New template
            </button>
          </div>
        </aside>

        {/* Center Pane: Warm Sand Canvas with Live Paper Sheet (#E8DEC9) */}
        <section
          className={`${
            mobileTab === "preview" ? "flex" : "hidden"
          } lg:flex lg:col-span-6 bg-[#E8DEC9] p-6 sm:p-10 flex-col items-center justify-center min-h-[540px]`}
        >
          {toast && (
            <div className="mb-4 px-4 py-2 rounded-full bg-[#1E1914] text-[#FAF6EE] text-xs font-semibold">
              {toast}
            </div>
          )}
          <PaperPreview config={config} />
          <p className="text-xs text-[#5C5349] mt-4">
            {config.page_size} · {config.columns}-column · {config.body_size}pt · Pure-Go PDF press
          </p>
        </section>

        {/* Right Pane: Style Controls (Page 16) */}
        <aside
          className={`${
            mobileTab === "style" ? "block" : "hidden"
          } lg:block lg:col-span-3 border-l border-[#1E1914]/20 bg-[#F6F0E4] p-5 space-y-5 overflow-y-auto`}
        >
          <h2 className="font-display text-2xl font-bold">Style</h2>

          <div>
            <label className="block text-xs font-semibold text-[#5C5349] mb-1.5">
              Template name
            </label>
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="tibeb-input !min-h-[42px] !text-sm"
            />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-semibold text-[#5C5349] mb-1.5">
                Heading font
              </label>
              <select
                value={config.heading_font}
                onChange={(e) =>
                  setConfig({
                    ...config,
                    heading_font: e.target.value as PDFTemplateConfig["heading_font"],
                  })
                }
                className="tibeb-input !min-h-[42px] !text-sm"
              >
                <option value="Fraunces">Fraunces</option>
                <option value="EditorialSerif">Editorial Serif</option>
                <option value="CleanSans">Clean Sans</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5C5349] mb-1.5">Body font</label>
              <select
                value={config.body_font}
                onChange={(e) =>
                  setConfig({
                    ...config,
                    body_font: e.target.value as PDFTemplateConfig["body_font"],
                  })
                }
                className="tibeb-input !min-h-[42px] !text-sm"
              >
                <option value="EditorialSerif">Editorial Serif</option>
                <option value="CleanSans">Clean Sans</option>
                <option value="ClassicSerif">Classic Serif</option>
              </select>
            </div>
          </div>

          <div className="grid grid-cols-3 gap-2.5">
            <div>
              <label className="block text-xs font-semibold text-[#5C5349] mb-1.5">Body size</label>
              <select
                value={config.body_size}
                onChange={(e) => setConfig({ ...config, body_size: Number(e.target.value) })}
                className="tibeb-input !min-h-[40px] !text-sm !px-2.5"
              >
                {[9, 10, 11, 12, 13, 14].map((pt) => (
                  <option key={pt} value={pt}>
                    {pt} pt
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5C5349] mb-1.5">Paper</label>
              <select
                value={config.page_size}
                onChange={(e) =>
                  setConfig({
                    ...config,
                    page_size: e.target.value as PDFTemplateConfig["page_size"],
                  })
                }
                className="tibeb-input !min-h-[40px] !text-sm !px-2.5"
              >
                <option value="A4">A4</option>
                <option value="Letter">Letter</option>
                <option value="A5">A5</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-[#5C5349] mb-1.5">Columns</label>
              <select
                value={config.columns}
                onChange={(e) =>
                  setConfig({ ...config, columns: Number(e.target.value) as 1 | 2 })
                }
                className="tibeb-input !min-h-[40px] !text-sm !px-2.5"
              >
                <option value={1}>1 col</option>
                <option value={2}>2 col</option>
              </select>
            </div>
          </div>

          {/* Accent Colour Swatches matching Page 16 */}
          <div>
            <label className="block text-xs font-semibold text-[#5C5349] mb-2">Accent colour</label>
            <div className="flex items-center gap-3">
              {ACCENT_SWATCHES.map((sw) => {
                const active = config.accent_color.toUpperCase() === sw.hex;
                return (
                  <button
                    key={sw.hex}
                    type="button"
                    title={sw.name}
                    onClick={() => setConfig({ ...config, accent_color: sw.hex })}
                    className={`w-10 h-10 rounded-full border-2 transition cursor-pointer ${
                      active ? "border-[#1E1914] scale-110 ring-2 ring-[#B55029]/30" : "border-transparent"
                    }`}
                    style={{ backgroundColor: sw.hex }}
                  />
                );
              })}
            </div>
          </div>

          {/* Paper Background Tint */}
          <div>
            <label className="block text-xs font-semibold text-[#5C5349] mb-2">Paper tone</label>
            <div className="grid grid-cols-2 gap-2">
              {[
                { label: "Pure White", hex: "#FFFFFF" },
                { label: "Warm Cream", hex: "#FAF6EE" },
              ].map((bg) => (
                <button
                  key={bg.hex}
                  type="button"
                  onClick={() => setConfig({ ...config, background_color: bg.hex })}
                  className={`py-2 px-3 rounded-xl border text-xs font-semibold cursor-pointer ${
                    config.background_color.toUpperCase() === bg.hex
                      ? "border-[#B55029] bg-[#FFFDF9]"
                      : "border-[#1E1914]/30"
                  }`}
                >
                  {bg.label}
                </button>
              ))}
            </div>
          </div>

          {/* Page Options matching Page 16 */}
          <div>
            <p className="text-xs font-semibold text-[#5C5349] mb-2.5">Page options</p>
            <div className="space-y-2.5">
              {[
                { key: "cover_page", label: "Cover page" },
                { key: "tibeb_border_band", label: "Tibeb border band" },
                { key: "page_numbers", label: "Page numbers" },
                { key: "qr_link", label: "QR link to original post" },
                { key: "include_images", label: "Include images" },
                { key: "include_highlights", label: "Include reader highlights" },
              ].map((opt) => (
                <label
                  key={opt.key}
                  className="flex items-center gap-2.5 text-sm text-[#1E1914] cursor-pointer select-none"
                >
                  <input
                    type="checkbox"
                    checked={Boolean(config[opt.key as keyof PDFTemplateConfig])}
                    onChange={(e) =>
                      setConfig({ ...config, [opt.key]: e.target.checked })
                    }
                    className="w-4 h-4 accent-[#B55029]"
                  />
                  {opt.label}
                </label>
              ))}

              <label className="flex items-center gap-2.5 text-sm text-[#5C5349] pt-2 border-t border-[#1E1914]/15 cursor-pointer select-none">
                <input
                  type="checkbox"
                  checked={isPublic}
                  onChange={(e) => setIsPublic(e.target.checked)}
                  className="w-4 h-4 accent-[#252E5B]"
                />
                Share template publicly
              </label>
            </div>
          </div>

          {!canEditInPlace && !isNew && (
            <p className="text-[11px] text-[#5C5349] bg-[#EFE7D6] rounded-xl p-3 flex items-start gap-2">
              <Copy className="w-3.5 h-3.5 shrink-0 mt-0.5 text-[#B55029]" />
              Clicking “Save template” on a built-in preset automatically saves a personal custom
              copy for you.
            </p>
          )}
        </aside>
      </div>
    </div>
  );
}
