"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { ArrowRight, BookOpen, Download, FileText, Sparkles, Users } from "lucide-react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { ArticleCardDTO, PDFTemplateConfig } from "@/lib/types";
import { TibebBorderBand, TibebLogo } from "@/components/TibebBrand";
import { PaperPreview } from "@/components/PaperPreview";

const PREVIEW_STYLES: { name: string; config: PDFTemplateConfig }[] = [
  {
    name: "Manuscript",
    config: {
      heading_font: "Fraunces",
      body_font: "EditorialSerif",
      body_size: 11,
      line_height: 1.55,
      accent_color: "#B55029",
      background_color: "#FFFFFF",
      ink_color: "#1E1914",
      page_size: "A4",
      columns: 1,
      margin_mm: 20,
      cover_page: true,
      tibeb_border_band: true,
      page_numbers: true,
      qr_link: true,
      include_images: true,
      include_highlights: true,
      include_toc: true,
      masthead_title: "Tibeb · Edition",
      footer_label: "Tibeb",
    },
  },
  {
    name: "Zine",
    config: {
      heading_font: "Fraunces",
      body_font: "CleanSans",
      body_size: 10,
      line_height: 1.48,
      accent_color: "#252E5B",
      background_color: "#FAF6EE",
      ink_color: "#1E1914",
      page_size: "A5",
      columns: 1,
      margin_mm: 16,
      cover_page: true,
      tibeb_border_band: true,
      page_numbers: true,
      qr_link: true,
      include_images: true,
      include_highlights: false,
      include_toc: true,
      masthead_title: "Tibeb Zine",
      footer_label: "Tibeb Zine",
    },
  },
  {
    name: "Two-Column",
    config: {
      heading_font: "Fraunces",
      body_font: "EditorialSerif",
      body_size: 10,
      line_height: 1.5,
      accent_color: "#6D3354",
      background_color: "#FFFFFF",
      ink_color: "#1E1914",
      page_size: "A4",
      columns: 2,
      margin_mm: 18,
      cover_page: true,
      tibeb_border_band: true,
      page_numbers: true,
      qr_link: true,
      include_images: true,
      include_highlights: true,
      include_toc: true,
      masthead_title: "Tibeb Review",
      footer_label: "Tibeb",
    },
  },
];

