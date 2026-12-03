"use client";

import { useEffect, useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { Download, Loader2, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { FaqBlock } from "./topic-research";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };

const FAQS = [
  { q: "What is Prompt Research?", a: "Semrush Prompt Research finds prompts, topic volume, and brands mentioned in AI answers. We query DataForSEO AI keyword volume and LLM Mentions for the seed, plus Labs related keywords." },
  { q: "What is Topic Volume?", a: "DataForSEO AI search volume for this seed in the United States. It is PAA-derived, not Semrush Topic Volume." },
  { q: "Why is Topic Difficulty Not implemented?", a: "Semrush Topic Difficulty is a 0–100% score from their prompt index. DataForSEO has no matching feed, so we do not invent a number." },
  { q: "What are Brands mentioned?", a: "Brand entities and co-mentioned domains from DataForSEO LLM Mentions for this keyword (Google AI Overviews and ChatGPT)." },
  { q: "Are related rows AI prompts?", a: "No. Related rows are Labs Google keywords for the seed. Semrush AI Topic Volume stays unlabeled as Labs." },
  { q: "Does opening this page spend credits?", a: "No. GET is cache-only. Search uses one daily request and vendor credits. Results cache 24 hours." },
  { q: "Can I export?", a: "Export CSV is off on Free. SEO and above can download the visible related rows." },
];

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(1);
}

function CellView({ cell }: { cell?: Cell }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400" title={cell.hint}>{cell.label || "Not implemented"}</span>;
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

function monthLabel(year: number, month: number) {
  return `${year}-${String(month).padStart(2, "0")}`;
}

export function PromptResearchPanel({
  projectId,
}: {
  projectId?: number;
  defaultDomain?: string;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [keyword, setKeyword] = useState("");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const load = async () => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getPromptResearch(projectId, keyword.trim(), {});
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
      const res = await dashboardApi.getPromptResearch(projectId, keyword.trim(), opts);
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Search failed.");
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const honesty = reports.honesty || data?.message || "";
  const topics: any[] = Array.isArray(reports.topics) ? reports.topics : [];
  const brands: any[] = Array.isArray(reports.brands) ? reports.brands : [];
  const sources: any[] = Array.isArray(reports.sources) ? reports.sources : [];
  const trend: { year: number; month: number; volume: number }[] = reports.trend ?? [];
  const chartData = useMemo(
    () => trend.map((p) => ({ label: monthLabel(p.year, p.month), volume: p.volume })),
    [trend]
  );

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!topics.length) {
      toast("Nothing to export yet.");
      return;
    }
    const header = "keyword,volume,kd,source";
    const lines: unknown[][] = topics.map((r: any) => [r.keyword, r.volume, r.kd, r.source]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `prompt-research-${data?.keyword || "export"}.csv`;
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
              placeholder="Enter a prompt or topic"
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
            Search
          </button>
        </form>
        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <Link href="/seo/ai-visibility" className="hover:text-slate-600">AI Visibility</Link>
            {" › "}
            <span className="text-slate-600">Prompt Research</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Prompt Research{data?.keyword ? `: ${data.keyword}` : ""}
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
            <span>English · Google AI Overviews + ChatGPT</span>
            <span className="text-slate-400">Up to {limits.results_per_report ?? 10} rows</span>
          </div>
        </div>
      </div>

      <div className="p-4 space-y-4">
        {data?.message ? <p className="text-[12px] text-slate-500">{data.message}</p> : null}
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
          <Box title="Topic Volume"><div className="text-[22px] font-semibold"><CellView cell={reports.topic_volume} /></div></Box>
          <Box title="Topic Difficulty"><div className="text-[22px] font-semibold"><CellView cell={reports.topic_difficulty} /></div></Box>
          <Box title="Brands mentioned"><div className="text-[22px] font-semibold"><CellView cell={reports.brands_mentioned} /></div></Box>
          <Box title="Intent"><div className="text-[22px] font-semibold"><CellView cell={reports.intent} /></div></Box>
        </div>

        <Box title="AI search volume trend">
          {chartData.length === 0 ? (
            <p className="text-[13px] text-slate-400">—</p>
          ) : (
            <div className="h-40">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={chartData}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                  <XAxis dataKey="label" tick={{ fontSize: 11 }} />
                  <YAxis tick={{ fontSize: 11 }} />
                  <Tooltip />
                  <Bar dataKey="volume" fill={ORANGE} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </Box>

        <Box title="Related topics (Labs Google volume)">
          {topics.length === 0 ? (
            <p className="text-[13px] text-slate-400">—</p>
          ) : (
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-left text-[11px] uppercase text-slate-500 border-b border-slate-100">
                  <th className="py-2 font-semibold">Keyword</th>
                  <th className="py-2 font-semibold text-right">Volume</th>
                  <th className="py-2 font-semibold text-right">KD</th>
                  <th className="py-2 font-semibold">Source</th>
                </tr>
              </thead>
              <tbody>
                {topics.map((row) => (
                  <tr key={row.keyword} className="border-b border-slate-50">
                    <td className="py-2 font-medium">{row.keyword}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(row.volume)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(row.kd)}</td>
                    <td className="py-2 text-slate-500">{row.source}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </Box>

        <div className="grid lg:grid-cols-2 gap-3">
          <Box title="Brands in AI answers">
            {brands.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
              <table className="w-full text-[13px]">
                <thead>
                  <tr className="text-left text-[11px] uppercase text-slate-500 border-b border-slate-100">
                    <th className="py-2 font-semibold">Brand</th>
                    <th className="py-2 font-semibold text-right">Mentions</th>
                  </tr>
                </thead>
                <tbody>
                  {brands.map((row) => (
                    <tr key={row.domain} className="border-b border-slate-50">
                      <td className="py-2">{row.domain}</td>
                      <td className="py-2 text-right tabular-nums">{fmtNum(row.mentions)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </Box>
          <Box title="Mentioned domains">
            {sources.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
              <table className="w-full text-[13px]">
                <thead>
                  <tr className="text-left text-[11px] uppercase text-slate-500 border-b border-slate-100">
                    <th className="py-2 font-semibold">Domain</th>
                    <th className="py-2 font-semibold text-right">Mentions</th>
                  </tr>
                </thead>
                <tbody>
                  {sources.map((row) => (
                    <tr key={row.domain} className="border-b border-slate-50">
                      <td className="py-2">{row.domain}</td>
                      <td className="py-2 text-right tabular-nums">{fmtNum(row.mentions)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </Box>
        </div>

        {honesty ? <p className="text-[11px] text-slate-400">{honesty}</p> : null}
        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
      </div>
    </div>
  );
}
