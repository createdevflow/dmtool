"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import {
  Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis,
} from "recharts";
import { Download, Globe, Loader2, Monitor, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { FaqBlock } from "./topic-research";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };

const FAQS = [
  { q: "What is Referring Domains?", a: "A DataForSEO Backlinks referring_domains list for a root domain. It is a separate Link Building report, not a tab of Backlink Analytics only." },
  { q: "Is Rank Authority Score?", a: "No. Rank is DataForSEO Rank. Semrush Authority Score stays Not implemented." },
  { q: "Does opening this page spend credits?", a: "No. GET is cache-only. Analyze spends one daily request even when a 24-hour cache is returned. A Backlink Analytics snapshot for the same host is reused when present." },
  { q: "Why so few rows?", a: "Free 10 / SEO 50 / Pro+ 100 / Advanced 200. That is our vendor cap, not Semrush’s 10k–50k index." },
  { q: "What is New vs Lost?", a: "Monthly new and lost referring domains from timeseries_new_lost_summary when that section succeeds. Empty stays —." },
  { q: "Can I export?", a: "Export CSV is off on Free. SEO and above can download the visible table." },
];

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(0);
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

export function ReferringDomainsPanel({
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
  const [openFaq, setOpenFaq] = useState<number | null>(0);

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
      const res = await dashboardApi.getReferringDomains(projectId, domain.trim() || defaultDomain, {});
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const analyze = async () => {
    if (!projectId) return;
    setSearching(true);
    try {
      const res = await dashboardApi.getReferringDomains(projectId, domain.trim() || defaultDomain, { fetch: true });
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Analyze failed.");
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const honesty = reports.honesty || data?.message || "";
  const host = data?.domain || domain.replace(/^https?:\/\//, "").replace(/\/.*$/, "") || "—";
  const rows: any[] = Array.isArray(reports.referring) ? reports.referring : [];
  const visible = rows.filter((r) => !query.trim() || String(r.domain || "").toLowerCase().includes(query.trim().toLowerCase()));
  const newLost: any[] = Array.isArray(reports.new_lost) ? reports.new_lost : [];
  const chartData = useMemo(
    () => newLost.map((p) => ({
      date: String(p.date || "").slice(0, 7),
      New: p.new_referring_domains || 0,
      Lost: p.lost_referring_domains || 0,
    })),
    [newLost],
  );

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!visible.length) {
      toast("No referring domains to export yet.");
      return;
    }
    const header = "domain,rank,backlinks,referring_pages,spam_score,first_seen,country";
    const lines = visible.map((r) =>
      [r.domain, r.rank, r.backlinks, r.referring_pages, r.spam_score, r.first_seen, r.country]
        .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(",")
    );
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `referring-domains-${host || "export"}.csv`;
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
          onSubmit={(e) => { e.preventDefault(); analyze(); }}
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
            <option>United States</option>
          </select>
          <button
            type="submit"
            disabled={searching || !projectId}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
            style={{ background: ORANGE }}
          >
            {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
            Analyze
          </button>
        </form>

        <div className="px-4 pt-3 pb-3">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}Link Building{" › "}
            <span className="text-slate-600">Referring Domains</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Referring Domains{host && host !== "—" ? `: ${host}` : ""}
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
              className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-50 rounded-sm"
            >
              <Download className="w-3.5 h-3.5" /> Export
            </button>
          </div>
          <div className="mt-2 flex flex-wrap items-center gap-3 text-[12px] text-slate-600">
            <span className="inline-flex items-center gap-1.5 border-b-2 px-1" style={{ borderColor: ORANGE }}>🇺🇸 US</span>
            <span className="inline-flex items-center gap-1"><Monitor className="w-3.5 h-3.5" /> Desktop · English</span>
          </div>
        </div>
      </div>

      <div className="px-4 py-4 space-y-4 max-w-[1180px]">
        {data?.configured === false ? <p className="text-[13px] text-slate-600">{data.message}</p> : null}

        <div className="grid grid-cols-2 md:grid-cols-3 bg-white border border-slate-200">
          <div className="px-4 py-3 min-h-[88px]">
            <p className="text-[12px] text-slate-500">Referring domains</p>
            <p className="mt-0.5 text-[22px] font-semibold text-slate-900"><CellView cell={reports.total} /></p>
          </div>
          <div className="px-4 py-3 min-h-[88px] border-l border-slate-200">
            <p className="text-[12px] text-slate-500">Authority Score</p>
            <p className="mt-0.5 text-[13px] text-slate-400">Not implemented</p>
          </div>
          <div className="px-4 py-3 min-h-[88px] border-l border-slate-200">
            <p className="text-[12px] text-slate-500">Rank</p>
            <p className="mt-0.5 text-[13px] text-slate-500">DataForSEO Rank in the table. Not Moz DA.</p>
          </div>
        </div>

        <div className="bg-white border border-slate-200 p-4">
          <h2 className="text-[15px] font-semibold text-slate-900">New vs lost referring domains</h2>
          {chartData.length === 0 ? (
            <p className="text-[13px] text-slate-400 mt-8 mb-4">—</p>
          ) : (
            <div className="h-[220px] mt-3">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={chartData}>
                  <CartesianGrid vertical={false} stroke="#eef2f7" />
                  <XAxis dataKey="date" tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                  <YAxis tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                  <Tooltip />
                  <Legend wrapperStyle={{ fontSize: 12 }} />
                  <Bar dataKey="New" fill={ORANGE} maxBarSize={28} />
                  <Bar dataKey="Lost" fill="#94a3b8" maxBarSize={28} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </div>

        <div className="bg-white border border-slate-200">
          <div className="px-4 py-3 border-b border-slate-100 flex flex-wrap items-center gap-2">
            <h2 className="text-[15px] font-semibold text-slate-900">Referring domains</h2>
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Filter domains"
              className="ml-auto h-8 w-48 px-2 text-[12px] border border-slate-200 rounded-sm"
            />
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">Domain</th>
                  <th className="text-right py-2">Rank</th>
                  <th className="text-right py-2">Backlinks</th>
                  <th className="text-right py-2">Pages</th>
                  <th className="text-right py-2">Spam score</th>
                  <th className="text-left px-4 py-2">First seen</th>
                </tr>
              </thead>
              <tbody>
                {visible.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="px-4 py-8 text-center text-slate-400">
                      {data?.message || "Enter a domain and click Analyze. Empty cells stay —."}
                    </td>
                  </tr>
                ) : visible.map((r) => (
                  <tr key={r.domain} className="border-t border-slate-100">
                    <td className="px-4 py-2 font-medium text-slate-900">{r.domain}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.rank)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.backlinks)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.referring_pages)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.spam_score)}</td>
                    <td className="px-4 py-2">{r.first_seen ? String(r.first_seen).slice(0, 10) : "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="px-4 py-3 text-[11px] text-slate-400 border-t border-slate-100">
            Showing up to {limits.results_per_report ?? 10} hosts. Rank is DataForSEO Rank.
          </p>
        </div>

        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
        <p className="text-[11px] text-slate-400 pb-8">{honesty}</p>
      </div>
    </div>
  );
}
