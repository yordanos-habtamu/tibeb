"use client";

import React from "react";

export function TibebMark({
  size = 28,
  variant = "color",
  className = "",
}: {
  size?: number;
  variant?: "color" | "mono" | "on-indigo";
  className?: string;
}) {
  const outer = variant === "mono" ? "#1E1914" : "#B55029";
  const mid = variant === "on-indigo" ? "#F6F0E4" : "#FAF6EE";
  const inner = variant === "mono" ? "#1E1914" : "#252E5B";

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 40 40"
      fill="none"
      aria-hidden="true"
      className={className}
    >
      <polygon points="20,2 38,20 20,38 2,20" fill={outer} />
      <polygon points="20,9.5 30.5,20 20,30.5 9.5,20" fill={mid} />
      <polygon points="20,14.5 25.5,20 20,25.5 14.5,20" fill={inner} />
    </svg>
  );
}

export function TibebLogo({
  showMark = true,
  size = "md",
  dark = false,
}: {
  showMark?: boolean;
  size?: "sm" | "md" | "lg";
  dark?: boolean;
}) {
  const sizes = {
    sm: { mark: 22, title: "text-xl", am: "text-xs" },
    md: { mark: 28, title: "text-2xl", am: "text-sm" },
    lg: { mark: 36, title: "text-3xl", am: "text-base" },
  }[size];

  return (
    <span className="inline-flex items-center gap-2.5 select-none">
      {showMark && <TibebMark size={sizes.mark} variant={dark ? "on-indigo" : "color"} />}
      <span className="inline-flex items-baseline gap-2">
        <span
          className={`font-display font-bold tracking-tight ${sizes.title} ${
            dark ? "text-[#FAF6EE]" : "text-[#1E1914]"
          }`}
        >
          Tibeb
        </span>
        <span
          className={`font-ethiopic font-semibold tracking-wide ${sizes.am} ${
            dark ? "text-[#E39A76]" : "text-[#B55029]"
          }`}
        >
          ጥበብ
        </span>
      </span>
    </span>
  );
}

/** Signature woven Ethiopian tibeb diamond border band */
export function TibebBorderBand({
  height = 10,
  accentColor = "#B55029",
  indigoColor = "#252E5B",
  className = "",
}: {
  height?: number;
  accentColor?: string;
  indigoColor?: string;
  className?: string;
}) {
  const uid = React.useId().replace(/:/g, "");
  return (
    <div
      className={`w-full overflow-hidden leading-none ${className}`}
      style={{ height }}
      aria-hidden="true"
    >
      <svg className="w-full h-full block" preserveAspectRatio="none">
        <defs>
          <pattern
            id={`tibeb-band-${uid}`}
            width={height * 1.4}
            height={height}
            patternUnits="userSpaceOnUse"
          >
            <rect width={height * 1.4} height={height} fill={indigoColor} />
            <polygon
              points={`${height * 0.7},${height * 0.08} ${height * 1.32},${height * 0.5} ${height * 0.7},${height * 0.92} ${height * 0.08},${height * 0.5}`}
              fill={accentColor}
            />
            <polygon
              points={`${height * 0.7},${height * 0.34} ${height * 0.9},${height * 0.5} ${height * 0.7},${height * 0.66} ${height * 0.5},${height * 0.5}`}
              fill={indigoColor}
            />
          </pattern>
        </defs>
        <rect width="100%" height="100%" fill={`url(#tibeb-band-${uid})`} />
      </svg>
    </div>
  );
}

export function UserAvatar({
  name,
  avatarUrl,
  size = "md",
  tone = "indigo",
}: {
  name: string;
  avatarUrl?: string;
  size?: "sm" | "md" | "lg";
  tone?: "indigo" | "clay" | "ink";
}) {
  const initials = (name || "TB")
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((w) => w[0].toUpperCase())
    .join("");

  const dims = {
    sm: "w-8 h-8 text-xs",
    md: "w-10 h-10 text-sm",
    lg: "w-16 h-16 text-xl",
  }[size];

  const bg = {
    indigo: "bg-[#252E5B] text-[#FAF6EE]",
    clay: "bg-[#B55029] text-[#FFFDF9]",
    ink: "bg-[#1E1914] text-[#FAF6EE]",
  }[tone];

  if (avatarUrl) {
    return (
      <img
        src={avatarUrl}
        alt={name}
        className={`${dims} rounded-full object-cover border border-[#1E1914]/20 shrink-0`}
      />
    );
  }
  return (
    <span
      className={`${dims} ${bg} rounded-full inline-flex items-center justify-center font-bold tracking-wide shrink-0 shadow-xs`}
    >
      {initials || "TB"}
    </span>
  );
}
