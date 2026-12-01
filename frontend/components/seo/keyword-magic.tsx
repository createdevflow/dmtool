"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { ChevronDown, Download, HelpCircle, Loader2, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type MatchId = "all" | "broad" | "phrase" | "exact" | "related";
type Row = {
  keyword: string;
  intent?: string;
  volume?: number;
  kd?: number;
  cpc?: number;
  competition?: number;
  results?: number;
  serp_features?: string[];
  trend?: { year: number; month: number; volume: number }[];
  group?: string;
  subgroup?: string;
  broad?: boolean;
  phrase?: boolean;
  exact?: boolean;
  related?: boolean;
  question?: boolean;
  is_seed?: boolean;
};
type Group = {
  key: string;
  label: string;
  count: number;
  volume: number;
  avg_kd?: number | null;
  parent?: string;
  children?: Group[];
};

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000_000) return `${(v / 1_000_000_000).toFixed(1)}B`;
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(2);
}

function fmtMoney(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v) || v <= 0) return "—";
  return `$${v.toFixed(2)}`;
}

function CellView({ cell, money }: { cell?: Cell; money?: boolean }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400">{cell.label || "Not implemented"}</span>;
  }
  if (cell.text) return <span className="capitalize">{cell.text}</span>;
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  return <span className="tabular-nums">{money ? fmtMoney(cell.value) : fmtNum(cell.value)}</span>;
}

function monthLabel(year: number, month: number) {
  const d = new Date(Date.UTC(year, month - 1, 1));
  return d.toLocaleString("en-US", { month: "short" });
}

function TrendSpark({ points }: { points: { volume: number }[] }) {
  if (!points.length) {
    return (
      <svg width="72" height="22" viewBox="0 0 72 22" className="block" aria-hidden>
        <path d="M2 18 H70" stroke="#e2e8f0" strokeDasharray="2 3" />
      </svg>
    );
  }
  const max = Math.max(...points.map((p) => p.volume), 1);
  const w = Math.max(4, Math.floor(72 / points.length) - 1);
  return (
    <svg width="72" height="22" viewBox="0 0 72 22" className="block" aria-hidden>
      {points.map((p, i) => {
        const h = Math.max(2, (p.volume / max) * 16);
        return <rect key={i} x={i * (w + 1)} y={20 - h} width={w} height={h} fill="#3d7eff" />;
      })}
    </svg>
  );
}

function matchesFilter(row: Row, match: MatchId) {
  if (match === "all") return true;
  if (match === "broad") return !!row.broad;
  if (match === "phrase") return !!row.phrase;
  if (match === "exact") return !!row.exact;
  return !!row.related;
}

function inGroup(row: Row, key: string) {
  if (!key || key === "all") return true;
  if (row.group === key) return true;
  if (row.subgroup && `${row.group}/${row.subgroup}` === key) return true;
  return false;
}

const FAQS = [
  {
    q: "What is Keyword Magic Tool?",
    a: "It expands a seed into keyword ideas from DataForSEO Labs suggestions (terms that contain the seed) and related searches. It is not Keyword Overview and not Search Console.",
  },
  {
    q: "What do Broad, Phrase, Exact, and Related mean?",
    a: "Broad is a Labs suggestion that contains the seed. Phrase keeps every seed word as a whole word. Exact keeps the seed as a contiguous phrase. Related comes from Labs related keywords.",
  },
  {
    q: "How are groups built?",
    a: "Groups are leftover words after removing the seed tokens. The first leftover word is the group, the second is the subgroup. This is not Semrush’s topic index.",
  },
  {
    q: "What does Volume mean?",
    a: "Average monthly Google searches in the United States from Labs. Empty stays —.",
  },
  {
    q: "What does the Trend graph show?",
    a: "Monthly search volume Labs returned for the seed. Per-row sparks use that keyword’s own monthly_searches. Missing months stay off the chart.",
  },
  {
    q: "Why is Related % Not implemented?",
    a: "Semrush Related % is top-20 URL overlap between the seed and each keyword. That extra SERP pull is not part of this lookup.",
  },
  {
    q: "Why are PKD and Potential Traffic Not implemented?",
    a: "Those are Semrush AI scores for a specific domain. DMTool does not compute them.",
  },
  {
    q: "How many keywords can I see?",
    a: "Free shows up to 10 Labs rows per report. SEO and above show up to 50 — the Labs fetch we actually run. Semrush’s 10k–50k index is larger and is not claimed here.",
  },
  {
    q: "Can I export keywords?",
    a: "Export is off on Free. SEO and above can download the visible rows as CSV. The file is labeled Export, not PDF.",
  },
  {
    q: "Is Keyword Magic Tool 2.0 included?",
    a: "No. Magic 2.0 stays Not implemented. Saved Keywords and Keyword Strategy Builder are separate pages.",
  },
];

