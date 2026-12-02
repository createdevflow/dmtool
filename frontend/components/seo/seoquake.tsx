"use client";

import { useEffect, useState, type ReactNode } from "react";
import Link from "next/link";
import { Download, Globe, Loader2, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { FaqBlock } from "./topic-research";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type TabId = "page" | "audit" | "density" | "links" | "schema" | "semrush";

const TABS: { id: TabId; label: string }[] = [
  { id: "page", label: "Page Info" },
  { id: "audit", label: "Audit" },
  { id: "density", label: "Keyword Density" },
  { id: "links", label: "Links" },
  { id: "schema", label: "Schema" },
  { id: "semrush", label: "Semrush" },
];

const FAQS = [
  { q: "Is this the SEOquake extension?", a: "No. This is an in-app URL inspector using our crawler. SEObar and SERP Overlay stay Not implemented. The Chrome extension lives on the Chrome Web Store." },
  { q: "What does Inspect crawl?", a: "The single URL you enter: title, meta, H1s, links, keyword density, HTTPS, indexability, and JSON-LD on that page. It is not Site Audit." },
  { q: "Does opening the page spend a request?", a: "No. GET is cache-only. Inspect spends one daily request even when a 24-hour cache is returned." },
  { q: "What is the Semrush tab?", a: "The extension shows Semrush Rank, organic traffic, and backlinks. We never invent Semrush Rank or Authority Score. Cached Domain Overview Labs ETV may appear when a snapshot exists." },
  { q: "Why are some checks Not implemented?", a: "SERP Overlay and SEObar are Chrome-only. Moz DA, monthly visits, and Authority Score stay Not implemented." },
  { q: "Can I export?", a: "Export CSV is off on Free. SEO and above can download the visible table for Density or Links." },
];

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(1);
}

function CellView({ cell }: { cell?: Cell }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400">{cell.label || "Not implemented"}</span>;
  }
  if (cell.text) return <span>{cell.text}</span>;
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  return <span className="tabular-nums">{fmtNum(cell.value)}</span>;
}

function Box({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="bg-white border border-slate-200 p-4">
      <h3 className="text-[14px] font-semibold text-slate-800 mb-2">{title}</h3>
      {children}
    </div>
  );
}

