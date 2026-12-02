"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import {
  Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis,
} from "recharts";
import { Download, Globe, Loader2, Lock, Monitor, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { FaqBlock } from "./topic-research";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type TabId = "overview" | "backlinks" | "referring" | "anchors" | "pages" | "competitors" | "graph" | "outbound" | "bulk";

const TABS: { id: TabId; label: string; lock?: boolean }[] = [
  { id: "overview", label: "Overview" },
  { id: "backlinks", label: "Backlinks" },
  { id: "referring", label: "Referring Domains" },
  { id: "graph", label: "Network Graph" },
  { id: "anchors", label: "Anchors" },
  { id: "pages", label: "Indexed Pages" },
  { id: "outbound", label: "Outbound Domains" },
  { id: "competitors", label: "Competitors" },
  { id: "bulk", label: "Bulk Analysis" },
];

const FAQS = [
  { q: "What is Backlink Analytics?", a: "A DataForSEO Backlinks index lookup for any domain. It is competitor research, not Search Console and not an outreach list." },
  { q: "Is Rank the same as Domain Authority?", a: "No. Rank is DataForSEO Rank. Moz Domain Authority and Semrush Authority Score stay Not implemented." },
  { q: "Why is Toxicity Score Not implemented?", a: "Toxicity Score is Semrush proprietary. We show vendor spam_score from DataForSEO and do not invent a composite." },
  { q: "Does opening this page spend credits?", a: "No. GET is cache-only. Analyze spends one daily request and vendor credits, even when a 24-hour cache is returned." },
  { q: "Why do I only see 10, 50, 100, or 200 rows?", a: "That is our DataForSEO fetch cap by plan (Free 10 / SEO 50 / Pro+ 100 / Advanced 200). It is not Semrush’s 10,000–50,000 row index." },
  { q: "What is Network Graph?", a: "Semrush hop visualization. We do not have a first-class DataForSEO hops graph, so this tab stays Not implemented." },
  { q: "What are Outbound Domains?", a: "Domains this site links out to. That needs a separate vendor pull we do not run, so the tab stays Not implemented." },
  { q: "Can I compare competitors?", a: "Yes. Enter up to four extra hosts. Compare uses DataForSEO bulk ranks, backlinks, referring domains, and spam_score." },
  { q: "What is Bulk Analysis?", a: "Paste many hosts and Analyze. That is a separate fetch (targets=) and uses one daily request. It does not run on the default Analyze." },
  { q: "Can I export?", a: "Export CSV is off on Free. SEO and above can download the visible table for the current tab." },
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

function Spark({ ok }: { ok: boolean }) {
  return (
    <svg width="72" height="22" viewBox="0 0 72 22" className="mt-2 block" aria-hidden>
      <path d="M2 18 H62" stroke="#e2e8f0" strokeDasharray="2 3" />
      {ok ? <rect x="62" y="6" width="6" height="12" fill="#ff642d" /> : null}
    </svg>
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

export function BacklinkAnalyticsPanel({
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
  const [compare, setCompare] = useState("");
  const [bulk, setBulk] = useState("");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [tab, setTab] = useState<TabId>("overview");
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
      const res = await dashboardApi.getBacklinks(projectId, domain.trim() || defaultDomain, {});
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const analyze = async (refresh = false, bulkMode = false) => {
    if (!projectId) return;
    setSearching(true);
    try {
      const res = await dashboardApi.getBacklinks(projectId, domain.trim() || defaultDomain, {
        ...(refresh ? { refresh: true } : { fetch: true }),
        compare: compare.trim() || undefined,
        targets: bulkMode ? (bulk.trim() || undefined) : undefined,
      });
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Analyze failed.");
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const overview = reports.overview ?? {};
  const honesty = reports.honesty || data?.message || "";
  const host = data?.domain || domain.replace(/^https?:\/\//, "").replace(/\/.*$/, "") || "—";
  const newLost: any[] = Array.isArray(reports.new_lost) ? reports.new_lost : [];
  const chartData = useMemo(
    () => newLost.map((p) => ({
      date: String(p.date || "").slice(0, 7),
      New: p.new_backlinks || 0,
      Lost: p.lost_backlinks || 0,
    })),
    [newLost],
  );
  const dateLabel = data?.fetched_at
    ? new Date(data.fetched_at).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" })
    : "—";

  const filterText = query.trim().toLowerCase();
  const referring = (reports.referring ?? []).filter((r: any) => !filterText || String(r.domain || "").toLowerCase().includes(filterText));
  const links = (reports.backlinks ?? []).filter((r: any) => !filterText || `${r.url_from} ${r.anchor} ${r.url_to}`.toLowerCase().includes(filterText));
  const anchors = (reports.anchors ?? []).filter((r: any) => !filterText || String(r.anchor || "").toLowerCase().includes(filterText));
  const pages = (reports.indexed_pages ?? []).filter((r: any) => !filterText || String(r.url || "").toLowerCase().includes(filterText));
  const competitors = reports.competitors ?? [];
  const bulkRows = reports.bulk ?? [];
  const compareRows = reports.compare ?? [];
  const linkTypes: Record<string, number> = reports.link_types ?? {};
  const linkAttrs: Record<string, number> = reports.link_attributes ?? {};

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    let header = "";
    let lines: string[] = [];
    if (tab === "backlinks") {
      header = "url_from,title,url_to,anchor,rank,dofollow,first_seen";
      lines = links.map((r: any) => [r.url_from, r.title, r.url_to, r.anchor, r.rank, r.dofollow, r.first_seen]);
    } else if (tab === "referring") {
      header = "domain,rank,backlinks,spam_score,first_seen";
      lines = referring.map((r: any) => [r.domain, r.rank, r.backlinks, r.spam_score, r.first_seen]);
    } else if (tab === "anchors") {
      header = "anchor,backlinks,referring_domains,rank";
      lines = anchors.map((r: any) => [r.anchor, r.backlinks, r.referring_domains, r.rank]);
    } else if (tab === "pages") {
      header = "url,backlinks,referring_domains,rank";
      lines = pages.map((r: any) => [r.url, r.backlinks, r.referring_domains, r.rank]);
    } else if (tab === "bulk") {
      header = "target,rank,backlinks,referring_domains,spam_score";
      lines = bulkRows.map((r: any) => [r.target, r.rank, r.backlinks, r.referring_domains, r.spam_score]);
    } else {
      header = "metric,value";
      lines = [
        ["backlinks", overview.backlinks?.value ?? ""],
        ["referring_domains", overview.referring_domains?.value ?? ""],
        ["rank", overview.rank?.value ?? ""],
        ["spam_score", overview.spam_score?.value ?? ""],
      ];
    }
    if (!lines.length) {
      toast("Nothing to export yet.");
      return;
    }
    const body = lines.map((row) => (Array.isArray(row) ? row : [row]).map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `backlink-analytics-${host || "export"}.csv`;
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
    { key: "backlinks", label: "Backlinks" },
    { key: "referring_domains", label: "Referring domains" },
    { key: "rank", label: "Rank" },
    { key: "spam_score", label: "Spam score" },
    { key: "broken_backlinks", label: "Broken backlinks" },
    { key: "referring_ips", label: "Referring IPs" },
  ];

  return (
    <div className="min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="sticky top-0 z-20 bg-white border-b border-slate-200">
        <form
          className="flex flex-wrap items-center gap-2 px-4 py-2.5 border-b border-slate-100"
          onSubmit={(e) => { e.preventDefault(); analyze(false, false); }}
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
          <input
            value={compare}
            onChange={(e) => setCompare(e.target.value)}
            placeholder="Compare domains (optional)"
            className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm w-56"
          />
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

        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <span className="text-slate-600">Link Building</span>
            {" › "}
            <span className="text-slate-600">Backlinks</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Backlink Analytics{host && host !== "—" ? `: ${host}` : ""}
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
            <span className="text-slate-400" title="This lookup is United States language en only.">🇬🇧 UK</span>
            <span className="inline-flex items-center gap-1"><Monitor className="w-3.5 h-3.5" /> Desktop · English</span>
            <span>Date: <span className="font-medium text-slate-800">{dateLabel}</span></span>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-5 px-4 text-[13px] border-t border-slate-100">
          {TABS.map((t) => {
            const locked = (t.id === "graph" && !limits.network_graph_full) || t.id === "outbound";
            return (
              <button
                key={t.id}
                type="button"
                onClick={() => setTab(t.id)}
                className={`h-10 inline-flex items-center gap-1 border-b-2 ${tab === t.id ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
              >
                {t.label}
                {locked ? <Lock className="w-3 h-3" /> : null}
              </button>
            );
          })}
        </div>
      </div>

      <div className="px-4 py-4 space-y-4 max-w-[1180px]">
        {data?.configured === false ? <p className="text-[13px] text-slate-600">{data.message}</p> : null}

        {tab === "overview" && (
          <>
            <div className="grid grid-cols-2 md:grid-cols-6 bg-white border border-slate-200">
              {metrics.map((m, i) => {
                const cell: Cell = overview[m.key] ?? { status: "empty" };
                const ok = cell.status === "ok" && cell.value != null;
                return (
                  <div key={m.key} className={`px-4 py-3 min-h-[96px] ${i ? "border-l border-slate-200" : ""}`}>
                    <p className="text-[12px] text-slate-500">{m.label}</p>
                    <p className="mt-0.5 text-[22px] font-semibold text-slate-900 leading-tight"><CellView cell={cell} /></p>
                    <Spark ok={ok} />
                  </div>
                );
              })}
            </div>

            <div className="grid md:grid-cols-4 gap-4">
              <Box title="Authority Score"><CellView cell={reports.authority_score} /></Box>
              <Box title="Monthly visits"><CellView cell={reports.monthly_visits} /></Box>
              <Box title="Toxicity Score"><CellView cell={reports.toxicity_score} /></Box>
              <Box title="Moz DA"><CellView cell={reports.moz_da} /></Box>
            </div>

            <div className="bg-white border border-slate-200 p-4">
              <h2 className="text-[15px] font-semibold text-slate-900">New vs lost backlinks</h2>
              <p className="text-[12px] text-slate-400 mt-1">Monthly timeseries_new_lost_summary. Empty stays —.</p>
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

            <div className="grid md:grid-cols-2 gap-4">
              <Box title="Link types">
                {Object.keys(linkTypes).length === 0 ? <p className="text-[13px] text-slate-400">—</p> : Object.entries(linkTypes).map(([k, v]) => (
                  <p key={k} className="text-[13px] flex justify-between"><span>{k}</span><span className="tabular-nums">{fmtNum(v)}</span></p>
                ))}
              </Box>
              <Box title="Link attributes">
                {Object.keys(linkAttrs).length === 0 ? <p className="text-[13px] text-slate-400">—</p> : Object.entries(linkAttrs).map(([k, v]) => (
                  <p key={k} className="text-[13px] flex justify-between"><span>{k}</span><span className="tabular-nums">{fmtNum(v)}</span></p>
                ))}
              </Box>
            </div>

            {compareRows.length > 0 ? (
              <div className="bg-white border border-slate-200">
                <div className="px-4 py-3 border-b border-slate-100"><h2 className="text-[15px] font-semibold text-slate-900">Compare</h2></div>
                <table className="w-full text-[13px]">
                  <thead>
                    <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                      <th className="text-left px-4 py-2">Domain</th>
                      <th className="text-right py-2">Rank</th>
                      <th className="text-right py-2">Backlinks</th>
                      <th className="text-right px-4 py-2">Referring</th>
                    </tr>
                  </thead>
                  <tbody>
                    {compareRows.map((r: any) => (
                      <tr key={r.target} className="border-t border-slate-100">
                        <td className="px-4 py-2">{r.target}</td>
                        <td className="py-2 text-right tabular-nums">{r.rank_ok ? fmtNum(r.rank) : "—"}</td>
                        <td className="py-2 text-right tabular-nums">{r.backlinks_ok ? fmtNum(r.backlinks) : "—"}</td>
                        <td className="px-4 py-2 text-right tabular-nums">{r.referring_ok ? fmtNum(r.referring_domains) : "—"}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            ) : null}
          </>
        )}

        {tab === "backlinks" && (
          <TableCard title="Backlinks" query={query} setQuery={setQuery} empty={data?.message}>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">Source URL</th>
                  <th className="text-left py-2">Anchor</th>
                  <th className="text-left py-2">Target</th>
                  <th className="text-right py-2">Rank</th>
                  <th className="text-right px-4 py-2">Follow</th>
                </tr>
              </thead>
              <tbody>
                {links.length === 0 ? <EmptyRow cols={5} message={data?.message} /> : links.map((r: any, i: number) => (
                  <tr key={`${r.url_from}-${i}`} className="border-t border-slate-100">
                    <td className="px-4 py-2 truncate max-w-[280px]">{r.url_from || "—"}</td>
                    <td className="py-2 truncate max-w-[160px]">{r.anchor || "—"}</td>
                    <td className="py-2 truncate max-w-[200px]">{r.url_to || "—"}</td>
                    <td className="py-2 text-right tabular-nums">{r.rank ? fmtNum(r.rank) : "—"}</td>
                    <td className="px-4 py-2 text-right">{r.dofollow ? "follow" : "nofollow"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableCard>
        )}

        {tab === "referring" && (
          <TableCard title="Referring domains" query={query} setQuery={setQuery} empty={data?.message}>
            <p className="px-4 py-2 text-[12px] text-slate-500">
              Full report: <Link href="/seo/referring-domains" className="font-medium" style={{ color: ORANGE }}>Referring Domains</Link>
            </p>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">Domain</th>
                  <th className="text-right py-2">Rank</th>
                  <th className="text-right py-2">Backlinks</th>
                  <th className="text-right px-4 py-2">Spam score</th>
                </tr>
              </thead>
              <tbody>
                {referring.length === 0 ? <EmptyRow cols={4} message={data?.message} /> : referring.map((r: any) => (
                  <tr key={r.domain} className="border-t border-slate-100">
                    <td className="px-4 py-2">{r.domain}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.rank)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.backlinks)}</td>
                    <td className="px-4 py-2 text-right tabular-nums">{fmtNum(r.spam_score)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableCard>
        )}

        {tab === "anchors" && (
          <TableCard title="Anchors" query={query} setQuery={setQuery} empty={data?.message}>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">Anchor</th>
                  <th className="text-right py-2">Backlinks</th>
                  <th className="text-right py-2">Referring</th>
                  <th className="text-right px-4 py-2">Rank</th>
                </tr>
              </thead>
              <tbody>
                {anchors.length === 0 ? <EmptyRow cols={4} message={data?.message} /> : anchors.map((r: any, i: number) => (
                  <tr key={`${r.anchor}-${i}`} className="border-t border-slate-100">
                    <td className="px-4 py-2">{r.anchor || "—"}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.backlinks)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.referring_domains)}</td>
                    <td className="px-4 py-2 text-right tabular-nums">{fmtNum(r.rank)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableCard>
        )}

        {tab === "pages" && (
          <TableCard title="Indexed pages" query={query} setQuery={setQuery} empty={data?.message}>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">URL</th>
                  <th className="text-right py-2">Backlinks</th>
                  <th className="text-right py-2">Referring</th>
                  <th className="text-right px-4 py-2">Rank</th>
                </tr>
              </thead>
              <tbody>
                {pages.length === 0 ? <EmptyRow cols={4} message={data?.message} /> : pages.map((r: any) => (
                  <tr key={r.url} className="border-t border-slate-100">
                    <td className="px-4 py-2 truncate max-w-[360px]">{r.url}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.backlinks)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.referring_domains)}</td>
                    <td className="px-4 py-2 text-right tabular-nums">{fmtNum(r.rank)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableCard>
        )}

        {tab === "competitors" && (
          <div className="bg-white border border-slate-200">
            <div className="px-4 py-3 border-b border-slate-100"><h2 className="text-[15px] font-semibold text-slate-900">Backlink competitors</h2></div>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">Domain</th>
                  <th className="text-right py-2">Intersections</th>
                  <th className="text-right py-2">Rank</th>
                  <th className="text-right px-4 py-2">Avg backlinks</th>
                </tr>
              </thead>
              <tbody>
                {competitors.length === 0 ? <EmptyRow cols={4} message={data?.message} /> : competitors.map((r: any) => (
                  <tr key={r.domain} className="border-t border-slate-100">
                    <td className="px-4 py-2">{r.domain}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.intersections)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.rank)}</td>
                    <td className="px-4 py-2 text-right tabular-nums">{fmtNum(r.avg_backlinks)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {tab === "graph" && (
          <Box title="Network Graph">
            <CellView cell={reports.network_graph} />
            <p className="text-[12px] text-slate-400 mt-2">{reports.network_graph?.hint || "Network Graph hops are Semrush-only."}</p>
          </Box>
        )}

        {tab === "outbound" && (
          <Box title="Outbound domains">
            <CellView cell={reports.outbound} />
            <p className="text-[12px] text-slate-400 mt-2">{reports.outbound?.hint || "Outbound domains are not in this DataForSEO pull."}</p>
          </Box>
        )}

        {tab === "bulk" && (
          <div className="bg-white border border-slate-200 p-4 space-y-3">
            <h2 className="text-[15px] font-semibold text-slate-900">Bulk Analysis</h2>
            <p className="text-[12px] text-slate-500">Paste hosts, one per line. This uses a separate daily request (targets=). Rank is DataForSEO Rank.</p>
            <textarea
              value={bulk}
              onChange={(e) => setBulk(e.target.value)}
              rows={6}
              className="w-full text-[13px] border border-slate-200 p-2 rounded-sm"
              placeholder={"example.com\ncompetitor.com"}
            />
            <button
              type="button"
              onClick={() => analyze(false, true)}
              disabled={searching || !projectId}
              className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
              style={{ background: ORANGE }}
            >
              Analyze bulk
            </button>
            {bulkRows.length === 0 ? (
              <p className="text-[13px] text-slate-400">—</p>
            ) : (
              <table className="w-full text-[13px]">
                <thead>
                  <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                    <th className="text-left py-2">Target</th>
                    <th className="text-right py-2">Rank</th>
                    <th className="text-right py-2">Backlinks</th>
                    <th className="text-right py-2">Referring</th>
                    <th className="text-right py-2">Spam score</th>
                  </tr>
                </thead>
                <tbody>
                  {bulkRows.map((r: any) => (
                    <tr key={r.target} className="border-t border-slate-100">
                      <td className="py-2">{r.target}</td>
                      <td className="py-2 text-right tabular-nums">{r.rank_ok ? fmtNum(r.rank) : "—"}</td>
                      <td className="py-2 text-right tabular-nums">{r.backlinks_ok ? fmtNum(r.backlinks) : "—"}</td>
                      <td className="py-2 text-right tabular-nums">{r.referring_ok ? fmtNum(r.referring_domains) : "—"}</td>
                      <td className="py-2 text-right tabular-nums">{r.spam_ok ? fmtNum(r.spam_score) : "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        )}

        <p className="text-[11px] text-slate-400">Showing up to {limits.results_per_report ?? 10} rows from DataForSEO Backlinks (US / en).</p>
        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
        <p className="text-[11px] text-slate-400 pb-8">{honesty}</p>
      </div>
    </div>
  );
}

function TableCard({
  title, query, setQuery, empty, children,
}: {
  title: string;
  query: string;
  setQuery: (s: string) => void;
  empty?: string;
  children: ReactNode;
}) {
  return (
    <div className="bg-white border border-slate-200">
      <div className="px-4 py-3 border-b border-slate-100 flex flex-wrap items-center gap-2">
        <h2 className="text-[15px] font-semibold text-slate-900">{title}</h2>
        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Filter"
          className="ml-auto h-8 w-48 px-2 text-[12px] border border-slate-200 rounded-sm"
        />
      </div>
      <div className="overflow-x-auto">{children}</div>
      {empty ? <p className="sr-only">{empty}</p> : null}
    </div>
  );
}

function EmptyRow({ cols, message }: { cols: number; message?: string }) {
  return (
    <tr>
      <td colSpan={cols} className="px-4 py-8 text-center text-slate-400">
        {message || "Enter a domain and click Analyze. Empty cells stay —."}
      </td>
    </tr>
  );
}