export function KeywordMagicPanel({
  projectId,
  defaultDomain,
}: {
  projectId?: number;
  defaultDomain?: string;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [keyword, setKeyword] = useState("");
  const [domain, setDomain] = useState(defaultDomain || "");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [match, setMatch] = useState<MatchId>("all");
  const [questionsOnly, setQuestionsOnly] = useState(false);
  const [groupKey, setGroupKey] = useState("all");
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
      const res = await dashboardApi.getKeywordMagic(projectId, keyword.trim(), {});
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const search = async (refresh = false) => {
    if (!projectId) return;
    setSearching(true);
    try {
      const opts = refresh ? { refresh: true } : { fetch: true };
      const res = await dashboardApi.getKeywordMagic(projectId, keyword.trim(), opts);
      setData(res.data?.data ?? res.data);
      setGroupKey("all");
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Search failed.");
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const honesty = reports.honesty || data?.message || "";
  const rows: Row[] = reports.rows ?? [];
  const groups: Group[] = reports.groups ?? [];
  const seedTrend: { year: number; month: number; volume: number }[] = reports.seed_trend ?? [];
  const chartData = useMemo(
    () => seedTrend.map((p) => ({ label: monthLabel(p.year, p.month), volume: p.volume })),
    [seedTrend]
  );

  const filtered = useMemo(() => {
    return rows.filter((row) => {
      if (!matchesFilter(row, match)) return false;
      if (questionsOnly && !row.question) return false;
      if (!inGroup(row, groupKey)) return false;
      return true;
    });
  }, [rows, match, questionsOnly, groupKey]);

  const visibleGroups = useMemo(() => {
    const base = rows.filter((row) => matchesFilter(row, match) && (!questionsOnly || row.question));
    return groups
      .map((g) => {
        const kids = (g.children ?? []).filter((c) => base.some((r) => inGroup(r, c.key)));
        const count = base.filter((r) => r.group === g.key).length;
        const volume = base.filter((r) => r.group === g.key).reduce((n, r) => n + (r.volume || 0), 0);
        return { ...g, count, volume, children: kids };
      })
      .filter((g) => g.count > 0);
  }, [groups, rows, match, questionsOnly]);

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!filtered.length) {
      toast("No keywords to export yet.");
      return;
    }
    const header = "keyword,intent,volume,kd,cpc,competition,results,group,subgroup,question";
    const lines = filtered.map((r) =>
      [r.keyword, r.intent, r.volume, r.kd, r.cpc, r.competition, r.results, r.group, r.subgroup, r.question ? "yes" : ""]
        .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`)
        .join(",")
    );
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `keyword-magic-${data?.keyword || "export"}.csv`;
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
          onSubmit={(e) => { e.preventDefault(); search(false); }}
        >
          <div className="relative flex-1 min-w-[220px] max-w-xl">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
            <input
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              placeholder="Enter a keyword"
              className="w-full h-9 pl-8 pr-3 text-[13px] border border-slate-200 bg-white rounded-sm"
            />
          </div>
          <select disabled className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm">
            <option>United States</option>
          </select>
          <input
            value={domain}
            onChange={(e) => setDomain(e.target.value)}
            placeholder="Domain (PKD not implemented)"
            title="Personal Keyword Difficulty is not computed"
            className="h-9 px-2 text-[12px] border border-slate-200 bg-slate-50 text-slate-500 rounded-sm w-44"
          />
          <button
            type="submit"
            disabled={searching || !projectId}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
            style={{ background: ORANGE }}
          >
            {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
            Search
          </button>
        </form>

        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <Link href="/seo/keywords" className="hover:text-slate-600">Keyword Research</Link>
            {" › "}
            <span className="text-slate-600">Keyword Magic Tool</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Keyword Magic Tool{data?.keyword ? `: ${data.keyword}` : ""}
            </h1>
            {limits.plan_label ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {limits.plan_label}
              </span>
            ) : null}
            <span className="text-[11px] text-slate-400">
              {data?.used_today ?? 0}/{limits.requests_per_day ?? 10} today
              {" · "}
              {data?.used_hour ?? 0}/{limits.seeds_per_hour ?? 10} this hour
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
            <span className="inline-flex items-center gap-1.5 border-b-2 px-1" style={{ borderColor: ORANGE }}>
              🇺🇸 US
            </span>
            <span className="text-slate-400" title="This lookup is Google United States only.">🇬🇧 UK</span>
            <span>Desktop · English</span>
            <span>Currency: USD</span>
            <span className="text-slate-400">Up to {limits.results_per_report ?? 10} Labs rows</span>
          </div>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 px-4 text-[13px] border-t border-slate-100">
          <div className="flex gap-5">
            {([
              { id: "all", label: "All" },
              { id: "broad", label: "Broad" },
              { id: "phrase", label: "Phrase" },
              { id: "exact", label: "Exact" },
              { id: "related", label: "Related" },
            ] as const).map((t) => (
              <button
                key={t.id}
                type="button"
                onClick={() => { setMatch(t.id); setGroupKey("all"); }}
                className={`h-10 inline-flex items-center gap-1 border-b-2 ${match === t.id ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
              >
                {t.label}
              </button>
            ))}
          </div>
          <div className="flex gap-4">
            <button
              type="button"
              onClick={() => setQuestionsOnly(false)}
              className={`h-10 inline-flex items-center border-b-2 ${!questionsOnly ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
            >
              All keywords
            </button>
            <button
              type="button"
              onClick={() => { setQuestionsOnly(true); setGroupKey("all"); }}
              className={`h-10 inline-flex items-center border-b-2 ${questionsOnly ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
            >
              Questions
            </button>
          </div>
        </div>
      </div>

      <div className="px-4 py-4 space-y-4">
        {data?.configured === false ? (
          <p className="text-[13px] text-slate-600">{data.message}</p>
        ) : null}

        <div className="grid grid-cols-2 md:grid-cols-4 bg-white border border-slate-200">
          {[
            { label: "Keywords", value: fmtNum(filtered.length) },
            { label: "Volume", value: reports.total_volume ? fmtNum(reports.total_volume) : "—" },
            { label: "Avg KD %", value: reports.average_kd != null ? String(reports.average_kd) : "—" },
            { label: "PKD %", cell: reports.pkd as Cell | undefined },
          ].map((m, i) => (
            <div key={m.label} className={`px-3 py-3 min-h-[72px] ${i ? "border-l border-slate-200" : ""}`}>
              <p className="text-[11px] text-slate-500">{m.label}</p>
              <p className="mt-0.5 text-[18px] font-semibold text-slate-900 leading-tight">
                {m.cell ? <CellView cell={m.cell} /> : m.value}
              </p>
            </div>
          ))}
        </div>

        <div className="grid lg:grid-cols-[232px_minmax(0,1fr)] gap-4 items-start">
          <aside className="bg-white border border-slate-200">
            <div className="px-3 py-2.5 border-b border-slate-100">
              <h2 className="text-[13px] font-semibold text-slate-800">Groups</h2>
              <p className="text-[10px] text-slate-400">Leftover words after the seed</p>
            </div>
            <button
              type="button"
              onClick={() => setGroupKey("all")}
              className={`w-full flex items-center justify-between px-3 py-2 text-[12px] ${groupKey === "all" ? "bg-slate-100 text-slate-900 font-medium" : "text-slate-600 hover:bg-slate-50"}`}
            >
              <span>All keywords</span>
              <span className="tabular-nums text-slate-400">{rows.filter((r) => matchesFilter(r, match) && (!questionsOnly || r.question)).length || "—"}</span>
            </button>
            {visibleGroups.length === 0 ? (
              <p className="px-3 py-3 text-[13px] text-slate-400">—</p>
            ) : (
              <ul>
                {visibleGroups.map((g) => (
                  <li key={g.key}>
                    <button
                      type="button"
                      onClick={() => setGroupKey(g.key)}
                      className={`w-full flex items-center justify-between px-3 py-1.5 text-[12px] ${groupKey === g.key ? "bg-slate-100 text-slate-900 font-medium" : "text-slate-700 hover:bg-slate-50"}`}
                    >
                      <span className="truncate pr-2 capitalize">{g.label}</span>
                      <span className="tabular-nums text-slate-400">{g.count}</span>
                    </button>
                    {(g.children ?? []).map((c) => (
                      <button
                        key={c.key}
                        type="button"
                        onClick={() => setGroupKey(c.key)}
                        className={`w-full flex items-center justify-between pl-6 pr-3 py-1 text-[12px] ${groupKey === c.key ? "bg-slate-100 text-slate-900 font-medium" : "text-slate-500 hover:bg-slate-50"}`}
                      >
                        <span className="truncate pr-2 capitalize">{c.label}</span>
                        <span className="tabular-nums text-slate-400">{c.count}</span>
                      </button>
                    ))}
                  </li>
                ))}
              </ul>
            )}
          </aside>

          <div className="bg-white border border-slate-200 overflow-x-auto">
            <table className="w-full text-[13px] min-w-[860px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400 border-b border-slate-100">
                  <th className="text-left font-medium px-3 py-2">Keyword</th>
                  <th className="text-left font-medium px-2 py-2">Intent</th>
                  <th className="text-right font-medium px-2 py-2">Volume</th>
                  <th className="text-right font-medium px-2 py-2">Trend</th>
                  <th className="text-right font-medium px-2 py-2">KD %</th>
                  <th className="text-right font-medium px-2 py-2">CPC</th>
                  <th className="text-right font-medium px-2 py-2">Com.</th>
                  <th className="text-right font-medium px-2 py-2">Results</th>
                  <th className="text-left font-medium px-2 py-2">SF</th>
                  <th className="text-right font-medium px-2 py-2">PKD %</th>
                  <th className="text-right font-medium px-3 py-2">Related %</th>
                </tr>
              </thead>
              <tbody>
                {filtered.length === 0 ? (
                  <tr>
                    <td colSpan={11} className="px-3 py-8 text-[13px] text-slate-400">—</td>
                  </tr>
                ) : (
                  filtered.map((r) => (
                    <tr key={r.keyword} className="border-t border-slate-100">
                      <td className="px-3 py-2 font-medium">
                        {r.keyword}
                        {r.is_seed ? <span className="ml-1.5 text-[10px] uppercase text-slate-400">seed</span> : null}
                      </td>
                      <td className="px-2 py-2 capitalize text-slate-500">{r.intent || "—"}</td>
                      <td className="px-2 py-2 text-right tabular-nums">{r.volume ? fmtNum(r.volume) : "—"}</td>
                      <td className="px-2 py-2"><div className="flex justify-end"><TrendSpark points={r.trend ?? []} /></div></td>
                      <td className="px-2 py-2 text-right tabular-nums">{r.kd ? r.kd : "—"}</td>
                      <td className="px-2 py-2 text-right tabular-nums">{fmtMoney(r.cpc)}</td>
                      <td className="px-2 py-2 text-right tabular-nums">{r.competition ? Number(r.competition).toFixed(2) : "—"}</td>
                      <td className="px-2 py-2 text-right tabular-nums">{r.results ? fmtNum(r.results) : "—"}</td>
                      <td className="px-2 py-2 text-[11px] text-slate-500">{(r.serp_features ?? []).length ? r.serp_features!.length : "—"}</td>
                      <td className="px-2 py-2 text-right"><CellView cell={reports.pkd} /></td>
                      <td className="px-3 py-2 text-right"><CellView cell={reports.related_percent} /></td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>

        <div className="bg-white border border-slate-200 p-4">
          <h2 className="text-[15px] font-semibold text-slate-900">Trend</h2>
          <p className="text-[11px] text-slate-400 mt-0.5">Seed monthly searches returned by Labs. Missing months stay off the chart.</p>
          {chartData.length === 0 ? (
            <p className="text-[13px] text-slate-400 mt-6">—</p>
          ) : (
            <div className="h-[220px] mt-3">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={chartData}>
                  <CartesianGrid vertical={false} stroke="#eef2f7" />
                  <XAxis dataKey="label" tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                  <YAxis allowDecimals={false} tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                  <Tooltip />
                  <Bar dataKey="volume" fill="#3d7eff" maxBarSize={28} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </div>

        <div className="grid md:grid-cols-3 gap-4">
          <Box title="Personal Keyword Difficulty">
            <p className="text-[13px] text-slate-400">Not implemented</p>
            <p className="text-[11px] text-slate-400 mt-1">Semrush PKD is an AI score for a domain. We do not compute it.</p>
          </Box>
          <Box title="Potential Traffic">
            <p className="text-[13px] text-slate-400">Not implemented</p>
          </Box>
          <Box title="Related %">
            <p className="text-[13px] text-slate-400">Not implemented</p>
            <p className="text-[11px] text-slate-400 mt-1">Needs top-20 URL overlap between the seed and each keyword.</p>
          </Box>
          <Box title="Saved Keywords">
            <Link href="/seo/saved-keywords" className="text-[13px] font-medium" style={{ color: ORANGE }}>
              Open Saved Keywords
            </Link>
            <p className="text-[11px] text-slate-400 mt-1">Keep lists on that page. Magic 2.0 stays Not implemented.</p>
          </Box>
          <Box title="Keyword Strategy Builder">
            <Link href="/seo/keyword-strategy" className="text-[13px] font-medium" style={{ color: ORANGE }}>
              Open Keyword Strategy Builder
            </Link>
            <p className="text-[11px] text-slate-400 mt-1">Topics and pillar pages live on that page. Magic 2.0 stays Not implemented.</p>
          </Box>
          <Box title="Keyword Magic Tool 2.0">
            <p className="text-[13px] text-slate-400">Not implemented</p>
            <p className="text-[11px] text-slate-400 mt-1">Semantic topics and AI prompts stay out of this replica.</p>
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
