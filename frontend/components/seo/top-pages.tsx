"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import {
  Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis,
} from "recharts";
import { ChevronDown, Download, ExternalLink, Globe, HelpCircle, Loader2, Lock, Monitor, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; status?: string; label?: string; hint?: string };
type PageRow = {
  url?: string;
  traffic?: number;
  traffic_pct?: number | null;
  keywords?: number;
  traffic_diff?: Cell;
  main_keyword?: Cell;
  referring_domains?: Cell;
  llm_prompts?: Cell;
  intent?: Cell;
  source_organic?: boolean;
};

const FAQS = [
  {
    q: "What is Top Pages?",
    a: "The Organic Rankings Pages report. It lists URLs on a domain that currently rank in Google’s top 100 for the United States desktop Labs index, with estimated traffic per URL.",
  },
  {
    q: "Is this Google Search Console traffic?",
    a: "No. Traffic is DataForSEO Labs estimated traffic volume (search volume × CTR). It is not GSC clicks and not Traffic & Market clickstream visits.",
  },
  {
    q: "Why do I only see 10 or 50 URLs?",
    a: "This lookup requests DataForSEO Labs relevant_pages with a cap of 10 rows on Free and 50 on paid plans. Semrush’s 10,000–50,000 row index is not claimed.",
  },
  {
    q: "Does opening this page spend credits?",
    a: "No. GET is cache-only. Analyze spends one daily request and vendor credits, even when a 24-hour cache is returned.",
  },
  {
    q: "Why is Traffic difference Not implemented?",
    a: "Month-over-month change needs two Labs snapshots. We store one current snapshot and do not invent a previous period.",
  },
  {
    q: "What about Main keyword, referring domains, and LLM prompts?",
    a: "Those need extra vendor calls per URL (ranked keywords, backlinks, LLM mentions). They stay Not implemented.",
  },
  {
    q: "Can I filter by AI Overviews, ChatGPT, or Gemini?",
    a: "Sources besides Organic stay Not implemented. This lookup is organic ranking URLs only.",
  },
  {
    q: "How is Traffic % calculated?",
    a: "Page ETV divided by the domain’s cached Labs ETV when a Domain Overview / Organic Rankings snapshot already exists. If that snapshot is missing, Traffic % stays —.",
  },
  {
    q: "Is this Traffic & Market Top Pages?",
    a: "No. Traffic & Market uses clickstream unique visitors and channel mix. This is the SEO Toolkit Organic Rankings Pages report.",
  },
  {
    q: "Which countries and devices are included?",
    a: "Google United States desktop only. UK/DE chips stay 0. Mobile, historical dates, and subfolder/URL scope stay Not implemented.",
  },
];

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(1);
}

function fmtPct(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  return `${v.toFixed(1)}%`;
}

function CellView({ cell, money }: { cell?: Cell; money?: boolean }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400">{cell.label || "Not implemented"}</span>;
  }
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  if (money) {
    const v = Number(cell.value);
    if (!Number.isFinite(v) || v <= 0) return <span className="text-slate-400">—</span>;
    return <span className="tabular-nums">{v >= 1000 ? `$${fmtNum(v)}` : `$${v.toFixed(1)}`}</span>;
  }
  return <span className="tabular-nums">{fmtNum(cell.value)}</span>;
}

function Spark({ ok }: { ok: boolean }) {
  return (
    <svg width="72" height="22" viewBox="0 0 72 22" className="mt-2 block" aria-hidden>
      <path d="M2 18 H62" stroke="#e2e8f0" strokeDasharray="2 3" />
      {ok ? <rect x="62" y="6" width="6" height="12" fill="#ff642d" /> : null}
    </svg>
  );
}

