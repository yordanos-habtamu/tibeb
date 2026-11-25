"use client";

import React from "react";
import { PDFTemplateConfig } from "@/lib/types";
import { TibebBorderBand, TibebMark } from "./TibebBrand";

export function PaperPreview({
  config,
  title = "What the coffee ceremony taught me about slow writing",
  category = "ESSAY",
  author = "Hanna B.",
  compact = false,
}: {
  config: PDFTemplateConfig;
  title?: string;
  category?: string;
  author?: string;
  compact?: boolean;
}) {
  const headingFontClass =
    config.heading_font === "CleanSans" ? "font-sans" : "font-display";
  const bodyFontClass =
    config.body_font === "CleanSans" ? "font-sans" : "font-reading";

  const aspectClass =
    config.page_size === "A5"
      ? "aspect-[148/210] max-w-[330px]"
      : config.page_size === "Letter"
      ? "aspect-[216/279] max-w-[390px]"
      : "aspect-[210/297] max-w-[380px]";

  return (
    <div
      className={`w-full ${aspectClass} mx-auto rounded-md border border-[#1E1914]/20 shadow-[0_14px_40px_rgba(30,25,20,0.16)] flex flex-col justify-between overflow-hidden transition-all duration-200`}
      style={{
        backgroundColor: config.background_color || "#FFFFFF",
        color: config.ink_color || "#1E1914",
        padding: compact ? "16px" : `${Math.max(16, Math.min(32, config.margin_mm * 1.15))}px`,
      }}
    >
      <div>
        {config.tibeb_border_band && (
          <div className="mb-4">
            <TibebBorderBand height={7} accentColor={config.accent_color || "#B55029"} />
          </div>
        )}

        <p
          className="text-[10px] font-bold uppercase tracking-[0.14em] mb-2"
          style={{ color: config.accent_color || "#B55029" }}
        >
          {category}
          {config.cover_page ? " · EDITION" : ""}
        </p>

        <h3
          className={`${headingFontClass} font-bold leading-[1.16] mb-2.5`}
          style={{ fontSize: compact ? "1.25rem" : "1.45rem" }}
        >
          {title}
        </h3>

        <p className="text-xs opacity-70 mb-4">{author}</p>

        <div
          className="w-10 h-[2px] mb-4"
          style={{ backgroundColor: config.accent_color || "#B55029" }}
        />

        {/* Body preview lines (1 or 2 columns) */}
        <div
          className={`${bodyFontClass} ${
            config.columns === 2 ? "grid grid-cols-2 gap-3" : "space-y-2.5"
          }`}
          style={{
            fontSize: `${Math.max(9, Math.min(13, config.body_size - 1))}px`,
            lineHeight: config.line_height || 1.55,
          }}
        >
          <p className="opacity-85">
            Three rounds, no shortcuts. The beans are washed, roasted, ground and brewed in front
            of you, and nobody is allowed to hurry the jebena.
          </p>
          <p className="opacity-75">
            I started drafting the same way: one pass for the idea, one for the shape, and one for
            the sound of every sentence aloud.
          </p>
        </div>

        {config.include_highlights && !compact && (
          <div
            className="mt-4 pl-2.5 border-l-2 text-[10px] italic opacity-75"
            style={{ borderColor: config.accent_color || "#B55029" }}
          >
            “Read it aloud, then cut the first line.”
          </div>
        )}
      </div>

      {/* Footer & Optional QR badge */}
      <div className="pt-4 mt-4 border-t border-black/10 flex items-end justify-between gap-2">
        <div className="flex items-center gap-1.5 text-[10px] opacity-65">
          <TibebMark size={12} variant="mono" />
          {config.page_numbers ? (
            <span>{config.footer_label || "Tibeb"} · page 1</span>
          ) : (
            <span>{config.masthead_title || "Tibeb"}</span>
          )}
        </div>
        {config.qr_link && (
          <div
            className="w-7 h-7 rounded-[3px] border border-black/25 p-0.5 grid grid-cols-3 gap-[1.5px]"
            title="QR link to original post"
          >
            {[1, 1, 0, 1, 0, 1, 0, 1, 1].map((bit, i) => (
              <span
                key={i}
                className="block rounded-[0.5px]"
                style={{ backgroundColor: bit ? config.ink_color || "#1E1914" : "transparent" }}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
