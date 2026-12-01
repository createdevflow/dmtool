"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import {
  Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Scatter, ScatterChart,
  Tooltip, XAxis, YAxis, ZAxis,
} from "recharts";
import { Download, ExternalLink, Globe, Loader2, Lock, Monitor, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; status?: string; label?: string; hint?: string };
type TabId = "overview" | "positions" | "changes" | "competitors" | "topics" | "pages" | "subdomains";

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(1);
}

function fmtMoney(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v) || v <= 0) return "—";
  if (v >= 1_000) return `$${fmtNum(v)}`;
  return `$${v.toFixed(1)}`;
}

function CellView({ cell, money }: { cell?: Cell; money?: boolean }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400">{cell.label || "Not implemented"}</span>;
  }
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  return <span className="tabular-nums">{money ? fmtMoney(cell.value) : fmtNum(cell.value)}</span>;
}

function Spark({ ok }: { ok: boolean }) {
  return (
    <svg width="72" height="22" viewBox="0 0 72 22" className="mt-2 block" aria-hidden>
      <path d="M2 18 H62" stroke="#e2e8f0" strokeDasharray="2 3" />
      {ok ? <rect x="62" y="6" width="6" height="12" fill="#ff642d" /> : null}
    </svg>
  );
}

const TABS: { id: TabId; label: string; lockKey?: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "positions", label: "Positions" },
  { id: "changes", label: "Position Changes" },
  { id: "competitors", label: "Competitors" },
  { id: "topics", label: "Topics", lockKey: "topics" },
  { id: "pages", label: "Pages" },
  { id: "subdomains", label: "Subdomains", lockKey: "subdomains" },
];