export function TopPagesPanel({
  projectId,
  defaultDomain,
}: {
  projectId?: number;
  defaultDomain?: string;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [domain, setDomain] = useState(defaultDomain || "");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [query, setQuery] = useState("");
  const [source, setSource] = useState("organic");
  const [openFaq, setOpenFaq] = useState<number | null>(null);

  useEffect(() => {
    if (defaultDomain && !domain) setDomain(defaultDomain);
  }, [defaultDomain, domain]);

  const load = async () => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getTopPages(projectId, domain.trim() || defaultDomain, {});
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const analyze = async (refresh = false) => {
    if (!projectId) return;
    setSearching(true);
    try {
      const res = await dashboardApi.getTopPages(
        projectId,
        domain.trim() || defaultDomain,
        refresh ? { refresh: true } : { fetch: true }
      );
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      const msg = err?.response?.data?.error?.message || "Analyze failed.";
      toast(msg);
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const overview = reports.overview ?? {};
  const honesty = reports.honesty || data?.message || "";
  const host = data?.domain || domain.replace(/^https?:\/\//, "").replace(/\/.*$/, "") || "—";
  const pageCount = overview.pages?.status === "ok" ? Number(overview.pages.value) || 0 : 0;
  const buckets: any[] = reports.trend?.buckets ?? [];
  const chartData = useMemo(() => {
    const row: Record<string, number | string> = { period: "Current" };
    for (const b of buckets) row[b.label] = b.value;
    return [row];
  }, [buckets]);

  const dateLabel = data?.fetched_at
    ? new Date(data.fetched_at).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" })
    : "—";

  const rows: PageRow[] = Array.isArray(reports.pages) ? reports.pages : [];
  const visible = rows.filter((r) => {
    if (source !== "organic") return false;
    if (!query.trim()) return true;
    return String(r.url || "").toLowerCase().includes(query.trim().toLowerCase());
  });

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is included on SEO and above.");
      return;
    }
    if (!visible.length) {
      toast("No pages to export yet.");
      return;
    }
    const header = "url,traffic,traffic_pct,keywords";
    const lines = visible.map((r) =>
      [r.url, r.traffic, r.traffic_pct ?? "", r.keywords]
        .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(",")
    );
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `top-pages-${data?.domain || "export"}.csv`;
    a.click();
  };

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
        <form
          className="flex flex-wrap items-center gap-2 px-4 py-2.5 border-b border-slate-100"
          onSubmit={(e) => { e.preventDefault(); analyze(false); }}
        >
          <div className="relative flex-1 min-w-[220px] max-w-xl">
            <Globe className="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
            <input
              value={domain}
              onChange={(e) => setDomain(e.target.value)}
              placeholder="example.com"
              className="w-full h-9 pl-8 pr-3 text-[13px] border border-slate-200 bg-white rounded-sm"
            />
          </div>
          <select disabled className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm">
            <option>Root Domain</option>
          </select>
          <button
            type="submit"
            disabled={searching || !projectId}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white bg-slate-900 disabled:opacity-60 rounded-sm"
          >
            {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
            Analyze
          </button>
        </form>

        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}
            <span>SEO</span>
            {" › "}
            <Link href="/seo/organic-rankings" className="hover:text-slate-600">Organic Rankings</Link>
            {" › "}
            <span className="text-slate-600">Top Pages</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Top Pages: {host}
            </h1>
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
              title={limits.export_csv ? "CSV of this lookup" : "Export is included on SEO and above"}
              className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-50 rounded-sm"
            >
              <Download className="w-3.5 h-3.5" /> Export
            </button>
          </div>

          <div className="mt-2 flex flex-wrap items-center gap-3 text-[12px] text-slate-600">
            <div className="inline-flex items-center gap-1 border border-slate-200 rounded-sm overflow-hidden bg-white">
              <span className="px-2.5 h-7 inline-flex items-center gap-1.5 border-b-2" style={{ borderColor: ORANGE }}>
                <span className="text-[11px]">🇺🇸</span> US {pageCount || "—"}
              </span>
              <span className="px-2.5 h-7 inline-flex items-center gap-1.5 text-slate-400" title="This lookup is Google United States only.">
                🇬🇧 UK 0
              </span>
              <span className="px-2.5 h-7 inline-flex items-center gap-1.5 text-slate-400" title="This lookup is Google United States only.">
                🇩🇪 DE 0
              </span>
            </div>
            <span className="inline-flex items-center gap-1">
              Device: <Monitor className="w-3.5 h-3.5" /> Desktop
            </span>
            <span>Date: <span className="font-medium text-slate-800">{dateLabel}</span></span>
            <span>Currency: USD</span>
          </div>
        </div>
      </div>

      <div className="px-4 py-4 space-y-4 max-w-[1180px]">
        {data?.configured === false ? (
          <p className="text-[13px] text-slate-600">{data.message}</p>
        ) : null}

        <div className="grid grid-cols-2 md:grid-cols-4 bg-white border border-slate-200">
          {[
            { key: "pages", label: "Pages" },
            { key: "traffic", label: "Traffic" },
            { key: "traffic_cost", label: "Traffic Cost", money: true },
            { key: "cited_pages", label: "Cited Pages" },
          ].map((m, i) => {
            const cell: Cell = overview[m.key] ?? { status: "empty" };
            const ok = cell.status === "ok" && cell.value != null;
            return (
              <div key={m.key} className={`px-4 py-3 min-h-[96px] ${i ? "border-l border-slate-200" : ""}`}>
                <p className="text-[12px] text-slate-500">{m.label}</p>
                <p className="mt-0.5 text-[22px] font-semibold text-slate-900 leading-tight">
                  <CellView cell={cell} money={m.money} />
                </p>
                <Spark ok={ok} />
              </div>
            );
          })}
        </div>

        <div className="bg-white border border-slate-200 p-4">
          <h2 className="text-[15px] font-semibold text-slate-900">Pages and traffic trend</h2>
          <p className="text-[12px] text-slate-400 mt-1">Current Labs snapshot. Monthly history is not stored.</p>
          {buckets.length === 0 ? (
            <p className="text-[13px] text-slate-400 mt-8 mb-4">—</p>
          ) : (
            <div className="h-[220px] mt-3">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={chartData} barCategoryGap="28%">
                  <CartesianGrid vertical={false} stroke="#eef2f7" />
                  <XAxis dataKey="period" tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                  <YAxis tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                  <Tooltip />
                  <Legend wrapperStyle={{ fontSize: 12 }} />
                  {buckets.map((b: any) => (
                    <Bar key={b.key} dataKey={b.label} fill={b.color} maxBarSize={48} />
                  ))}
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
          <p className="text-[11px] text-slate-400 mt-1">{reports.trend?.hint}</p>
        </div>

        <div className="bg-white border border-slate-200">
          <div className="px-4 py-3 border-b border-slate-100 flex flex-wrap items-center gap-2">
            <h2 className="text-[15px] font-semibold text-slate-900">Pages</h2>
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Filter URLs"
              className="ml-auto h-8 w-48 px-2 text-[12px] border border-slate-200 rounded-sm"
            />
            <select
              value={source}
              onChange={(e) => setSource(e.target.value)}
              className="h-8 px-2 text-[12px] border border-slate-200 bg-white rounded-sm"
            >
              <option value="organic">Sources: Organic</option>
            </select>
          </div>
          <div className="px-4 py-2 flex flex-wrap gap-2 text-[11px] text-slate-400">
            <span className="inline-flex items-center gap-1 px-2 h-6 border border-slate-200 bg-slate-50">Organic</span>
            {["AI Overviews", "AI Mode", "ChatGPT", "Gemini"].map((label) => (
              <span key={label} className="inline-flex items-center gap-1 px-2 h-6 border border-slate-100 text-slate-400" title="Not implemented">
                <Lock className="w-3 h-3" /> {label}
              </span>
            ))}
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">URL</th>
                  <th className="text-right py-2">Traffic</th>
                  <th className="text-right py-2">Traffic diff</th>
                  <th className="text-right py-2">Traffic %</th>
                  <th className="text-right py-2">Keywords</th>
                  <th className="text-left pl-4 py-2">Main keyword</th>
                  <th className="text-left py-2">Ref. domains</th>
                  <th className="text-left py-2">LLM prompts</th>
                  <th className="text-left px-4 py-2">Intent</th>
                </tr>
              </thead>
              <tbody>
                {visible.length === 0 ? (
                  <tr>
                    <td colSpan={9} className="px-4 py-8 text-center text-slate-400">
                      {data?.message || "Enter a domain and click Analyze. Empty cells stay —."}
                    </td>
                  </tr>
                ) : visible.map((r) => (
                  <tr key={r.url} className="border-t border-slate-100">
                    <td className="px-4 py-2 font-medium text-slate-900 truncate max-w-[280px]">
                      {r.url ? (
                        <a href={r.url} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 hover:text-slate-700">
                          {String(r.url).replace(/^https?:\/\//, "")} <ExternalLink className="w-3 h-3" />
                        </a>
                      ) : "—"}
                    </td>
                    <td className="py-2 text-right tabular-nums">{Number.isFinite(Number(r.traffic)) && Number(r.traffic) > 0 ? fmtNum(r.traffic) : "—"}</td>
                    <td className="py-2 text-right"><CellView cell={r.traffic_diff} /></td>
                    <td className="py-2 text-right tabular-nums">{fmtPct(r.traffic_pct)}</td>
                    <td className="py-2 text-right tabular-nums">{r.keywords ? r.keywords : "—"}</td>
                    <td className="pl-4 py-2"><CellView cell={r.main_keyword} /></td>
                    <td className="py-2"><CellView cell={r.referring_domains} /></td>
                    <td className="py-2"><CellView cell={r.llm_prompts} /></td>
                    <td className="px-4 py-2"><CellView cell={r.intent} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="px-4 py-3 text-[11px] text-slate-400 border-t border-slate-100">
            Showing up to {limits.results_per_report ?? 10} URLs from DataForSEO Labs relevant_pages (Google US).
          </p>
        </div>

        <div className="grid md:grid-cols-3 gap-4">
          <Box title="AI Overviews / AI Mode / ChatGPT / Gemini">
            <p className="text-[13px] text-slate-400">Not implemented</p>
            <p className="text-[11px] text-slate-400 mt-1">Cross-channel source tags need LLM mention data we do not pull here.</p>
          </Box>
          <Box title="Historical date">
            <p className="text-[13px] text-slate-400">{reports.historical_trend?.locked ? "Upgrade to Pro+" : "Not implemented"}</p>
            <p className="text-[11px] text-slate-400 mt-1">Monthly page and cited-page history is not stored.</p>
          </Box>
          <Box title="Organic Rankings">
            <Link href="/seo/organic-rankings" className="text-[13px] font-medium" style={{ color: ORANGE }}>
              Open Organic Rankings
            </Link>
            <p className="text-[11px] text-slate-400 mt-1">Top Pages is the Pages report of Organic Rankings.</p>
          </Box>
        </div>

        <div className="bg-white border border-slate-200">
          <div className="px-4 py-3 border-b border-slate-100 flex items-center gap-2">
            <HelpCircle className="w-4 h-4 text-slate-400" />
            <h2 className="text-[15px] font-semibold text-slate-900">FAQ</h2>
          </div>
          <ul>
            {FAQS.map((item, i) => (
              <li key={item.q} className="border-t border-slate-100">
                <button
                  type="button"
                  className="w-full flex items-center justify-between px-4 py-3 text-left text-[13px] font-medium text-slate-800"
                  onClick={() => setOpenFaq(openFaq === i ? null : i)}
                >
                  {item.q}
                  <ChevronDown className={`w-4 h-4 text-slate-400 ${openFaq === i ? "rotate-180" : ""}`} />
                </button>
                {openFaq === i ? (
                  <p className="px-4 pb-3 text-[13px] text-slate-600">{item.a}</p>
                ) : null}
              </li>
            ))}
          </ul>
        </div>

        <p className="text-[11px] text-slate-400 pb-8">{honesty}</p>
      </div>
    </div>
  );
}

function Box({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="bg-white border border-slate-200 p-4">
      <h3 className="text-[14px] font-semibold text-slate-800 mb-2">{title}</h3>
      {children}
    </div>
  );
}
