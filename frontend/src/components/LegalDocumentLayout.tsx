import React from "react";
import Link from "next/link";
import { ArrowLeft, Shield, FileText } from "lucide-react";
import { TibebBorderBand, TibebLogo } from "@/components/TibebBrand";

export interface LegalSection {
  id: string;
  title: string;
  body: React.ReactNode;
}

export function LegalDocumentLayout({
  activeDoc,
  eyebrow,
  title,
  subtitle,
  effectiveDate,
  sections,
}: {
  activeDoc: "terms" | "privacy";
  eyebrow: string;
  title: string;
  subtitle: string;
  effectiveDate: string;
  sections: LegalSection[];
}) {
  return (
    <div className="min-h-dvh bg-[#F6F0E4] text-[#1E1914] flex flex-col">
      {/* Top Navigation Header */}
      <header className="sticky top-0 z-30 bg-[#FBF8F1]/95 backdrop-blur-md border-b border-[#1E1914]/15">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 h-16 flex items-center justify-between gap-4">
          <Link href="/" className="shrink-0">
            <TibebLogo size="sm" />
          </Link>

          <nav aria-label="Legal navigation" className="flex items-center gap-1.5 sm:gap-2">
            <Link
              href="/terms"
              className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs sm:text-sm font-semibold transition-colors ${
                activeDoc === "terms"
                  ? "bg-[#252E5B] text-[#FAF6EE]"
                  : "text-[#5C5349] hover:text-[#1E1914] hover:bg-[#E8DEC9]/60"
              }`}
            >
              <FileText className="w-3.5 h-3.5" />
              Terms
            </Link>
            <Link
              href="/privacy"
              className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs sm:text-sm font-semibold transition-colors ${
                activeDoc === "privacy"
                  ? "bg-[#252E5B] text-[#FAF6EE]"
                  : "text-[#5C5349] hover:text-[#1E1914] hover:bg-[#E8DEC9]/60"
              }`}
            >
              <Shield className="w-3.5 h-3.5" />
              Privacy
            </Link>
            <Link
              href="/feed"
              className="hidden sm:inline-flex items-center gap-1.5 ml-2 px-3.5 py-1.5 rounded-full text-xs sm:text-sm font-semibold border border-[#1E1914]/25 text-[#1E1914] hover:bg-[#E8DEC9]/60 transition-colors"
            >
              <ArrowLeft className="w-3.5 h-3.5" />
              Back to Tibeb
            </Link>
          </nav>
        </div>
        <TibebBorderBand height={8} />
      </header>

      {/* Hero Band */}
      <section className="bg-[#252E5B] text-[#FAF6EE] border-b border-[#1E1914]/20">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 py-10 sm:py-14">
          <p className="text-xs font-bold uppercase tracking-[0.18em] text-[#E39A76] mb-2">
            {eyebrow}
          </p>
          <h1 className="font-display text-3xl sm:text-5xl font-bold tracking-tight leading-tight">
            {title}
          </h1>
          <p className="text-sm sm:text-base text-[#D4DACB] mt-3 max-w-2xl leading-relaxed">
            {subtitle}
          </p>
          <p className="text-xs font-semibold text-[#D4DACB]/80 mt-5">
            Effective &amp; Last Updated: {effectiveDate}
          </p>
        </div>
      </section>

      {/* Main Editorial Content + Sticky TOC */}
      <main className="flex-1 max-w-5xl w-full mx-auto px-4 sm:px-6 py-10 sm:py-14">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-start">
          {/* Quick-jump Table of Contents */}
          <aside className="lg:col-span-4 lg:sticky lg:top-24">
            <div className="tibeb-card p-5">
              <p className="text-xs font-bold uppercase tracking-[0.16em] text-[#B55029] mb-3">
                On this page
              </p>
              <ol className="space-y-2 text-sm">
                {sections.map((section, idx) => (
                  <li key={section.id}>
                    <a
                      href={`#${section.id}`}
                      className="flex items-baseline gap-2 text-[#5C5349] hover:text-[#B55029] transition-colors leading-snug"
                    >
                      <span className="text-xs font-mono text-[#B55029]/80 shrink-0">
                        {String(idx + 1).padStart(2, "0")}
                      </span>
                      <span>{section.title}</span>
                    </a>
                  </li>
                ))}
              </ol>

              <div className="mt-5 pt-4 border-t border-[#1E1914]/12 text-xs text-[#5C5349] space-y-1.5">
                <p className="font-semibold text-[#1E1914]">Questions or requests?</p>
                <p>
                  Email{" "}
                  <a
                    href="mailto:tibeb.notify@gmail.com"
                    className="font-semibold text-[#B55029] underline underline-offset-4"
                  >
                    tibeb.notify@gmail.com
                  </a>
                </p>
              </div>
            </div>
          </aside>

          {/* Document Body */}
          <article className="lg:col-span-8 tibeb-card p-6 sm:p-10 space-y-9">
            {sections.map((section, idx) => (
              <section
                key={section.id}
                id={section.id}
                className="scroll-mt-24 space-y-3 pb-7 border-b border-[#1E1914]/10 last:border-b-0 last:pb-0"
              >
                <h2 className="font-display text-xl sm:text-2xl font-bold text-[#1E1914] flex items-baseline gap-2.5">
                  <span className="text-sm font-mono font-semibold text-[#B55029]">
                    {String(idx + 1).padStart(2, "0")}.
                  </span>
                  <span>{section.title}</span>
                </h2>
                <div className="font-reading text-[15.5px] sm:text-base text-[#2C251E] leading-relaxed space-y-3">
                  {section.body}
                </div>
              </section>
            ))}
          </article>
        </div>
      </main>

      {/* Footer */}
      <footer className="border-t border-[#1E1914]/15 bg-[#FBF8F1]">
        <div className="max-w-5xl mx-auto px-4 sm:px-6 py-6 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-[#5C5349]">
          <p>© {new Date().getFullYear()} Tibeb · ጥበብ. Write it well. Gather around it.</p>
          <div className="flex items-center gap-4 font-semibold">
            <Link href="/" className="hover:text-[#1E1914]">
              Home
            </Link>
            <Link href="/terms" className="hover:text-[#B55029]">
              Terms of Service
            </Link>
            <Link href="/privacy" className="hover:text-[#B55029]">
              Privacy Policy
            </Link>
          </div>
        </div>
      </footer>
    </div>
  );
}
