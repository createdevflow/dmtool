"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { ChevronDown, Download, HelpCircle, Loader2, Plus } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Preset = "all" | "strategy" | "conversions" | "traffic";
type TabId = "topics" | "table";
type Row = {
  keyword: string;
  intent?: string;
  volume?: number;
  kd?: number;
  cpc?: number;
  competition?: number;
  results?: number;
  trend?: { year: number; month: number; volume: number }[];
  topic?: string;
  page?: string;
  page_kind?: string;
};
type Page = {
  key: string;
  title: string;
  kind: string;
  topic: string;
  parent?: string;
  volume: number;
  avg_kd?: number | null;
  intent?: string;
  keywords: Row[];
};
type Topic = {
  key: string;
  label: string;
  volume: number;
  avg_kd?: number | null;
  pages: Page[];
};

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000_000) return `${(v / 1_000_000_000).toFixed(1)}B`;
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(2);
}

function monthLabel(year: number, month: number) {
  const d = new Date(Date.UTC(year, month - 1, 1));
  return d.toLocaleString("en-US", { month: "short" });
}

function pageMatches(page: Page, preset: Preset) {
  if (preset === "all" || preset === "traffic") return true;
  const intent = (page.intent || "").toLowerCase();
  if (preset === "conversions") return intent === "commercial" || intent === "transactional";
  const kd = page.avg_kd ?? 0;
  return (page.volume || 0) > 0 && (kd === 0 || kd < 50);
}

const FAQS = [
  {
    q: "What is Keyword Strategy Builder?",
    a: "It turns up to 5 seed keywords into Topics, pillar pages, and subpages so you can plan content. It is not Keyword Overview and not Keyword Magic Tool.",
  },
  {
    q: "How are Topics and pages built?",
    a: "Labs suggestions and related searches for the first seed are grouped by leftover words after removing the seed. The highest-volume keyword in a group is the pillar candidate. Extra seeds are stored as labels. This is not Semrush’s top-10 URL-overlap clustering.",
  },
  {
    q: "What does the Topical Overview graph show?",
    a: "Topic search volume from Labs for the groups we actually returned. Missing topics stay off the chart. We do not invent cluster scores.",
  },
  {
    q: "What does the Trend graph show?",
    a: "Monthly search volume Labs returned for the first seed. Missing months stay off the chart.",
  },
  {
    q: "Why is Create locked on Free?",
    a: "Semrush gives 0 structuring actions without the SEO Toolkit. SEO has 10 per month, Pro+ 30, Advanced 50.",
  },
  {
    q: "How many keywords are in a list?",
    a: "Up to 50 Labs rows on paid plans — the fetch we actually run. Semrush’s 10,000-keyword analysis is not claimed here.",
  },
  {
    q: "What do the preset filters do?",
    a: "All Pages shows every page. Quick Conversions keeps commercial or transactional intent. More Potential Traffic sorts by volume. Best for Strategy keeps pages with volume and KD under 50. These are filters over real Labs rows, not Semrush AI.",
  },
  {
    q: "Why is Generate content Not implemented?",
    a: "Semrush opens Article in Content Optimizer and SEO brief in SEO Brief Generator. DMTool does not have those products.",
  },
  {
    q: "Can I share a list?",
    a: "Share by email stays Not implemented. Export CSV is on for SEO and above.",
  },
  {
    q: "Is this Saved Keywords?",
    a: "No. Saved Keywords is a separate page for lists you paste or import. This page clusters seeds into Topics and pillar pages.",
  },
];

