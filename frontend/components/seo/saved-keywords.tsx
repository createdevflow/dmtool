"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { ChevronDown, Download, HelpCircle, Loader2, Plus } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type ListTab = "all" | "mine" | "shared";
type Row = {
  keyword: string;
  tags?: string[];
  intent?: string;
  volume?: number;
  kd?: number;
  cpc?: number;
  serp_features?: string[];
  trend?: { year: number; month: number; volume: number }[];
  found?: boolean;
  updated?: string;
};

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000_000) return `${(v / 1_000_000_000).toFixed(1)}B`;
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(2);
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

const FAQS = [
  {
    q: "What is Saved Keywords?",
    a: "It is a list of keywords you keep from Magic, Overview, paste, or import. It is not Keyword Strategy Builder, which clusters seeds into Topics and pillar pages.",
  },
  {
    q: "Where are my manually created Strategy Builder lists?",
    a: "On Semrush those moved here. In DMTool, Strategy Builder lists stay on Keyword Strategy Builder. Saved Keywords holds lists you create on this page.",
  },
  {
    q: "How often is keyword data updated?",
    a: "On request. Click Update metrics. Free has 0 refreshes. SEO has 250 per month, Pro+ 1,000, Advanced 5,000. Opening a list does not count.",
  },
  {
    q: "Can a list include more than 1 target country?",
    a: "No. This replica is United States only. Extra country databases stay Not implemented.",
  },
  {
    q: "How many lists and keywords can I have?",
    a: "Unlimited lists. Each list can store up to 5,000 keywords. Each Add fetches Labs metrics for up to 10 keywords on Free or 30 on paid — the batch we actually run, not a live 5,000-row Semrush index.",
  },
  {
    q: "What does the Volume Overview graph show?",
    a: "Search volume Labs returned for keywords in the open list. Missing or empty volumes stay off the chart. We do not invent bars.",
  },
  {
    q: "What does Volume Trend show?",
    a: "The last 12 months Labs returned for that keyword. Missing months stay off the sparkline.",
  },
  {
    q: "Why is Generate content Not implemented?",
    a: "Semrush opens Article in Content Optimizer and SEO brief in SEO Brief Generator. DMTool does not have those products.",
  },
  {
    q: "What can people I share a list with do?",
    a: "Share by email stays Not implemented. Shared with Me is empty. Export CSV is on for SEO and above.",
  },
  {
    q: "What happens if I add a keyword already in the list?",
    a: "It is not added again. The daily Add still counts because you clicked Add keywords.",
  },
];