export function OrganicRankingsPanel({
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
  const [tab, setTab] = useState<TabId>("overview");
  const [hiddenBuckets, setHiddenBuckets] = useState<Record<string, boolean>>({});
  const [range, setRange] = useState("all");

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
      const res = await dashboardApi.getOrganicRankings(projectId, domain.trim() || defaultDomain, {});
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
      const res = await dashboardApi.getOrganicRankings(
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
  const kwCount = overview.keywords?.status === "ok" ? Number(overview.keywords.value) || 0 : 0;
  const buckets: any[] = reports.trend?.buckets ?? [];
  const visibleBuckets = buckets.filter((b) => !hiddenBuckets[b.key]);
  const chartData = useMemo(() => {
    const row: Record<string, number | string> = { period: "Current" };
    for (const b of visibleBuckets) row[b.label] = b.count;
    return [row];
  }, [visibleBuckets]);

  const dateLabel = data?.fetched_at
    ? new Date(data.fetched_at).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" })
    : "—";

  const exportCSV = () => {
    const rows = (reports.positions ?? reports.top_keywords ?? []) as any[];
    if (!rows.length) {
      toast("No keywords to export yet.");
      return;
    }
    const header = "keyword,intent,position,volume,cpc,kd,url,etv";
    const lines = rows.map((r) =>
      [r.keyword, r.intent, r.position, r.volume, r.cpc, r.kd, r.url, r.etv]
        .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(",")
    );
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `organic-rankings-${data?.domain || "export"}.csv`;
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
            <Link href="/seo/domain-overview" className="hover:text-slate-600">Domain Overview</Link>
            {" › "}
            <span className="text-slate-600">Organic Rankings</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Organic Rankings: {host}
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
              title="CSV of this lookup"
              className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-50 rounded-sm"
            >
              <Download className="w-3.5 h-3.5" /> Export
            </button>
          </div>

          <div className="mt-2 flex flex-wrap items-center gap-3 text-[12px] text-slate-600">
            <div className="inline-flex items-center gap-1 border border-slate-200 rounded-sm overflow-hidden bg-white">
              <span className="px-2.5 h-7 inline-flex items-center gap-1.5 border-b-2" style={{ borderColor: ORANGE }}>
                <span className="text-[11px]">🇺🇸</span> US {kwCount}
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

        <div className="flex gap-5 px-4 text-[13px] border-t border-slate-100">
          {TABS.map((t) => {
            const locked = t.lockKey ? reports[t.lockKey]?.locked : false;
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
        {data?.configured === false ? (
          <p className="text-[13px] text-slate-600">{data.message}</p>
        ) : null}

        {tab === "overview" && (
          <>
            <div className="grid grid-cols-2 md:grid-cols-5 bg-white border border-slate-200">
              {[
                { key: "keywords", label: "Keywords" },
                { key: "traffic", label: "Traffic" },
                { key: "traffic_cost", label: "Traffic Cost", money: true },
                { key: "branded_traffic", label: "Branded Traffic" },
                { key: "non_branded_traffic", label: "Non-Branded Traffic" },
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
              <div className="flex flex-wrap items-center gap-3">
                <h2 className="text-[15px] font-semibold text-slate-900">Organic Keywords Trend</h2>
                <div className="ml-auto flex text-[12px] text-slate-500">
                  {(["1m", "6m", "1y", "2y", "all"] as const).map((id) => (
                    <button
                      key={id}
                      type="button"
                      title={id === "all" ? "Current snapshot" : "Monthly history is not stored"}
                      onClick={() => setRange(id)}
                      className={`px-2 h-7 ${range === id ? "text-slate-900 font-medium border-b-2 border-slate-800" : "text-slate-400"}`}
                    >
                      {id === "1m" ? "1M" : id === "6m" ? "6M" : id === "1y" ? "1Y" : id === "2y" ? "2Y" : "All time"}
                    </button>
                  ))}
                </div>
              </div>
              <div className="mt-2 flex flex-wrap gap-3 text-[12px] text-slate-600">
                {buckets.map((b: any) => (
                  <label key={b.key} className="inline-flex items-center gap-1.5 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={!hiddenBuckets[b.key]}
                      onChange={() => setHiddenBuckets((s) => ({ ...s, [b.key]: !s[b.key] }))}
                    />
                    <span className="inline-block w-2.5 h-2.5 rounded-sm" style={{ background: b.color }} />
                    {b.label}
                  </label>
                ))}
                <span className="inline-flex items-center gap-1.5 text-slate-400" title="SERP Features history is not implemented">
                  <input type="checkbox" disabled />
                  <span className="inline-block w-2.5 h-2.5 rounded-sm bg-emerald-500" />
                  SERP Features
                </span>
              </div>
              {visibleBuckets.length === 0 ? (
                <p className="text-[13px] text-slate-400 mt-8 mb-4">—</p>
              ) : (
                <div className="h-[240px] mt-3">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={chartData} barCategoryGap="28%">
                      <CartesianGrid vertical={false} stroke="#eef2f7" />
                      <XAxis dataKey="period" tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                      <YAxis allowDecimals={false} tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                      <Tooltip />
                      <Legend wrapperStyle={{ fontSize: 12 }} />
                      {visibleBuckets.map((b: any) => (
                        <Bar key={b.key} dataKey={b.label} stackId="kw" fill={b.color} maxBarSize={72} />
                      ))}
                    </BarChart>
                  </ResponsiveContainer>
                </div>
              )}
              <p className="text-[11px] text-slate-400 mt-1">{reports.trend?.hint || "Current Labs snapshot. Monthly history is not stored."}</p>
            </div>

            <div className="grid md:grid-cols-2 gap-4">
              <Box title="Top Keywords">
                <KeywordTable rows={reports.top_keywords ?? []} />
              </Box>
              <Box title="Keywords by Intent">
                {(reports.intent ?? []).length === 0 ? <Dash /> : (
                  <IntentBars rows={reports.intent ?? []} />
                )}
              </Box>
            </div>

            <Box title="Top Pages">
              <Link href="/seo/top-pages" className="text-[13px] font-medium" style={{ color: ORANGE }}>
                Open Top Pages
              </Link>
              <p className="text-[11px] text-slate-400 mt-1">
                Ranking URLs with Labs estimated traffic. Traffic difference, main keyword, referring domains, and AI sources stay Not implemented.
              </p>
            </Box>
          </>
        )}

        {tab === "positions" && (
          <div className="bg-white border border-slate-200">
            <div className="px-4 py-3 border-b border-slate-100 flex gap-8 text-[13px]">
              <MetricMini label="Keywords" cell={overview.keywords} />
              <MetricMini label="Traffic" cell={overview.traffic} />
              <MetricMini label="Traffic Cost" cell={overview.traffic_cost} money />
            </div>
            <div className="p-4">
              <PositionsTable rows={reports.positions ?? []} />
              <p className="text-[11px] text-slate-400 mt-3">
                This lookup returns up to {limits.results_per_report ?? 10} keywords from DataForSEO Labs (Google US top 100 sample).
              </p>
            </div>
          </div>
        )}

        {tab === "changes" && (
          <ChangePanel changes={reports.position_changes} />
        )}

        {tab === "competitors" && (
          <CompetitorsPanel reports={reports} host={host} />
        )}

        {tab === "topics" && (
          <EmptyLock
            title="Topics"
            locked={reports.topics?.locked}
            text={reports.topics?.locked
              ? "Topics is included on Pro+ and above. Semrush Topics uses a topic index we do not have, so this stays Not implemented."
              : "Not implemented. DataForSEO Labs does not return Semrush-style topic clusters in this lookup."}
          />
        )}

        {tab === "pages" && (
          <div className="bg-white border border-slate-200 p-8">
            <h2 className="text-[15px] font-semibold text-slate-900">Pages</h2>
            <p className="text-[13px] text-slate-600 mt-2 max-w-lg">
              URLs currently ranking in Google US top 100, with estimated Labs traffic per URL.
            </p>
            <Link
              href="/seo/top-pages"
              className="mt-4 inline-flex h-9 items-center px-4 text-[12px] font-semibold text-white bg-slate-900 rounded-sm"
            >
              Open Top Pages
            </Link>
            <p className="text-[11px] text-slate-400 mt-3">
              Top Pages uses a separate daily search cap. Traffic difference, main keyword, referring domains, and AI sources stay Not implemented.
            </p>
          </div>
        )}

        {tab === "subdomains" && (
          <EmptyLock
            title="Subdomains"
            locked={false}
            text="Not implemented. Subdomain organic traffic is a separate DataForSEO call and is not part of this lookup."
          />
        )}

        <p className="text-[11px] text-slate-400 pb-8">{honesty}</p>
      </div>
    </div>
  );
}

function MetricMini({ label, cell, money }: { label: string; cell?: Cell; money?: boolean }) {
  return (
    <div>
      <p className="text-[11px] text-slate-400">{label}</p>
      <p className="text-[18px] font-semibold text-slate-900"><CellView cell={cell} money={money} /></p>
    </div>
  );
}

function Box({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="bg-white border border-slate-200 p-4">
      <h3 className="text-[14px] font-semibold text-slate-800 mb-3">{title}</h3>
      {children}
    </div>
  );
}

function Dash() {
  return <p className="text-[13px] text-slate-400">—</p>;
}

function EmptyLock({ title, locked, text }: { title: string; locked?: boolean; text: string }) {
  return (
    <div className="bg-white border border-slate-200 p-8 text-center">
      <h2 className="text-[15px] font-semibold text-slate-900">{title}</h2>
      {locked ? <Lock className="w-5 h-5 text-slate-300 mx-auto mt-3" /> : null}
      <p className="text-[13px] text-slate-500 mt-3 max-w-lg mx-auto">{text}</p>
    </div>
  );
}

function KeywordTable({ rows }: { rows: any[] }) {
  if (!rows.length) return <Dash />;
  return (
    <table className="w-full text-[13px]">
      <thead>
        <tr className="text-[10px] uppercase tracking-wider text-slate-400">
          <th className="text-left py-1">Keyword</th>
          <th className="text-right py-1">Vol</th>
          <th className="text-right py-1">Pos</th>
          <th className="text-right py-1">CPC</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.keyword} className="border-t border-slate-100">
            <td className="py-1.5 font-medium">{r.keyword}</td>
            <td className="py-1.5 text-right tabular-nums">{r.volume > 0 ? fmtNum(r.volume) : "—"}</td>
            <td className="py-1.5 text-right tabular-nums">{r.position > 0 ? r.position : "—"}</td>
            <td className="py-1.5 text-right tabular-nums">{fmtMoney(r.cpc)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function PositionsTable({ rows }: { rows: any[] }) {
  if (!rows.length) return <Dash />;
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-[13px]">
        <thead>
          <tr className="text-[10px] uppercase tracking-wider text-slate-400">
            <th className="text-left py-1">Keyword</th>
            <th className="text-left py-1">Intent</th>
            <th className="text-right py-1">Pos</th>
            <th className="text-right py-1">Traffic</th>
            <th className="text-right py-1">Volume</th>
            <th className="text-right py-1">KD</th>
            <th className="text-right py-1">CPC</th>
            <th className="text-left py-1 pl-3">URL</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.keyword} className="border-t border-slate-100">
              <td className="py-2 font-medium">{r.keyword}</td>
              <td className="py-2 capitalize text-slate-500">{r.intent || "—"}</td>
              <td className="py-2 text-right tabular-nums">{r.position > 0 ? r.position : "—"}</td>
              <td className="py-2 text-right tabular-nums">{r.etv > 0 ? fmtNum(r.etv) : "—"}</td>
              <td className="py-2 text-right tabular-nums">{r.volume > 0 ? fmtNum(r.volume) : "—"}</td>
              <td className="py-2 text-right tabular-nums">{r.kd > 0 ? r.kd : "—"}</td>
              <td className="py-2 text-right tabular-nums">{fmtMoney(r.cpc)}</td>
              <td className="py-2 pl-3 text-slate-500 truncate max-w-[220px]">
                {r.url ? (
                  <a href={r.url} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 hover:text-slate-800">
                    {String(r.url).replace(/^https?:\/\//, "")} <ExternalLink className="w-3 h-3" />
                  </a>
                ) : "—"}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function IntentBars({ rows }: { rows: { intent: string; count: number }[] }) {
  const max = Math.max(...rows.map((r) => r.count), 1);
  return (
    <ul className="space-y-2">
      {rows.map((r) => (
        <li key={r.intent}>
          <div className="flex justify-between text-[13px] mb-1">
            <span className="capitalize">{r.intent}</span>
            <span className="tabular-nums text-slate-500">{r.count}</span>
          </div>
          <div className="h-2 bg-slate-100">
            <div className="h-2 bg-[#3d7eff]" style={{ width: `${(r.count / max) * 100}%` }} />
          </div>
        </li>
      ))}
    </ul>
  );
}

function ChangePanel({ changes }: { changes: any }) {
  if (!changes?.ok) {
    return (
      <EmptyLock
        title="Position Changes"
        text="Per-keyword previous position is not stored. Counts appear here when domain_rank_overview returns is_new / is_up / is_down / is_lost."
      />
    );
  }
  const tiles = [
    { label: "New", value: changes.is_new },
    { label: "Improved", value: changes.is_up },
    { label: "Declined", value: changes.is_down },
    { label: "Lost", value: changes.is_lost },
  ];
  return (
    <div className="bg-white border border-slate-200 p-4">
      <div className="grid grid-cols-2 md:grid-cols-4 gap-px bg-slate-200 border border-slate-200">
        {tiles.map((t) => (
          <div key={t.label} className="bg-white px-4 py-3">
            <p className="text-[12px] text-slate-500">{t.label}</p>
            <p className="text-[22px] font-semibold tabular-nums">{fmtNum(t.value)}</p>
          </div>
        ))}
      </div>
      <p className="text-[11px] text-slate-400 mt-3">{changes.hint}</p>
    </div>
  );
}

function CompetitorsPanel({ reports, host }: { reports: any; host: string }) {
  const rows: any[] = reports.competitors ?? [];
  const map: any[] = reports.competitive_map ?? [];
  const scatter = map.map((p) => ({
    domain: p.domain,
    keywords: p.count,
    traffic: p.etv,
    self: p.self,
  }));
  return (
    <div className="space-y-4">
      <div className="bg-white border border-slate-200 p-4">
        <h3 className="text-[14px] font-semibold text-slate-800 mb-3">Competitive Positioning Map</h3>
        {scatter.length === 0 ? <Dash /> : (
          <div className="h-[260px]">
            <ResponsiveContainer width="100%" height="100%">
              <ScatterChart>
                <CartesianGrid stroke="#eef2f7" />
                <XAxis dataKey="keywords" name="Keywords" tick={{ fontSize: 11, fill: "#94a3b8" }} />
                <YAxis dataKey="traffic" name="Est. traffic" tick={{ fontSize: 11, fill: "#94a3b8" }} />
                <ZAxis range={[60, 60]} />
                <Tooltip cursor={{ strokeDasharray: "3 3" }} />
                <Scatter data={scatter.filter((d) => d.self)} fill={ORANGE} name={host} />
                <Scatter data={scatter.filter((d) => !d.self)} fill="#3d7eff" name="Competitors" />
              </ScatterChart>
            </ResponsiveContainer>
          </div>
        )}
      </div>
      <div className="bg-white border border-slate-200 p-4">
        <h3 className="text-[14px] font-semibold text-slate-800 mb-3">Main Organic Competitors</h3>
        {rows.length === 0 ? <Dash /> : (
          <table className="w-full text-[13px]">
            <thead>
              <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                <th className="text-left py-1">Domain</th>
                <th className="text-right py-1">Common KW</th>
                <th className="text-right py-1">Keywords</th>
                <th className="text-right py-1">Est. traffic</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.domain} className="border-t border-slate-100">
                  <td className="py-1.5 font-medium">{r.domain}</td>
                  <td className="py-1.5 text-right tabular-nums">{fmtNum(r.intersections)}</td>
                  <td className="py-1.5 text-right tabular-nums">{fmtNum(r.organic_count)}</td>
                  <td className="py-1.5 text-right tabular-nums">{fmtNum(r.organic_etv)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        <p className="text-[11px] text-slate-400 mt-2">Common keywords are DataForSEO intersections. Semrush Competition Level is not computed.</p>
      </div>
    </div>
  );
}