export function KeywordStrategyPanel({
  projectId,
}: {
  projectId?: number;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [seedFields, setSeedFields] = useState(["", "", "", "", ""]);
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [listId, setListId] = useState<number | null>(null);
  const [preset, setPreset] = useState<Preset>("all");
  const [tab, setTab] = useState<TabId>("topics");
  const [openPage, setOpenPage] = useState<string | null>(null);
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const seedLine = seedFields.map((s) => s.trim()).filter(Boolean).join(",");

  const load = async (id?: number | null) => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getKeywordStrategy(projectId, {
        seeds: seedLine || undefined,
        listId: id || undefined,
      });
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(null); }, [projectId]);

  const create = async () => {
    if (!projectId) return;
    setCreating(true);
    try {
      const res = await dashboardApi.getKeywordStrategy(projectId, { seeds: seedLine, fetch: true });
      const next = res.data?.data ?? res.data;
      setData(next);
      const id = next?.list?.id;
      if (id) setListId(id);
      setPreset("all");
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Create failed.");
    } finally {
      setCreating(false);
    }
  };

  const refresh = async () => {
    if (!projectId || !listId) return;
    setCreating(true);
    try {
      const res = await dashboardApi.getKeywordStrategy(projectId, { listId, refresh: true });
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Refresh failed.");
    } finally {
      setCreating(false);
    }
  };

  const openList = async (id: number) => {
    setListId(id);
    setOpenPage(null);
    await load(id);
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const honesty = reports.honesty || data?.message || "";
  const lists: any[] = data?.lists ?? [];
  const topics: Topic[] = reports.topics ?? [];
  const pages: Page[] = reports.pages ?? [];
  const rows: Row[] = reports.rows ?? [];
  const createLocked = !limits.actions_per_month;
  const seedTrend: { year: number; month: number; volume: number }[] = reports.seed_trend ?? [];
  const chartTopics = useMemo(
    () => (topics as Topic[]).map((t) => ({ label: t.label, volume: t.volume })),
    [topics]
  );
  const chartTrend = useMemo(
    () => seedTrend.map((p) => ({ label: monthLabel(p.year, p.month), volume: p.volume })),
    [seedTrend]
  );

  const visiblePages = useMemo(() => {
    const matched = pages.filter((p) => pageMatches(p, preset));
    if (preset === "traffic") {
      return [...matched].sort((a, b) => (b.volume || 0) - (a.volume || 0));
    }
    return matched;
  }, [pages, preset]);

  const visibleTopics = useMemo(() => {
    const keys = new Set(visiblePages.map((p) => p.topic));
    return topics
      .map((t) => ({ ...t, pages: t.pages.filter((p) => visiblePages.some((v) => v.key === p.key)) }))
      .filter((t) => keys.has(t.key) && t.pages.length);
  }, [topics, visiblePages]);

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!rows.length) {
      toast("No keywords to export yet.");
      return;
    }
    const header = "keyword,intent,volume,kd,cpc,topic,page,page_kind";
    const lines = rows.map((r) =>
      [r.keyword, r.intent, r.volume, r.kd, r.cpc, r.topic, r.page, r.page_kind]
        .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`)
        .join(",")
    );
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `keyword-strategy-${data?.keyword || "export"}.csv`;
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
          className="flex flex-wrap items-end gap-2 px-4 py-2.5 border-b border-slate-100"
          onSubmit={(e) => { e.preventDefault(); create(); }}
        >
          {seedFields.map((value, i) => (
            <input
              key={i}
              value={value}
              onChange={(e) => {
                const next = [...seedFields];
                next[i] = e.target.value;
                setSeedFields(next);
              }}
              placeholder={i === 0 ? "Seed keyword" : `Seed ${i + 1}`}
              className="h-9 px-2 text-[13px] border border-slate-200 bg-white rounded-sm w-[160px]"
            />
          ))}
          <select disabled className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm">
            <option>United States</option>
          </select>
          <button
            type="submit"
            disabled={creating || !projectId || createLocked}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
            style={{ background: ORANGE }}
          >
            {creating ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Plus className="w-3.5 h-3.5" />}
            Create
          </button>
        </form>

        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <Link href="/seo/keywords" className="hover:text-slate-600">Keyword Research</Link>
            {" › "}
            <span className="text-slate-600">Keyword Strategy Builder</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Keyword Strategy Builder{data?.keyword ? `: ${data.keyword}` : ""}
            </h1>
            {limits.plan_label ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {limits.plan_label}
              </span>
            ) : null}
            <span className="text-[11px] text-slate-400">
              {data?.used_month ?? 0}/{limits.actions_per_month ?? 0} actions this month
              {" · "}
              {data?.used_refreshes ?? 0}/{limits.refreshes_per_month ?? 0} refreshes
            </span>
            <button
              type="button"
              onClick={exportCSV}
              disabled={!limits.export_csv}
              className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-50 rounded-sm"
            >
              <Download className="w-3.5 h-3.5" /> Export
            </button>
            <button
              type="button"
              disabled
              title="List sharing is not implemented"
              className="inline-flex h-8 items-center px-2.5 text-[12px] text-slate-400 border border-slate-200 bg-slate-50 rounded-sm"
            >
              Share
            </button>
          </div>
          <div className="mt-2 flex flex-wrap items-center gap-3 text-[12px] text-slate-600">
            <span className="inline-flex items-center gap-1.5 border-b-2 px-1" style={{ borderColor: ORANGE }}>
              🇺🇸 US
            </span>
            <span className="text-slate-400" title="This lookup is Google United States only.">🇬🇧 UK</span>
            <span>Desktop · English</span>
            <span className="text-slate-400">Up to {limits.results_per_list || 0} Labs rows</span>
          </div>
        </div>

        {listId ? (
          <>
            <div className="flex flex-wrap gap-5 px-4 text-[13px] border-t border-slate-100">
              {([
                { id: "all", label: "All Pages" },
                { id: "strategy", label: "Best for Strategy" },
                { id: "conversions", label: "Quick Conversions" },
                { id: "traffic", label: "More Potential Traffic" },
              ] as const).map((t) => (
                <button
                  key={t.id}
                  type="button"
                  onClick={() => setPreset(t.id)}
                  className={`h-10 inline-flex items-center border-b-2 ${preset === t.id ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
                >
                  {t.label}
                </button>
              ))}
              <button
                type="button"
                onClick={refresh}
                disabled={creating || !limits.refreshes_per_month}
                className="ml-auto h-10 text-[12px] text-slate-500"
              >
                Refresh metrics
              </button>
            </div>
            <div className="flex gap-5 px-4 text-[13px] border-t border-slate-100">
              {([
                { id: "topics", label: "Topics and pages" },
                { id: "table", label: "Table" },
              ] as const).map((t) => (
                <button
                  key={t.id}
                  type="button"
                  onClick={() => setTab(t.id)}
                  className={`h-10 inline-flex items-center border-b-2 ${tab === t.id ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
                >
                  {t.label}
                </button>
              ))}
            </div>
          </>
        ) : null}
      </div>

      <div className="px-4 py-4 space-y-4">
        {data?.configured === false ? (
          <p className="text-[13px] text-slate-600">{data.message}</p>
        ) : null}
        {createLocked ? (
          <p className="text-[13px] text-slate-500">Create is locked on Free. Semrush gives 0 structuring actions without the SEO Toolkit.</p>
        ) : null}

        {!listId ? (
          <div className="bg-white border border-slate-200">
            <div className="px-4 py-3 border-b border-slate-100">
              <h2 className="text-[15px] font-semibold text-slate-900">Your lists</h2>
              <p className="text-[11px] text-slate-400">Structured lists from Create. Shared with Me stays Not implemented.</p>
            </div>
            {lists.length === 0 ? (
              <p className="px-4 py-8 text-[13px] text-slate-400">—</p>
            ) : (
              <table className="w-full text-[13px]">
                <thead>
                  <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                    <th className="text-left px-4 py-2">List</th>
                    <th className="text-left px-4 py-2">Seeds</th>
                    <th className="text-right px-4 py-2">Keywords</th>
                  </tr>
                </thead>
                <tbody>
                  {lists.map((item) => (
                    <tr key={item.id} className="border-t border-slate-100">
                      <td className="px-4 py-2">
                        <button type="button" className="font-medium text-slate-800 hover:underline" onClick={() => openList(item.id)}>
                          {item.name}
                        </button>
                      </td>
                      <td className="px-4 py-2 text-slate-500">{item.seeds || "—"}</td>
                      <td className="px-4 py-2 text-right tabular-nums">{item.keyword_count || "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        ) : (
          <>
            <div className="grid grid-cols-2 md:grid-cols-4 bg-white border border-slate-200">
              {[
                { label: "Topics", value: fmtNum(visibleTopics.length) },
                { label: "Pages", value: fmtNum(visiblePages.length) },
                { label: "Volume", value: reports.total_volume ? fmtNum(reports.total_volume) : "—" },
                { label: "Avg KD %", value: reports.average_kd != null ? String(reports.average_kd) : "—" },
              ].map((m, i) => (
                <div key={m.label} className={`px-3 py-3 min-h-[72px] ${i ? "border-l border-slate-200" : ""}`}>
                  <p className="text-[11px] text-slate-500">{m.label}</p>
                  <p className="mt-0.5 text-[18px] font-semibold text-slate-900">{m.value}</p>
                </div>
              ))}
            </div>

            <div className="bg-white border border-slate-200 p-4">
              <h2 className="text-[15px] font-semibold text-slate-900">Topical Overview</h2>
              <p className="text-[11px] text-slate-400 mt-0.5">Topic volume from leftover-word groups. Missing topics stay off the chart.</p>
              {chartTopics.length === 0 ? (
                <p className="text-[13px] text-slate-400 mt-6">—</p>
              ) : (
                <div className="h-[220px] mt-3">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={chartTopics} layout="vertical">
                      <CartesianGrid horizontal={false} stroke="#eef2f7" />
                      <XAxis type="number" allowDecimals={false} tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                      <YAxis type="category" dataKey="label" width={110} tick={{ fontSize: 11, fill: "#94a3b8" }} axisLine={false} tickLine={false} />
                      <Tooltip />
                      <Bar dataKey="volume" fill="#3d7eff" maxBarSize={18} />
                    </BarChart>
                  </ResponsiveContainer>
                </div>
              )}
            </div>

            <div className="bg-white border border-slate-200 p-4">
              <h2 className="text-[15px] font-semibold text-slate-900">Trend</h2>
              <p className="text-[11px] text-slate-400 mt-0.5">First-seed monthly searches returned by Labs.</p>
              {chartTrend.length === 0 ? (
                <p className="text-[13px] text-slate-400 mt-6">—</p>
              ) : (
                <div className="h-[220px] mt-3">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={chartTrend}>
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

            {tab === "topics" ? (
              <div className="bg-white border border-slate-200">
                <div className="px-4 py-3 border-b border-slate-100">
                  <h2 className="text-[15px] font-semibold text-slate-900">Topics and pages</h2>
                </div>
                {visibleTopics.length === 0 ? (
                  <p className="px-4 py-8 text-[13px] text-slate-400">—</p>
                ) : (
                  visibleTopics.map((topic) => (
                    <div key={topic.key} className="border-t border-slate-100">
                      <div className="px-4 py-2 bg-slate-50 flex items-center justify-between">
                        <span className="text-[13px] font-semibold capitalize">{topic.label}</span>
                        <span className="text-[12px] tabular-nums text-slate-500">{fmtNum(topic.volume)}</span>
                      </div>
                      {topic.pages.map((page) => (
                        <div key={page.key} className="border-t border-slate-50">
                          <button
                            type="button"
                            className="w-full flex items-center gap-3 px-4 py-2 text-left text-[13px]"
                            onClick={() => setOpenPage(openPage === page.key ? null : page.key)}
                          >
                            <span className="w-16 text-[10px] uppercase text-slate-400">{page.kind}</span>
                            <span className="font-medium flex-1">{page.title}</span>
                            <span className="capitalize text-slate-500">{page.intent || "—"}</span>
                            <span className="tabular-nums w-16 text-right">{page.volume ? fmtNum(page.volume) : "—"}</span>
                            <span className="tabular-nums w-10 text-right text-slate-500">{page.avg_kd ?? "—"}</span>
                            <ChevronDown className={`w-4 h-4 text-slate-400 ${openPage === page.key ? "rotate-180" : ""}`} />
                          </button>
                          {openPage === page.key ? (
                            <div className="px-4 pb-3">
                              {(page.keywords ?? []).length === 0 ? (
                                <p className="text-[13px] text-slate-400">—</p>
                              ) : (
                                <table className="w-full text-[13px]">
                                  <thead>
                                    <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                                      <th className="text-left py-1">Keyword</th>
                                      <th className="text-right py-1">Vol</th>
                                      <th className="text-right py-1">KD</th>
                                    </tr>
                                  </thead>
                                  <tbody>
                                    {page.keywords.map((k) => (
                                      <tr key={k.keyword} className="border-t border-slate-100">
                                        <td className="py-1.5">{k.keyword}</td>
                                        <td className="py-1.5 text-right tabular-nums">{k.volume ? fmtNum(k.volume) : "—"}</td>
                                        <td className="py-1.5 text-right tabular-nums">{k.kd || "—"}</td>
                                      </tr>
                                    ))}
                                  </tbody>
                                </table>
                              )}
                              <p className="mt-2 text-[11px] text-slate-400">Potential SERP competitors: Not implemented</p>
                            </div>
                          ) : null}
                        </div>
                      ))}
                    </div>
                  ))
                )}
              </div>
            ) : (
              <div className="bg-white border border-slate-200 overflow-x-auto">
                <table className="w-full text-[13px] min-w-[720px]">
                  <thead>
                    <tr className="text-[10px] uppercase tracking-wider text-slate-400 border-b border-slate-100">
                      <th className="text-left px-3 py-2">Keyword</th>
                      <th className="text-left px-2 py-2">Topic</th>
                      <th className="text-left px-2 py-2">Page</th>
                      <th className="text-left px-2 py-2">Intent</th>
                      <th className="text-right px-2 py-2">Volume</th>
                      <th className="text-right px-2 py-2">KD %</th>
                      <th className="text-right px-3 py-2">CPC</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rows.length === 0 ? (
                      <tr><td colSpan={7} className="px-3 py-8 text-slate-400">—</td></tr>
                    ) : (
                      rows.map((r) => (
                        <tr key={r.keyword} className="border-t border-slate-100">
                          <td className="px-3 py-2 font-medium">{r.keyword}</td>
                          <td className="px-2 py-2 capitalize text-slate-500">{r.topic || "—"}</td>
                          <td className="px-2 py-2">{r.page || "—"}</td>
                          <td className="px-2 py-2 capitalize text-slate-500">{r.intent || "—"}</td>
                          <td className="px-2 py-2 text-right tabular-nums">{r.volume ? fmtNum(r.volume) : "—"}</td>
                          <td className="px-2 py-2 text-right tabular-nums">{r.kd || "—"}</td>
                          <td className="px-3 py-2 text-right tabular-nums">{r.cpc ? `$${Number(r.cpc).toFixed(2)}` : "—"}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}

        <div className="grid md:grid-cols-3 gap-4">
          <Box title="Generate content">
            <p className="text-[13px] text-slate-400">Not implemented</p>
            <p className="text-[11px] text-slate-400 mt-1">Article and SEO brief open Semrush Content Optimizer. We do not have that product.</p>
          </Box>
          <Box title="Share">
            <p className="text-[13px] text-slate-400">Not implemented</p>
          </Box>
          <Box title="Saved Keywords">
            <Link href="/seo/saved-keywords" className="text-[13px] font-medium" style={{ color: ORANGE }}>
              Open Saved Keywords
            </Link>
            <p className="text-[11px] text-slate-400 mt-1">Manual lists live on that page.</p>
          </Box>
          <Box title="Domain diversity">
            <p className="text-[13px] text-slate-400">Not implemented</p>
          </Box>
          <Box title="Potential SERP competitors">
            <p className="text-[13px] text-slate-400">Not implemented</p>
          </Box>
          <Box title="Shared with Me">
            <p className="text-[13px] text-slate-400">Not implemented</p>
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
