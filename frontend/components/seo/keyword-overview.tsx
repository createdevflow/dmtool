"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { ChevronDown, Download, HelpCircle, Loader2, Lock, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type TabId = "overview" | "bulk";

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
      <svg width="72" height="22" viewBox="0 0 72 22" className="mt-2 block" aria-hidden>
        <path d="M2 18 H70" stroke="#e2e8f0" strokeDasharray="2 3" />
      </svg>
    );
  }
  const max = Math.max(...points.map((p) => p.volume), 1);
  const w = Math.max(4, Math.floor(72 / points.length) - 1);
  return (
    <svg width="72" height="22" viewBox="0 0 72 22" className="mt-2 block" aria-hidden>
      {points.map((p, i) => {
        const h = Math.max(2, (p.volume / max) * 16);
        return <rect key={i} x={i * (w + 1)} y={20 - h} width={w} height={h} fill="#3d7eff" />;
      })}
    </svg>
  );
}

const FAQS = [
  {
    q: "What does Volume mean?",
    a: "Average monthly Google searches for this keyword in the United States, from DataForSEO Labs. It is not Search Console impressions.",
  },
  {
    q: "What does the Trend graph show?",
    a: "Monthly search volume from Labs for the months the vendor returned. The last bar is the most recent month in that series. We do not invent missing months.",
  },
  {
    q: "What is Keyword Difficulty?",
    a: "Labs KD is a 0–100 estimate of how hard it is to rank in Google’s top 10. Empty stays —.",
  },
  {
    q: "What is search intent?",
    a: "Labs main intent: informational, navigational, commercial, or transactional.",
  },
  {
    q: "What are CPC and Competitive Density?",
    a: "CPC is average Google Ads cost per click. Competitive Density is Labs paid competition from 0 to 1. Both are advertising metrics, not organic rank.",
  },
  {
    q: "Why is Global Volume Not implemented?",
    a: "Global volume sums every country database. This lookup is Google United States only, so we do not copy US volume into Global Volume.",
  },
  {
    q: "Why are PKD, Potential Traffic, and Topical Authority Not implemented?",
    a: "Those are Semrush AI scores for a specific domain. DMTool does not compute them.",
  },
  {
    q: "Why is SERP Analysis empty?",
    a: "Top organic URLs need a live SERP pull. That extra vendor call is not part of this lookup.",
  },
  {
    q: "Can I analyze keywords in bulk?",
    a: "Yes. Bulk Analysis sends one daily request for up to 10 keywords on Free, or 30 on SEO and above. Local city metrics are not in this lookup.",
  },
  {
    q: "Is this Google Search Console?",
    a: "No. Keyword Overview is DataForSEO Labs estimates. GSC stays on Rank Tracking / Overview when connected.",
  },
];

