"use client";

import type { ReactNode } from "react";
import Link from "next/link";
import { Download, Loader2, Monitor } from "lucide-react";
import { FaqBlock } from "@/components/seo/topic-research";

export const ORANGE = "#ff642d";
export const PAGE_BG = "#f4f5f7";

export type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };

export function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(1);
}

export function CellView({ cell }: { cell?: Cell }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400">{cell.label || "Not implemented"}</span>;
  }
  if (cell.text) return <span>{cell.text}</span>;
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  return <span className="tabular-nums">{fmtNum(cell.value)}</span>;
}

export function Box({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="bg-white border border-slate-200 p-4">
      <h3 className="text-[14px] font-semibold text-slate-800 mb-2">{title}</h3>
      {children}
    </div>
  );
}

export function SocialShell({
  title,
  planLabel,
  loading,
  message,
  tabs,
  tab,
  onTab,
  onExport,
  exportEnabled,
  faqs,
  openFaq,
  setOpenFaq,
  children,
}: {
  title: string;
  planLabel?: string;
  loading?: boolean;
  message?: string;
  tabs: { id: string; label: string }[];
  tab: string;
  onTab: (id: string) => void;
  onExport?: () => void;
  exportEnabled?: boolean;
  faqs: { q: string; a: string }[];
  openFaq: number | null;
  setOpenFaq: (n: number | null) => void;
  children: ReactNode;
}) {
  if (loading) {
    return (
      <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center" style={{ background: PAGE_BG }}>
        <Loader2 className="w-8 h-8 animate-spin text-slate-300" />
      </div>
    );
  }
  return (
    <div className="min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="sticky top-0 z-20 bg-white border-b border-slate-200">
        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}Social{" › "}
            <span className="text-slate-600">{title}</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">{title}</h1>
            {planLabel ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {planLabel}
              </span>
            ) : null}
            {onExport ? (
              <button
                type="button"
                onClick={onExport}
                disabled={!exportEnabled}
                className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-50 rounded-sm"
              >
                <Download className="w-3.5 h-3.5" /> Export
              </button>
            ) : null}
          </div>
          <div className="mt-2 flex flex-wrap items-center gap-3 text-[12px] text-slate-600">
            <span className="inline-flex items-center gap-1.5 border-b-2 px-1" style={{ borderColor: ORANGE }}>🇺🇸 US</span>
            <span className="inline-flex items-center gap-1"><Monitor className="w-3.5 h-3.5" /> Desktop · English</span>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-5 px-4 text-[13px] border-t border-slate-100">
          {tabs.map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => onTab(t.id)}
              className={`h-10 inline-flex items-center gap-1 border-b-2 ${tab === t.id ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>
      <div className="px-4 py-4 space-y-4 max-w-[1180px]">
        {message ? <p className="text-[13px] text-slate-600">{message}</p> : null}
        {children}
        <FaqBlock items={faqs} openFaq={openFaq} setOpenFaq={setOpenFaq} />
      </div>
    </div>
  );
}
