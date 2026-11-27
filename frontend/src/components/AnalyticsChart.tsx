"use client";

import React, { useMemo, useState } from "react";

export function formatUSD(cents: number, showDecimals = true): string {
  const val = (cents || 0) / 100;
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: showDecimals ? 2 : 0,
    maximumFractionDigits: showDecimals ? 2 : 0,
  }).format(val);
}

export interface ChartMetricOption {
  key: string;
  label: string;
  color: string;
  format?: (val: number) => string;
}

export function AnalyticsChart<T extends { date: string }>({
  title,
  subtitle,
  data,
  metrics,
  days,
  onDaysChange,
}: {
  title: string;
  subtitle?: string;
  data: T[];
  metrics: ChartMetricOption[];
  days: number;
  onDaysChange: (days: number) => void;
}) {
  const [activeKey, setActiveKey] = useState(metrics[0]?.key || "");
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null);

  const activeMetric = metrics.find((m) => m.key === activeKey) || metrics[0];

  const { values, total, maxVal } = useMemo(() => {
    const vals = data.map((row) => {
      const raw = (row as unknown as Record<string, unknown>)[activeMetric?.key || ""];
      return typeof raw === "number" ? raw : 0;
    });
    const sum = vals.reduce((a, b) => a + b, 0);
    const max = Math.max(...vals, 1);
    return { values: vals, total: sum, maxVal: max };
  }, [data, activeMetric]);

  const fmt = (v: number) => (activeMetric?.format ? activeMetric.format(v) : v.toLocaleString());

  const hoveredPoint =
    hoveredIdx !== null && data[hoveredIdx]
      ? { date: data[hoveredIdx].date, value: values[hoveredIdx] }
      : null;

  // Format short axis labels (start, mid, end)
  const formatShortDate = (iso: string) => {
    const d = new Date(iso + "T00:00:00Z");
    return d.toLocaleDateString("en-US", { month: "short", day: "numeric", timeZone: "UTC" });
  };

  return (
    <div className="tibeb-card p-5 sm:p-6">
      <div className="flex flex-wrap items-start justify-between gap-3 mb-5">
        <div>
          <h2 className="font-display text-xl font-bold text-[#1E1914]">{title}</h2>
          {subtitle && <p className="text-xs text-[#5C5349] mt-0.5">{subtitle}</p>}
        </div>

        {/* 7D / 30D / 90D Range Toggle */}
        <div className="inline-flex items-center rounded-xl border border-[#1E1914]/20 bg-[#F6F0E4] p-1">
          {[7, 30, 90].map((d) => (
            <button
              key={d}
              type="button"
              onClick={() => onDaysChange(d)}
              className={`px-3 py-1 rounded-lg text-xs font-semibold transition cursor-pointer ${
                days === d
                  ? "bg-[#1E1914] text-[#FAF6EE]"
                  : "text-[#5C5349] hover:text-[#1E1914]"
              }`}
            >
              {d}D
            </button>
          ))}
        </div>
      </div>

      {/* Medium / Substack Style Clickable Metric Selector Pills */}
      <div className="flex flex-wrap items-center gap-2 mb-5">
        {metrics.map((m) => {
          const isActive = m.key === activeMetric?.key;
          const mSum = data.reduce((acc, row) => {
            const raw = (row as unknown as Record<string, unknown>)[m.key];
            return acc + (typeof raw === "number" ? raw : 0);
          }, 0);
          return (
            <button
              key={m.key}
              type="button"
              onClick={() => setActiveKey(m.key)}
              className={`px-3.5 py-2 rounded-xl border text-left transition cursor-pointer min-h-[44px] ${
                isActive
                  ? "bg-[#1E1914] text-[#FAF6EE] border-[#1E1914]"
                  : "bg-[#FFFDF9] text-[#1E1914] border-[#1E1914]/20 hover:border-[#1E1914]/50"
              }`}
            >
              <div className="flex items-center gap-1.5">
                <span
                  className="w-2 h-2 rounded-full shrink-0"
                  style={{ backgroundColor: m.color }}
                />
                <span
                  className={`text-[11px] font-semibold uppercase tracking-wide ${
                    isActive ? "text-[#D4CBC0]" : "text-[#5C5349]"
                  }`}
                >
                  {m.label}
                </span>
              </div>
              <p className="font-display text-base font-bold mt-0.5">
                {m.format ? m.format(mSum) : mSum.toLocaleString()}
              </p>
            </button>
          );
        })}
      </div>

      {/* Active Tooltip / Summary Bar */}
      <div className="flex items-center justify-between text-xs text-[#5C5349] mb-2 min-h-[20px]">
        {hoveredPoint ? (
          <span>
            <strong className="text-[#1E1914]">{formatShortDate(hoveredPoint.date)}:</strong>{" "}
            <strong style={{ color: activeMetric?.color }}>{fmt(hoveredPoint.value)}</strong>{" "}
            {activeMetric?.label.toLowerCase()}
          </span>
        ) : (
          <span>
            Last {days} days total:{" "}
            <strong className="text-[#1E1914]">{fmt(total)}</strong>{" "}
            {activeMetric?.label.toLowerCase()}
          </span>
        )}
        <span className="hidden sm:inline text-[11px]">Hover or tap bars for daily detail</span>
      </div>

      {/* Responsive SVG Bar Chart */}
      <div className="w-full h-48 sm:h-56 relative select-none">
        {data.length === 0 ? (
          <div className="h-full flex items-center justify-center text-sm text-[#7A7065]">
            No data in this window yet.
          </div>
        ) : (
          <svg
            viewBox={`0 0 ${Math.max(data.length * 16, 160)} 180`}
            preserveAspectRatio="none"
            className="w-full h-full overflow-visible"
            onMouseLeave={() => setHoveredIdx(null)}
          >
            {/* Subtle horizontal guide lines */}
            {[0, 0.25, 0.5, 0.75, 1].map((ratio) => {
              const y = 162 - ratio * 145;
              return (
                <line
                  key={ratio}
                  x1={0}
                  y1={y}
                  x2={data.length * 16}
                  y2={y}
                  stroke="#1E1914"
                  strokeOpacity={ratio === 0 ? 0.2 : 0.07}
                  strokeDasharray={ratio === 0 ? undefined : "3 3"}
                />
              );
            })}

            {values.map((val, idx) => {
              const barH = val > 0 ? Math.max((val / maxVal) * 142, 4) : 2;
              const x = idx * 16 + 2;
              const y = 162 - barH;
              const isHov = hoveredIdx === idx;
              return (
                <g
                  key={data[idx].date}
                  onMouseEnter={() => setHoveredIdx(idx)}
                  onClick={() => setHoveredIdx(idx)}
                  className="cursor-pointer"
                >
                  {/* Invisible wider hover target */}
                  <rect x={idx * 16} y={10} width={16} height={155} fill="transparent" />
                  <rect
                    x={x}
                    y={y}
                    width={11}
                    height={barH}
                    rx={3}
                    fill={val > 0 ? activeMetric?.color || "#B55029" : "#1E1914"}
                    fillOpacity={val > 0 ? (isHov ? 1 : 0.82) : 0.1}
                  />
                </g>
              );
            })}
          </svg>
        )}
      </div>

      {/* X-Axis Labels */}
      {data.length > 0 && (
        <div className="flex items-center justify-between text-[11px] text-[#7A7065] mt-1.5">
          <span>{formatShortDate(data[0].date)}</span>
          <span>{formatShortDate(data[Math.floor(data.length / 2)].date)}</span>
          <span>{formatShortDate(data[data.length - 1].date)}</span>
        </div>
      )}
    </div>
  );
}