export function SavedKeywordsPanel({
  projectId,
}: {
  projectId?: number;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [listName, setListName] = useState("");
  const [draft, setDraft] = useState("");
  const [commonTag, setCommonTag] = useState("");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [listId, setListId] = useState<number | null>(null);
  const [homeTab, setHomeTab] = useState<ListTab>("all");
  const [query, setQuery] = useState("");
  const [intent, setIntent] = useState("all");
  const [tag, setTag] = useState("all");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const load = async (id?: number | null) => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getSavedKeywords(projectId, { listId: id || undefined });
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(null); }, [projectId]);

  const createList = async () => {
    if (!projectId || !listName.trim()) return;
    setSaving(true);
    try {
      const res = await dashboardApi.getSavedKeywords(projectId, { name: listName.trim(), fetch: true });
      const next = res.data?.data ?? res.data;
      setData(next);
      const id = next?.list?.id;
      if (id) setListId(id);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Create list failed.");
    } finally {
      setSaving(false);
    }
  };

  const addKeywords = async () => {
    if (!projectId || !draft.trim()) return;
    setSaving(true);
    try {
      const res = await dashboardApi.getSavedKeywords(projectId, {
        listId: listId || undefined,
        name: listName.trim() || undefined,
        keywords: draft,
        tags: commonTag.trim() || undefined,
        fetch: true,
      });
      const next = res.data?.data ?? res.data;
      setData(next);
      const id = next?.list?.id;
      if (id) setListId(id);
      setDraft("");
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Add keywords failed.");
    } finally {
      setSaving(false);
    }
  };

  const refresh = async () => {
    if (!projectId || !listId) return;
    setSaving(true);
    try {
      const res = await dashboardApi.getSavedKeywords(projectId, { listId, refresh: true });
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Update metrics failed.");
    } finally {
      setSaving(false);
    }
  };

  const openList = async (id: number) => {
    setListId(id);
    await load(id);
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const honesty = reports.honesty || data?.message || "";
  const lists: any[] = data?.lists ?? [];
  const rows: Row[] = reports.rows ?? [];
  const volumeChart: { keyword: string; volume: number }[] = reports.volume_chart ?? [];
  const refreshLocked = !limits.refreshes_per_month;

  const allTags = useMemo(() => {
    const set = new Set<string>();
    rows.forEach((r) => (r.tags ?? []).forEach((t) => set.add(t)));
    return [...set].sort();
  }, [rows]);

  const visibleRows = useMemo(() => {
    return rows.filter((r) => {
      if (query && !r.keyword.toLowerCase().includes(query.toLowerCase())) return false;
      if (intent !== "all" && (r.intent || "").toLowerCase() !== intent) return false;
      if (tag !== "all") {
        if (tag === "none") return !(r.tags && r.tags.length);
        return (r.tags ?? []).includes(tag);
      }
      return true;
    });
  }, [rows, query, intent, tag]);

  const chartVolume = useMemo(
    () => volumeChart.map((b) => ({ label: b.keyword, volume: b.volume })),
    [volumeChart]
  );

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!visibleRows.length) {
      toast("No keywords to export yet.");
      return;
    }
    const header = "keyword,tags,intent,volume,kd,cpc,updated";
    const lines = visibleRows.map((r) =>
      [r.keyword, (r.tags ?? []).join("|"), r.intent, r.volume, r.kd, r.cpc, r.updated]
        .map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`)
        .join(",")
    );
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `saved-keywords-${data?.list?.name || "export"}.csv`;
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
          onSubmit={(e) => { e.preventDefault(); addKeywords(); }}
        >
          <input
            value={listName}
            onChange={(e) => setListName(e.target.value)}
            placeholder="List name"
            className="h-9 px-2 text-[13px] border border-slate-200 bg-white rounded-sm w-[180px]"
          />
          <textarea
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            placeholder="One keyword per line"
            rows={2}
            className="min-w-[220px] flex-1 px-2 py-1 text-[13px] border border-slate-200 bg-white rounded-sm"
          />
          <input
            value={commonTag}
            onChange={(e) => setCommonTag(e.target.value)}
            placeholder="Common tag"
            className="h-9 px-2 text-[12px] border border-slate-200 bg-white rounded-sm w-[120px]"
          />
          <select disabled className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm">
            <option>United States</option>
          </select>
          <button
            type="button"
            onClick={createList}
            disabled={saving || !projectId || !listName.trim()}
            className="inline-flex h-9 items-center gap-1.5 px-3 text-[12px] font-medium text-slate-700 border border-slate-200 bg-white disabled:opacity-60 rounded-sm"
          >
            Create list
          </button>
          <button
            type="submit"
            disabled={saving || !projectId || !draft.trim()}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
            style={{ background: ORANGE }}
          >
            {saving ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Plus className="w-3.5 h-3.5" />}
            Add keywords
          </button>
        </form>

        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <Link href="/seo/keywords" className="hover:text-slate-600">Keyword Research</Link>
            {" › "}
            <span className="text-slate-600">Saved Keywords</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Saved Keywords{data?.list?.name ? `: ${data.list.name}` : ""}
            </h1>
            {limits.plan_label ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {limits.plan_label}
              </span>
            ) : null}
            <span className="text-[11px] text-slate-400">
              {data?.used_today ?? 0}/{limits.adds_per_day ?? 10} adds today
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
            <button
              type="button"
              onClick={refresh}
              disabled={saving || !listId || refreshLocked}
              className="inline-flex h-8 items-center px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white disabled:opacity-50 rounded-sm"
            >
              Update metrics
            </button>
          </div>
          <div className="mt-2 flex flex-wrap items-center gap-3 text-[12px] text-slate-600">
            <span className="inline-flex items-center gap-1.5 border-b-2 px-1" style={{ borderColor: ORANGE }}>
              🇺🇸 US
            </span>
            {listId ? (
              <button type="button" className="text-slate-500 hover:text-slate-800" onClick={() => { setListId(null); load(null); }}>
                All lists
              </button>
            ) : null}
          </div>
        </div>
      </div>

      <div className="px-4 py-4 space-y-4">
        {data?.message ? <p className="text-[12px] text-slate-500">{data.message}</p> : null}

        {!listId ? (
          <div className="bg-white border border-slate-200">
            <div className="px-4 py-3 border-b border-slate-100 flex items-center gap-4">
              <h2 className="text-[15px] font-semibold text-slate-900">Your lists</h2>
              {(["all", "mine", "shared"] as ListTab[]).map((id) => (
                <button
                  key={id}
                  type="button"
                  onClick={() => setHomeTab(id)}
                  className="text-[12px] pb-1 border-b-2"
                  style={{ borderColor: homeTab === id ? ORANGE : "transparent", color: homeTab === id ? "#0f172a" : "#64748b" }}
                >
                  {id === "all" ? "All" : id === "mine" ? "My Own" : "Shared with Me"}
                </button>
              ))}
            </div>
            {homeTab === "shared" ? (
              <p className="px-4 py-8 text-[13px] text-slate-400">Not implemented</p>
            ) : lists.length === 0 ? (
              <p className="px-4 py-8 text-[13px] text-slate-400">No lists yet. Create a list or add keywords.</p>
            ) : (
              <table className="w-full text-[13px]">
                <thead className="text-[11px] uppercase tracking-wide text-slate-500 bg-slate-50">
                  <tr>
                    <th className="text-left px-4 py-2 font-medium">List</th>
                    <th className="text-right px-4 py-2 font-medium">Keywords</th>
                  </tr>
                </thead>
                <tbody>
                  {lists.map((list) => (
                    <tr key={list.id} className="border-t border-slate-100">
                      <td className="px-4 py-2">
                        <button type="button" className="font-medium text-slate-800 hover:underline" onClick={() => openList(list.id)}>
                          {list.name}
                        </button>
                      </td>
                      <td className="px-4 py-2 text-right tabular-nums">{list.keyword_count ?? 0}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        ) : (
          <>
            <div className="grid md:grid-cols-3 gap-4">
              <Box title="Keywords">
                <p className="text-[22px] font-semibold tabular-nums">{reports.keyword_count ?? 0}</p>
              </Box>
              <Box title="Total volume">
                <p className="text-[22px] font-semibold tabular-nums">{reports.total_volume ? fmtNum(reports.total_volume) : "—"}</p>
              </Box>
              <Box title="Average KD">
                <p className="text-[22px] font-semibold tabular-nums">{reports.average_kd ?? "—"}</p>
              </Box>
            </div>

            <div className="bg-white border border-slate-200 p-4">
              <h2 className="text-[15px] font-semibold text-slate-900 mb-3">Volume Overview</h2>
              {chartVolume.length ? (
                <div className="h-48">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={chartVolume}>
                      <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                      <XAxis dataKey="label" tick={{ fontSize: 11 }} interval={0} />
                      <YAxis tick={{ fontSize: 11 }} />
                      <Tooltip />
                      <Bar dataKey="volume" fill="#3d7eff" />
                    </BarChart>
                  </ResponsiveContainer>
                </div>
              ) : (
                <p className="text-[13px] text-slate-400">No volume to chart yet.</p>
              )}
            </div>

            <div className="bg-white border border-slate-200">
              <div className="px-4 py-3 border-b border-slate-100 flex flex-wrap items-center gap-2">
                <input
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Find a keyword"
                  className="h-8 px-2 text-[12px] border border-slate-200 rounded-sm w-44"
                />
                <select value={intent} onChange={(e) => setIntent(e.target.value)} className="h-8 px-2 text-[12px] border border-slate-200 rounded-sm">
                  <option value="all">All intents</option>
                  <option value="informational">Informational</option>
                  <option value="navigational">Navigational</option>
                  <option value="commercial">Commercial</option>
                  <option value="transactional">Transactional</option>
                </select>
                <select value={tag} onChange={(e) => setTag(e.target.value)} className="h-8 px-2 text-[12px] border border-slate-200 rounded-sm">
                  <option value="all">All tags</option>
                  <option value="none">No tags</option>
                  {allTags.map((t) => (
                    <option key={t} value={t}>{t}</option>
                  ))}
                </select>
              </div>
              <div className="overflow-x-auto">
                <table className="w-full text-[13px]">
                  <thead className="text-[11px] uppercase tracking-wide text-slate-500 bg-slate-50">
                    <tr>
                      <th className="text-left px-3 py-2 font-medium">Keyword</th>
                      <th className="text-right px-2 py-2 font-medium">Volume</th>
                      <th className="text-right px-2 py-2 font-medium">KD %</th>
                      <th className="text-left px-2 py-2 font-medium">Intent</th>
                      <th className="text-left px-2 py-2 font-medium">SF</th>
                      <th className="text-right px-2 py-2 font-medium">CPC</th>
                      <th className="text-left px-2 py-2 font-medium">Volume Trend</th>
                      <th className="text-left px-2 py-2 font-medium">Top Competitors</th>
                      <th className="text-left px-3 py-2 font-medium">Updated</th>
                    </tr>
                  </thead>
                  <tbody>
                    {visibleRows.length === 0 ? (
                      <tr>
                        <td colSpan={9} className="px-3 py-8 text-slate-400">No keywords match these filters.</td>
                      </tr>
                    ) : (
                      visibleRows.map((r) => (
                        <tr key={r.keyword} className="border-t border-slate-100">
                          <td className="px-3 py-2">
                            <div className="font-medium">{r.keyword}</div>
                            {r.tags?.length ? (
                              <div className="mt-1 flex flex-wrap gap-1">
                                {r.tags.map((t) => (
                                  <span key={t} className="h-5 px-1.5 inline-flex items-center text-[10px] bg-slate-100 text-slate-600">{t}</span>
                                ))}
                              </div>
                            ) : null}
                          </td>
                          <td className="px-2 py-2 text-right tabular-nums">{r.found && r.volume ? fmtNum(r.volume) : "—"}</td>
                          <td className="px-2 py-2 text-right tabular-nums">{r.found && r.kd ? r.kd : "—"}</td>
                          <td className="px-2 py-2 capitalize text-slate-500">{r.intent || "—"}</td>
                          <td className="px-2 py-2 text-slate-500">{r.serp_features?.length ? r.serp_features.length : "—"}</td>
                          <td className="px-2 py-2 text-right tabular-nums">{r.found && r.cpc ? `$${Number(r.cpc).toFixed(2)}` : "—"}</td>
                          <td className="px-2 py-2"><TrendSpark points={r.trend ?? []} /></td>
                          <td className="px-2 py-2 text-slate-400">Not implemented</td>
                          <td className="px-3 py-2 text-slate-500">{r.updated || "—"}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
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
          <Box title="Top Competitors">
            <p className="text-[13px] text-slate-400">Not implemented</p>
            <p className="text-[11px] text-slate-400 mt-1">Needs a live SERP pull for ranking domains.</p>
          </Box>
          <Box title="Send to Position Tracking">
            <Link href="/seo/position-tracking" className="text-[13px] font-medium" style={{ color: ORANGE }}>
              Open Position Tracking
            </Link>
            <p className="text-[11px] text-slate-400 mt-1">We do not add these keywords to a campaign.</p>
          </Box>
          <Box title="Topics">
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