export default function LandingPage() {
  const { user, canInstallPWA, installPWA } = useAuth();
  const [previewIdx, setPreviewIdx] = useState(0);
  const [featured, setFeatured] = useState<ArticleCardDTO[]>([]);

  useEffect(() => {
    apiFetch<{ articles: ArticleCardDTO[] }>("/feed?tab=for_you")
      .then((d) => setFeatured((d.articles || []).slice(0, 3)))
      .catch(() => {});
  }, []);

  return (
    <div className="min-h-dvh bg-[#F6F0E4] text-[#1E1914]">
      {/* Header matching Page 2 */}
      <header className="sticky top-0 z-40 bg-[#F6F0E4]/95 backdrop-blur-md">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 h-16 flex items-center justify-between gap-3">
          <Link href="/">
            <TibebLogo size="md" />
          </Link>
          <div className="flex items-center gap-2.5">
            {canInstallPWA && (
              <button
                onClick={installPWA}
                className="hidden sm:inline-flex items-center gap-1.5 h-10 px-3.5 rounded-xl border border-[#252E5B]/35 bg-[#252E5B]/10 text-[#252E5B] text-xs font-semibold cursor-pointer"
              >
                <Download className="w-3.5 h-3.5" />
                Install App
              </button>
            )}
            {user ? (
              <Link href="/feed" className="btn-clay !min-h-[42px]">
                Open your feed
                <ArrowRight className="w-4 h-4" />
              </Link>
            ) : (
              <>
                <Link href="/login" className="btn-outline !min-h-[42px] !px-4">
                  Sign in
                </Link>
                <Link href="/register" className="btn-clay !min-h-[42px] !px-4">
                  Create account
                </Link>
              </>
            )}
          </div>
        </div>
        <TibebBorderBand height={10} />
      </header>

      {/* Hero Section */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 pt-12 sm:pt-18 pb-14">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-center">
          <div className="lg:col-span-7">
            <div className="inline-flex items-center gap-2 px-3 py-1.5 rounded-full bg-[#FBF8F1] border border-[#1E1914]/25 text-xs font-semibold text-[#5C5349] mb-6">
              <Sparkles className="w-3.5 h-3.5 text-[#B55029]" />
              Web + Installable PWA · Custom PDF Press
            </div>

            <h1 className="font-display text-5xl sm:text-6xl lg:text-[4.25rem] font-bold tracking-tight leading-[1.04] text-[#1E1914]">
              Write it well.
              <br />
              Gather around it.
            </h1>

            <p className="mt-6 text-lg sm:text-xl text-[#4B4239] max-w-xl leading-relaxed">
              Long-form writing, PDF digital newsletters you design yourself, and community circles
              for readers, writers, and curators.
            </p>

            <div className="mt-8 flex flex-wrap items-center gap-3.5">
              <Link href="/feed" className="btn-clay !min-h-[48px] !px-7 text-base">
                Start reading
              </Link>
              <Link
                href={user ? "/studio/editor" : "/register"}
                className="btn-ink !min-h-[48px] !px-7 text-base"
              >
                Start writing
              </Link>
              <Link
                href="/studio/templates"
                className="btn-outline !min-h-[48px] !px-5 text-sm"
              >
                Try PDF Studio
              </Link>
            </div>
          </div>

          {/* Interactive Live Print Preview (Page 2 right card, elevated with live style switcher!) */}
          <div className="lg:col-span-5">
            <div className="relative">
              <div className="absolute -inset-3 rounded-3xl bg-gradient-to-br from-[#B55029]/12 via-transparent to-[#252E5B]/12 blur-2xl pointer-events-none" />
              <div className="relative">
                <PaperPreview
                  config={PREVIEW_STYLES[previewIdx].config}
                  title="Your post, as a page you designed"
                  category="ESSAY"
                  author="Hanna B. · 7 min read"
                  compact
                />
                <div className="mt-4 flex items-center justify-center gap-2">
                  {PREVIEW_STYLES.map((style, i) => (
                    <button
                      key={style.name}
                      type="button"
                      onClick={() => setPreviewIdx(i)}
                      className={`px-3.5 py-2 rounded-full text-xs font-semibold border transition cursor-pointer ${
                        previewIdx === i
                          ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                          : "bg-[#FBF8F1] text-[#5C5349] border-[#1E1914]/30 hover:border-[#1E1914]"
                      }`}
                    >
                      {style.name}
                    </button>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Three Feature Cards matching Page 2 */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-5 mt-16">
          <div className="tibeb-card p-6 sm:p-7">
            <div className="w-10 h-10 rounded-xl bg-[#B55029]/12 text-[#B55029] flex items-center justify-center mb-4">
              <BookOpen className="w-5 h-5" />
            </div>
            <h2 className="font-display text-2xl font-bold mb-2">Publish</h2>
            <p className="text-sm sm:text-[15px] text-[#5C5349] leading-relaxed">
              A calm rich-text editor with inline images, code blocks, auto-saved drafts, scheduled
              publishing, and multi-role freedom—read, write, and curate from one account.
            </p>
          </div>

          <div className="tibeb-card p-6 sm:p-7">
            <div className="w-10 h-10 rounded-xl bg-[#252E5B]/12 text-[#252E5B] flex items-center justify-center mb-4">
              <FileText className="w-5 h-5" />
            </div>
            <h2 className="font-display text-2xl font-bold mb-2">Design your PDF</h2>
            <p className="text-sm sm:text-[15px] text-[#5C5349] leading-relaxed">
              Build reusable print templates once—fonts, columns, woven tibeb border, cover page,
              and QR link—then download single essays or bundled newsletter editions as crisp PDFs.
            </p>
          </div>

          <div className="tibeb-card p-6 sm:p-7">
            <div className="w-10 h-10 rounded-xl bg-[#6D3354]/12 text-[#6D3354] flex items-center justify-center mb-4">
              <Users className="w-5 h-5" />
            </div>
            <h2 className="font-display text-2xl font-bold mb-2">Gather in circles</h2>
            <p className="text-sm sm:text-[15px] text-[#5C5349] leading-relaxed">
              Async topic channels, upvotable discussion prompts, nested replies, and curated
              reading lists—all installable as a fast mobile PWA with offline reading.
            </p>
          </div>
        </div>

        {/* Live Featured Essays Preview */}
        {featured.length > 0 && (
          <div className="mt-16">
            <div className="flex items-end justify-between gap-4 mb-6">
              <div>
                <p className="text-xs font-bold uppercase tracking-[0.16em] text-[#B55029] mb-1">
                  Fresh from the press
                </p>
                <h2 className="font-display text-3xl font-bold">Recent essays on Tibeb</h2>
              </div>
              <Link
                href="/feed"
                className="text-sm font-semibold text-[#B55029] hover:underline underline-offset-4 inline-flex items-center gap-1"
              >
                Explore all
                <ArrowRight className="w-4 h-4" />
              </Link>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-5">
              {featured.map((art) => (
                <Link
                  key={art.id}
                  href={`/articles/${art.slug}`}
                  className="tibeb-card tibeb-card-interactive p-6 flex flex-col justify-between"
                >
                  <div>
                    <p className="text-xs font-semibold text-[#5C5349] mb-2">
                      {art.author.display_name} · {art.category} · {art.reading_time_mins} min
                    </p>
                    <h3 className="font-display text-xl font-bold leading-snug mb-2.5">
                      {art.title}
                    </h3>
                    <p className="text-sm text-[#5C5349] line-clamp-3 leading-relaxed">
                      {art.excerpt}
                    </p>
                  </div>
                  <div className="mt-5 pt-3 border-t border-[#1E1914]/10 flex items-center justify-between text-xs font-semibold text-[#B55029]">
                    <span>Read essay</span>
                    <span>PDF ready →</span>
                  </div>
                </Link>
              ))}
            </div>
          </div>
        )}
      </section>

      {/* Editorial Site Footer */}
      <footer className="bg-[#FBF8F1] border-t border-[#1E1914]/15">
        <TibebBorderBand height={8} />
        <div className="max-w-6xl mx-auto px-4 sm:px-6 py-10 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-6">
          <div>
            <TibebLogo size="sm" />
            <p className="text-xs text-[#5C5349] mt-2">
              Write it well. Gather around it. © {new Date().getFullYear()} Tibeb · ጥበብ
            </p>
          </div>

          <nav
            aria-label="Footer navigation"
            className="flex flex-wrap items-center gap-x-6 gap-y-2 text-xs sm:text-sm font-semibold text-[#5C5349]"
          >
            <Link href="/feed" className="hover:text-[#1E1914] transition-colors">
              Feed
            </Link>
            <Link href="/circles" className="hover:text-[#1E1914] transition-colors">
              Circles
            </Link>
            <Link href="/library" className="hover:text-[#1E1914] transition-colors">
              Library
            </Link>
            <Link href="/terms" className="hover:text-[#B55029] transition-colors">
              Terms of Service
            </Link>
            <Link href="/privacy" className="hover:text-[#B55029] transition-colors">
              Privacy Policy
            </Link>
          </nav>
        </div>
      </footer>
    </div>
  );
}