export function KeywordOverviewPanel({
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
  const [bulkText, setBulkText] = useState("");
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
      const res = await dashboardApi.getKeywordOverview(projectId, keyword.trim(), {});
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
      const res = tab === "bulk"
        ? await dashboardApi.getKeywordOverview(projectId, "", { ...opts, keywords: bulkText })
        : await dashboardApi.getKeywordOverview(projectId, keyword.trim(), opts);
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Search failed.");
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const overview = reports.overview ?? {};
  const honesty = reports.honesty || data?.message || "";
  const trend: any[] = reports.trend ?? [];
  const chartData = useMemo(
    () => trend.map((p: any) => ({ label: monthLabel(p.year, p.month), volume: p.volume })),
    [trend]
  );

  const exportCSV = () => {
    const rows = tab === "bulk" ? (data?.bulk ?? []) : (reports.variations ?? []).concat(reports.questions ?? []);
    if (!rows.length) {
      toast("No keywords to export yet.");
      return;
    }
    const header = tab === "bulk"
      ? "keyword,intent,volume,kd,cpc,competition,results"
      : "keyword,volume,kd,cpc";
    const lines = rows.map((r: any) => {
      if (tab === "bulk") {
        return [r.keyword, r.intent?.text, r.volume?.value, r.kd?.value, r.cpc?.value, r.competitive_density?.value, r.results?.value]
          .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(",");
      }
      return [r.keyword, r.search_volume, r.kd, r.cpc]
        .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(",");
    });
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `keyword-overview-${data?.keyword || "export"}.csv`;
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
          {tab === "overview" ? (
            <div className="relative flex-1 min-w-[220px] max-w-xl">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
              <input
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                placeholder="Enter a keyword"
                className="w-full h-9 pl-8 pr-3 text-[13px] border border-slate-200 bg-white rounded-sm"
              />
            </div>
          ) : (
            <div className="flex-1 min-w-[220px] max-w-xl">
              <textarea
                value={bulkText}
                onChange={(e) => setBulkText(e.target.value)}
                placeholder={"One keyword per line (max " + (limits.bulk_max ?? 10) + ")"}
                rows={2}
                className="w-full px-3 py-1.5 text-[13px] border border-slate-200 bg-white rounded-sm"
              />
            </div>
          )}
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
            <span className="text-slate-600">Keyword Overview</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Keyword Overview{data?.keyword ? `: ${data.keyword}` : ""}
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
            <span className="inline-flex items-center gap-1.5 border-b-2 px-1" style={{ borderColor: ORANGE }}>
              🇺🇸 US
            </span>
            <span className="text-slate-400" title="This lookup is Google United States only.">🇬🇧 UK</span>
            <span>Desktop · English</span>
            <span className="inline-flex items-center gap-1 text-slate-400" title="Monthly history back to 2012 is Guru/Business on Semrush. We show the Labs 12-month series when present.">
              Date: current snapshot {limits.historical ? "" : ""}
              {!limits.historical ? <Lock className="w-3 h-3" /> : null}
            </span>
            <span>Currency: USD</span>
          </div>
        </div>

        <div className="flex gap-5 px-4 text-[13px] border-t border-slate-100">
          {([
            { id: "overview", label: "Overview" },
            { id: "bulk", label: "Bulk Analysis" },
          ] as const).map((t) => (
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
        {data?.configured === false ? (
          <p className="text-[13px] text-slate-600">{data.message}</p>
        ) : null}

        {tab === "overview" && (
          <>
            <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-8 bg-white border border-slate-200">
              {[
                { key: "volume", label: "Volume" },
                { key: "global_volume", label: "Global Volume" },
                { key: "kd", label: "KD %" },
                { key: "intent", label: "Intent" },
                { key: "cpc", label: "CPC", money: true },
                { key: "competitive_density", label: "Competitive Density" },
                { key: "results", label: "Results" },
                { key: "pkd", label: "PKD %" },
              ].map((m, i) => {
                const cell: Cell = overview[m.key] ?? { status: "empty" };
                return (
                  <div key={m.key} className={`px-3 py-3 min-h-[96px] ${i ? "border-l border-slate-200" : ""}`}>
                    <p className="text-[11px] text-slate-500">{m.label}</p>
                    <p className="mt-0.5 text-[18px] font-semibold text-slate-900 leading-tight">
                      <CellView cell={cell} money={m.money} />
                    </p>
                    {m.key === "volume" ? <TrendSpark points={trend} /> : null}
                    {cell.hint ? <p className="mt-1 text-[10px] text-slate-400 leading-snug">{cell.hint}</p> : null}
                  </div>
                );
              })}
            </div>

            <div className="grid md:grid-cols-3 gap-4">
              <Box title="Personal Keyword Difficulty">
                <p className="text-[13px] text-slate-400">Not implemented</p>
                <p className="text-[11px] text-slate-400 mt-1">Semrush PKD is an AI score for a domain. We do not compute it.</p>
              </Box>
              <Box title="Potential Traffic">
                <p className="text-[13px] text-slate-400">Not implemented</p>
              </Box>
              <Box title="Topical Authority">
                <p className="text-[13px] text-slate-400">Not implemented</p>
              </Box>
            </div>

            <div className="bg-white border border-slate-200 p-4">
              <h2 className="text-[15px] font-semibold text-slate-900">Trend</h2>
              <p className="text-[11px] text-slate-400 mt-0.5">Last months returned by Labs. Missing months stay off the chart.</p>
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

            <div className="bg-white border border-slate-200 p-4">
              <h2 className="text-[15px] font-semibold text-slate-900 mb-2">SERP Features</h2>
              {(reports.serp_features ?? []).length === 0 ? (
                <p className="text-[13px] text-slate-400">—</p>
              ) : (
                <div className="flex flex-wrap gap-1.5">
                  {(reports.serp_features ?? []).map((f: string) => (
                    <span key={f} className="h-6 px-2 inline-flex items-center text-[11px] bg-slate-100 text-slate-700 capitalize">
                      {f.replace(/_/g, " ")}
                    </span>
                  ))}
                </div>
              )}
            </div>

            <div>
              <h2 className="text-[15px] font-semibold text-slate-900 mb-2">Keyword ideas</h2>
              <div className="grid md:grid-cols-3 gap-4">
                <Box title="Keyword Variations">
                  <IdeaTable rows={reports.variations ?? []} />
                </Box>
                <Box title="Questions">
                  <IdeaTable rows={reports.questions ?? []} />
                </Box>
                <Box title="Keyword Strategy">
                  <Link href="/seo/keyword-strategy" className="text-[13px] font-medium" style={{ color: ORANGE }}>
                    Open Keyword Strategy Builder
                  </Link>
                  <p className="text-[11px] text-slate-400 mt-1">Overview does not have a cluster index. Topics and pillar pages live on Keyword Strategy Builder.</p>
                </Box>
              </div>
            </div>

            <div className="grid md:grid-cols-2 gap-4">
              <Box title="SERP Analysis">
                <p className="text-[13px] text-slate-400">Not implemented</p>
                <p className="text-[11px] text-slate-400 mt-1">Top organic URLs need a live SERP pull. View SERP and Update metrics are not wired.</p>
              </Box>
              <Box title="Your potential">
                <p className="text-[13px] text-slate-400">Not implemented</p>
              </Box>
              <Box title="PLA copies">
                <p className="text-[13px] text-slate-400">Not implemented</p>
              </Box>
              <Box title="Ad copies">
                <p className="text-[13px] text-slate-400">Not implemented</p>
              </Box>
              <Box title="Keyword Ad History">
                <p className="text-[13px] text-slate-400">Not implemented</p>
              </Box>
            </div>
          </>
        )}

        {tab === "bulk" && (
          <div className="bg-white border border-slate-200">
            <div className="px-4 py-3 border-b border-slate-100 text-[12px] text-slate-500">
              Up to {limits.bulk_max ?? 10} keywords per search. Local city metrics are not available in bulk.
            </div>
            <div className="p-4 overflow-x-auto">
              {!(data?.bulk ?? []).length ? (
                <p className="text-[13px] text-slate-400">—</p>
              ) : (
                <table className="w-full text-[13px]">
                  <thead>
                    <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                      <th className="text-left py-1">Keyword</th>
                      <th className="text-left py-1">Intent</th>
                      <th className="text-right py-1">Volume</th>
                      <th className="text-right py-1">Trend</th>
                      <th className="text-right py-1">KD %</th>
                      <th className="text-right py-1">CPC</th>
                      <th className="text-right py-1">Comp.</th>
                      <th className="text-left py-1 pl-3">SF</th>
                      <th className="text-right py-1">Results</th>
                    </tr>
                  </thead>
                  <tbody>
                    {(data.bulk ?? []).map((r: any) => (
                      <tr key={r.keyword} className="border-t border-slate-100">
                        <td className="py-2 font-medium">{r.keyword}</td>
                        <td className="py-2 capitalize text-slate-500">{r.intent?.text || "—"}</td>
                        <td className="py-2 text-right tabular-nums"><CellView cell={r.volume} /></td>
                        <td className="py-2"><div className="flex justify-end"><TrendSpark points={r.trend ?? []} /></div></td>
                        <td className="py-2 text-right tabular-nums"><CellView cell={r.kd} /></td>
                        <td className="py-2 text-right tabular-nums"><CellView cell={r.cpc} money /></td>
                        <td className="py-2 text-right tabular-nums"><CellView cell={r.competitive_density} /></td>
                        <td className="py-2 pl-3 text-[11px] text-slate-500">
                          {(r.serp_features ?? []).length ? r.serp_features.length : "—"}
                        </td>
                        <td className="py-2 text-right tabular-nums"><CellView cell={r.results} /></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </div>
          </div>
        )}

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

function IdeaTable({ rows }: { rows: any[] }) {
  if (!rows.length) return <p className="text-[13px] text-slate-400">—</p>;
  return (
    <table className="w-full text-[13px]">
      <thead>
        <tr className="text-[10px] uppercase tracking-wider text-slate-400">
          <th className="text-left py-1">Keyword</th>
          <th className="text-right py-1">Vol</th>
          <th className="text-right py-1">KD</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.keyword} className="border-t border-slate-100">
            <td className="py-1.5 font-medium">{r.keyword}</td>
            <td className="py-1.5 text-right tabular-nums">{r.search_volume > 0 ? fmtNum(r.search_volume) : "—"}</td>
            <td className="py-1.5 text-right tabular-nums">{r.kd > 0 ? r.kd : "—"}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
