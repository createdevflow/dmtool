"use client";

import { useEffect, useState, type ReactNode } from "react";
import Link from "next/link";
import { Download, Globe, Loader2, Monitor, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { FaqBlock } from "./topic-research";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type TabId = "overview" | "list" | "competitors" | "winners" | "history";

const TABS: { id: TabId; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "list", label: "List rank" },
  { id: "competitors", label: "Competitors" },
  { id: "winners", label: "Winners & Losers" },
  { id: "history", label: "History" },
];

const FAQS = [
  { q: "Is this Semrush Rank?", a: "No. Semrush Rank is a global ordinal of all domains by estimated organic traffic. DataForSEO has no all-domain leaderboard, so that number stays Not implemented." },
  { q: "What number do you show?", a: "DataForSEO Labs estimated traffic (ETV) for Google United States, plus keyword counts, paid ETV, and traffic cost. List rank is order among the domains you entered." },
  { q: "What is List rank?", a: "Paste extra hosts and Analyze. We sort that list by Labs ETV. Rank 1 is the highest ETV in your list, not Semrush Rank." },
  { q: "Why is the global leaderboard Not implemented?", a: "There is no vendor top-N of every domain. We will not invent one." },
  { q: "Does opening this page spend credits?", a: "No. GET is cache-only. Analyze spends one daily request and vendor credits, even when a 24-hour cache is returned." },
  { q: "Can I export?", a: "Export CSV is off on Free. SEO and above can download the visible list." },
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

function Box({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="bg-white border border-slate-200 p-4">
      <h3 className="text-[14px] font-semibold text-slate-800 mb-2">{title}</h3>
      {children}
    </div>
  );
}

export function DomainRankPanel({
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
  const [targets, setTargets] = useState("");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [tab, setTab] = useState<TabId>("overview");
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
      const res = await dashboardApi.getSemrushRank(projectId, domain.trim() || defaultDomain, {});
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
      const res = await dashboardApi.getSemrushRank(projectId, domain.trim() || defaultDomain, {
        ...(refresh ? { refresh: true } : { fetch: true }),
        targets: targets.trim() || undefined,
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
  const rows: any[] = Array.isArray(reports.rows) ? reports.rows : [];
  const competitors: any[] = Array.isArray(reports.competitors) ? reports.competitors : [];
  const host = data?.domain || domain.replace(/^https?:\/\//, "").replace(/\/.*$/, "") || "—";
  const honesty = reports.honesty || data?.message || "";

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    const source = tab === "competitors" ? competitors : rows;
    if (!source.length) {
      toast("Nothing to export yet.");
      return;
    }
    const header = "list_rank,domain,organic_etv,organic_count,paid_etv,traffic_cost";
    const lines: unknown[][] = source.map((r: any) => [r.list_rank, r.domain, r.organic_etv, r.organic_count, r.paid_etv, r.traffic_cost]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `domain-rank-${host || "export"}.csv`;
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
    { key: "organic_etv", label: "Organic ETV" },
    { key: "organic_count", label: "SE keywords" },
    { key: "traffic_cost", label: "Traffic cost" },
    { key: "paid_etv", label: "Paid ETV" },
    { key: "paid_count", label: "Paid keywords" },
    { key: "is_up", label: "Keywords up" },
  ];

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
          <input
            value={targets}
            onChange={(e) => setTargets(e.target.value)}
            placeholder="List domains (optional)"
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
            <span className="text-slate-600">Extras</span>
            {" › "}
            <span className="text-slate-600">Domain Rank</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Domain Rank{host && host !== "—" ? `: ${host}` : ""}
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

        {tab === "overview" && (
          <>
            <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
              <Box title="Semrush Rank"><CellView cell={reports.semrush_rank} /></Box>
              <Box title="Authority Score"><CellView cell={reports.authority_score} /></Box>
              <Box title="Moz DA"><CellView cell={reports.moz_da} /></Box>
            </div>
            <div className="grid grid-cols-2 md:grid-cols-6 bg-white border border-slate-200">
              {metrics.map((m, i) => {
                const cell: Cell = overview[m.key] ?? { status: "empty" };
                return (
                  <div key={m.key} className={`px-4 py-3 min-h-[96px] ${i ? "border-l border-slate-200" : ""}`}>
                    <p className="text-[12px] text-slate-500">{m.label}</p>
                    <p className="mt-0.5 text-[22px] font-semibold text-slate-900 leading-tight"><CellView cell={cell} /></p>
                  </div>
                );
              })}
            </div>
            <Box title="Global leaderboard"><CellView cell={reports.global_leaderboard} /></Box>
            <p className="text-[13px] text-slate-500">{honesty}</p>
          </>
        )}

        {tab === "list" && (
          <RankTable title="Your list, ranked by Labs ETV" rows={rows} empty={data?.message} />
        )}
        {tab === "competitors" && (
          <RankTable title="Competitors by Labs ETV" rows={competitors} empty={data?.message} />
        )}
        {tab === "winners" && (
          <div className="grid md:grid-cols-4 gap-4">
            <Box title="Keywords new"><CellView cell={overview.is_new} /></Box>
            <Box title="Keywords up"><CellView cell={overview.is_up} /></Box>
            <Box title="Keywords down"><CellView cell={overview.is_down} /></Box>
            <Box title="Keywords lost"><CellView cell={overview.is_lost} /></Box>
            <p className="md:col-span-4 text-[13px] text-slate-500">These are Labs keyword-movement counts for this domain, not Semrush Rank Winners & Losers.</p>
          </div>
        )}
        {tab === "history" && (
          <Box title="History">
            <p className="text-[22px] font-semibold"><CellView cell={reports.history} /></p>
            <p className="text-[13px] text-slate-500 mt-2">{reports.history?.hint}</p>
          </Box>
        )}

        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
      </div>
    </div>
  );
}

function RankTable({ title, rows, empty }: { title: string; rows: any[]; empty?: string }) {
  return (
    <div className="bg-white border border-slate-200">
      <div className="px-4 py-3 border-b border-slate-100"><h2 className="text-[15px] font-semibold text-slate-900">{title}</h2></div>
      <table className="w-full text-[13px]">
        <thead>
          <tr className="text-[10px] uppercase tracking-wider text-slate-400">
            <th className="text-left px-4 py-2">List rank</th>
            <th className="text-left py-2">Domain</th>
            <th className="text-right py-2">Organic ETV</th>
            <th className="text-right py-2">Keywords</th>
            <th className="text-right px-4 py-2">Traffic cost</th>
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 ? (
            <tr><td colSpan={5} className="px-4 py-6 text-slate-400">{empty || "—"}</td></tr>
          ) : rows.map((r: any) => (
            <tr key={r.domain} className="border-t border-slate-100">
              <td className="px-4 py-2 tabular-nums">{r.list_rank || "—"}</td>
              <td className="py-2">{r.domain || "—"}</td>
              <td className="py-2 text-right tabular-nums">{r.organic_ok ? fmtNum(r.organic_etv) : "—"}</td>
              <td className="py-2 text-right tabular-nums">{r.organic_ok ? fmtNum(r.organic_count) : "—"}</td>
              <td className="px-4 py-2 text-right tabular-nums">{r.organic_ok ? fmtNum(r.traffic_cost) : "—"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