export function SEOquakePanel({
  projectId,
  defaultDomain,
}: {
  projectId?: number;
  defaultDomain?: string;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [url, setUrl] = useState(defaultDomain || "");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [tab, setTab] = useState<TabId>("page");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  useEffect(() => {
    if (defaultDomain && !url) setUrl(defaultDomain);
  }, [defaultDomain, url]);

  const load = async () => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getSEOquake(projectId, url.trim() || defaultDomain, {});
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const inspect = async (refresh = false) => {
    if (!projectId) return;
    setSearching(true);
    try {
      const res = await dashboardApi.getSEOquake(projectId, url.trim() || defaultDomain, refresh ? { refresh: true } : { fetch: true });
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Inspect failed.");
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const page = reports.page ?? {};
  const checks: any[] = Array.isArray(reports.checks) ? reports.checks : [];
  const density: any[] = Array.isArray(reports.density) ? reports.density : [];
  const links: any[] = Array.isArray(reports.links) ? reports.links : [];
  const markup = reports.markup ?? {};
  const semrush = reports.semrush ?? {};
  const honesty = reports.honesty || data?.message || "";
  const dateLabel = data?.fetched_at
    ? new Date(data.fetched_at).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" })
    : "—";

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    let header = "";
    let lines: unknown[][] = [];
    if (tab === "density") {
      header = "word,count,percent";
      lines = density.map((r: any) => [r.word, r.count, r.percent]);
    } else if (tab === "links") {
      header = "href,text,internal,nofollow";
      lines = links.map((r: any) => [r.href, r.text, r.internal, r.nofollow]);
    } else if (tab === "audit") {
      header = "label,status,detail";
      lines = checks.map((r: any) => [r.label, r.status, r.detail]);
    } else {
      header = "metric,value";
      lines = [
        ["title", page.title?.text ?? ""],
        ["status_code", page.status_code?.value ?? ""],
        ["word_count", page.word_count?.value ?? ""],
      ];
    }
    if (!lines.length) {
      toast("Nothing to export yet.");
      return;
    }
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "seoquake-inspect.csv";
    a.click();
  };

  if (loading) {
    return (
      <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center" style={{ background: PAGE_BG }}>
        <Loader2 className="w-8 h-8 animate-spin text-slate-300" />
      </div>
    );
  }

  const metrics = [
    { key: "title", label: "Title" },
    { key: "status_code", label: "HTTP" },
    { key: "word_count", label: "Words" },
    { key: "h1_count", label: "H1s" },
    { key: "https", label: "HTTPS" },
    { key: "indexable", label: "Indexability" },
  ];

  return (
    <div className="min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="sticky top-0 z-20 bg-white border-b border-slate-200">
        <form
          className="flex flex-wrap items-center gap-2 px-4 py-2.5 border-b border-slate-100"
          onSubmit={(e) => { e.preventDefault(); inspect(false); }}
        >
          <div className="relative flex-1 min-w-[220px] max-w-xl">
            <Globe className="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
            <input
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              placeholder="https://example.com/page"
              className="w-full h-9 pl-8 pr-3 text-[13px] border border-slate-200 bg-white rounded-sm"
            />
          </div>
          <button
            type="submit"
            disabled={searching || !projectId}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
            style={{ background: ORANGE }}
          >
            {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
            Inspect
          </button>
        </form>
        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <span className="text-slate-600">Extras</span>
            {" › "}
            <span className="text-slate-600">SEOquake</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">SEOquake</h1>
            {limits.plan_label ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {limits.plan_label}
              </span>
            ) : null}
            <span className="text-[11px] text-slate-400">
              {data?.used_today ?? 0}/{limits.requests_per_day ?? 10} today
            </span>
            <button
              type="button"
              onClick={exportCSV}
              disabled={!limits.export_csv}
              className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-50 rounded-sm"
            >
              <Download className="w-3.5 h-3.5" /> Export
            </button>
          </div>
          <p className="mt-1 text-[12px] text-slate-500">In-app page inspector · Date: {dateLabel}. Not the Chrome extension.</p>
        </div>
        <div className="flex flex-wrap items-center gap-5 px-4 text-[13px] border-t border-slate-100">
          {TABS.map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => setTab(t.id)}
              className={`h-10 inline-flex items-center gap-1 border-b-2 ${tab === t.id ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      <div className="px-4 py-4 space-y-4 max-w-[1180px]">
        {data?.configured === false ? <p className="text-[13px] text-slate-600">{data.message}</p> : null}

        {tab === "page" && (
          <>
            <div className="grid grid-cols-2 md:grid-cols-6 bg-white border border-slate-200">
              {metrics.map((m, i) => {
                const cell: Cell = page[m.key] ?? { status: "empty" };
                return (
                  <div key={m.key} className={`px-4 py-3 min-h-[88px] ${i ? "border-l border-slate-200" : ""}`}>
                    <p className="text-[12px] text-slate-500">{m.label}</p>
                    <p className="mt-0.5 text-[16px] font-semibold text-slate-900 leading-tight break-words"><CellView cell={cell} /></p>
                  </div>
                );
              })}
            </div>
            <div className="grid md:grid-cols-2 gap-4">
              <Box title="Meta description"><CellView cell={page.meta_description} /></Box>
              <Box title="Canonical"><CellView cell={page.canonical} /></Box>
              <Box title="Viewport"><CellView cell={page.viewport} /></Box>
              <Box title="Images missing alt"><CellView cell={page.images_missing_alt} /></Box>
            </div>
            <Box title="H1s">
              {!(reports.h1s || []).length ? <p className="text-[13px] text-slate-400">—</p> : (
                <ul className="text-[13px] space-y-1">{(reports.h1s as string[]).map((h) => <li key={h}>{h}</li>)}</ul>
              )}
            </Box>
            <p className="text-[13px] text-slate-500">{honesty}</p>
          </>
        )}

        {tab === "audit" && (
          <div className="bg-white border border-slate-200">
            <div className="px-4 py-3 border-b border-slate-100"><h2 className="text-[15px] font-semibold">On-page checks</h2></div>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">Check</th>
                  <th className="text-left py-2">Status</th>
                  <th className="text-left px-4 py-2">Detail</th>
                </tr>
              </thead>
              <tbody>
                {checks.length === 0 ? (
                  <tr><td colSpan={3} className="px-4 py-6 text-slate-400">{data?.message || "—"}</td></tr>
                ) : checks.map((r: any, i: number) => (
                  <tr key={`${r.label}-${i}`} className="border-t border-slate-100">
                    <td className="px-4 py-2">{r.label}</td>
                    <td className="py-2">{r.status || "—"}</td>
                    <td className="px-4 py-2 text-slate-600">{r.detail || "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {tab === "density" && (
          <div className="bg-white border border-slate-200">
            <div className="px-4 py-3 border-b border-slate-100"><h2 className="text-[15px] font-semibold">Keyword density</h2></div>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">Word</th>
                  <th className="text-right py-2">Count</th>
                  <th className="text-right px-4 py-2">%</th>
                </tr>
              </thead>
              <tbody>
                {density.length === 0 ? (
                  <tr><td colSpan={3} className="px-4 py-6 text-slate-400">{data?.message || "—"}</td></tr>
                ) : density.map((r: any) => (
                  <tr key={r.word} className="border-t border-slate-100">
                    <td className="px-4 py-2">{r.word}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.count)}</td>
                    <td className="px-4 py-2 text-right tabular-nums">{r.percent != null ? Number(r.percent).toFixed(1) : "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {tab === "links" && (
          <div className="bg-white border border-slate-200">
            <div className="px-4 py-3 border-b border-slate-100"><h2 className="text-[15px] font-semibold">Links on this page</h2></div>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">URL</th>
                  <th className="text-left py-2">Anchor</th>
                  <th className="text-right py-2">Internal</th>
                  <th className="text-right px-4 py-2">Follow</th>
                </tr>
              </thead>
              <tbody>
                {links.length === 0 ? (
                  <tr><td colSpan={4} className="px-4 py-6 text-slate-400">{data?.message || "—"}</td></tr>
                ) : links.map((r: any, i: number) => (
                  <tr key={`${r.href}-${i}`} className="border-t border-slate-100">
                    <td className="px-4 py-2 truncate max-w-[320px]">{r.href || "—"}</td>
                    <td className="py-2 truncate max-w-[160px]">{r.text || "—"}</td>
                    <td className="py-2 text-right">{r.internal ? "yes" : "no"}</td>
                    <td className="px-4 py-2 text-right">{r.nofollow ? "nofollow" : "follow"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {tab === "schema" && (
          <Box title="JSON-LD on this page">
            <p className="text-[13px] text-slate-600">
              {markup.present ? (markup.types || []).join(", ") || "Present" : "—"}
            </p>
            <p className="text-[12px] text-slate-400 mt-2">Homepage-style parse of this URL only. Not a rich-results validator.</p>
          </Box>
        )}

        {tab === "semrush" && (
          <>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
              <Box title="Semrush Rank"><CellView cell={semrush.semrush_rank} /></Box>
              <Box title="Authority Score"><CellView cell={semrush.authority_score} /></Box>
              <Box title="Moz DA"><CellView cell={semrush.moz_da} /></Box>
              <Box title="Monthly visits"><CellView cell={semrush.monthly_visits} /></Box>
              <Box title="Organic ETV"><CellView cell={semrush.organic_etv} /></Box>
              <Box title="Organic keywords"><CellView cell={semrush.organic_count} /></Box>
              <Box title="Traffic cost"><CellView cell={semrush.traffic_cost} /></Box>
              <Box title="Backlinks"><CellView cell={semrush.backlinks} /></Box>
            </div>
            <Box title="SERP Overlay"><CellView cell={reports.serp_overlay} /></Box>
            <Box title="SEObar"><CellView cell={reports.seobar} /></Box>
          </>
        )}

        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
      </div>
    </div>
  );
}
