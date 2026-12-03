"use client";

import { useEffect, useState, type ReactNode } from "react";
import Link from "next/link";
import { Download, Loader2, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { FaqBlock } from "./topic-research";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type TabId = "performance" | "perception" | "narrative" | "questions";

const TABS: { id: TabId; label: string; href: string }[] = [
  { id: "performance", label: "Brand Performance", href: "/seo/brand-performance" },
  { id: "perception", label: "Perception", href: "/seo/perception" },
  { id: "narrative", label: "Narrative Drivers", href: "/seo/narrative-drivers" },
  { id: "questions", label: "Questions", href: "/seo/questions" },
];

const FAQS = [
  { q: "What is Brand Performance?", a: "Semrush Brand Performance tracks mentions, share of voice, and sentiment in AI answers. We reuse DataForSEO LLM Mentions (Google AI Overviews and ChatGPT) for mention and citation counts." },
  { q: "Why is Share of Voice Not implemented?", a: "Semrush SOV needs their Brand Performance database. DataForSEO has no SOV feed, so we do not invent a percent." },
  { q: "What is Perception?", a: "Semrush Perception is weekly sentiment on synthetic prompts. That feed is not connected." },
  { q: "What are Narrative Drivers?", a: "We list co-cited source domains from the citations lookup. That is not Semrush’s narrative taxonomy." },
  { q: "What is Questions?", a: "Semrush Questions needs prompt-level Brand Performance data. That report stays Not implemented." },
  { q: "Does this spend extra vendor credits?", a: "Look up reuses the AI Visibility 24h cache when it is warm. A Search still counts one Brand Performance daily request." },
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

export function BrandPerformancePanel({
  projectId,
  defaultDomain,
  defaultTab = "performance",
}: {
  projectId?: number;
  defaultDomain?: string;
  defaultTab?: TabId;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [domain, setDomain] = useState(defaultDomain || "");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [tab, setTab] = useState<TabId>(defaultTab);
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  useEffect(() => {
    if (defaultDomain && !domain) setDomain(defaultDomain);
  }, [defaultDomain, domain]);

  useEffect(() => { setTab(defaultTab); }, [defaultTab]);

  const load = async () => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getBrandPerformance(projectId, domain.trim() || defaultDomain, {});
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
      const res = await dashboardApi.getBrandPerformance(projectId, domain.trim() || defaultDomain, opts);
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Look up failed.");
    } finally {
      setSearching(false);
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const honesty = reports.honesty || data?.message || "";
  const sources: any[] = Array.isArray(reports.cited_sources) ? reports.cited_sources : [];
  const host = data?.domain || domain || "—";

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!sources.length) {
      toast("Nothing to export yet.");
      return;
    }
    const header = "domain,mentions,ai_search_volume";
    const lines: unknown[][] = sources.map((r: any) => [r.domain, r.mentions, r.ai_search_volume]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `brand-performance-${host || "export"}.csv`;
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
              value={domain}
              onChange={(e) => setDomain(e.target.value)}
              placeholder="Enter a domain"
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
            Look up
          </button>
        </form>
        <div className="px-4 pt-3 pb-0">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <Link href="/seo/ai-visibility" className="hover:text-slate-600">AI Visibility</Link>
            {" › "}
            <span className="text-slate-600">{TABS.find((t) => t.id === tab)?.label}</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              {TABS.find((t) => t.id === tab)?.label}{host && host !== "—" ? `: ${host}` : ""}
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
          <div className="mt-3 flex gap-4 text-[13px]">
            {TABS.map((t) => (
              <Link
                key={t.id}
                href={t.href}
                onClick={() => setTab(t.id)}
                className="pb-2 border-b-2"
                style={{ borderColor: tab === t.id ? ORANGE : "transparent", color: tab === t.id ? "#0f172a" : "#64748b" }}
              >
                {t.label}
              </Link>
            ))}
          </div>
        </div>
      </div>

      <div className="p-4 space-y-4">
        {data?.message ? <p className="text-[12px] text-slate-500">{data.message}</p> : null}

        {tab === "performance" && (
          <>
            <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
              <Box title="Mentions"><div className="text-[22px] font-semibold"><CellView cell={reports.mentions} /></div></Box>
              <Box title="Citations"><div className="text-[22px] font-semibold"><CellView cell={reports.citations} /></div></Box>
              <Box title="Share of Voice"><div className="text-[22px] font-semibold"><CellView cell={reports.share_of_voice} /></div></Box>
              <Box title="Sentiment"><div className="text-[22px] font-semibold"><CellView cell={reports.sentiment} /></div></Box>
            </div>
            <Box title="Cited sources">
              {sources.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
                <table className="w-full text-[13px]">
                  <thead>
                    <tr className="text-left text-[11px] uppercase text-slate-500 border-b border-slate-100">
                      <th className="py-2 font-semibold">Domain</th>
                      <th className="py-2 font-semibold text-right">Mentions</th>
                      <th className="py-2 font-semibold text-right">AI volume</th>
                    </tr>
                  </thead>
                  <tbody>
                    {sources.map((row) => (
                      <tr key={row.domain} className="border-b border-slate-50">
                        <td className="py-2">{row.domain}</td>
                        <td className="py-2 text-right tabular-nums">{fmtNum(row.mentions)}</td>
                        <td className="py-2 text-right tabular-nums">{fmtNum(row.ai_search_volume)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </Box>
          </>
        )}

        {tab === "perception" && (
          <Box title="Perception">
            <p className="text-[22px] font-semibold"><CellView cell={reports.perception} /></p>
            <p className="text-[12px] text-slate-500 mt-2">{reports.perception?.hint}</p>
          </Box>
        )}

        {tab === "narrative" && (
          <Box title="Narrative Drivers">
            <p className="text-[12px] text-slate-500 mb-3">Co-cited source domains from the citations lookup. Semrush narrative taxonomy is not connected.</p>
            {sources.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
              <table className="w-full text-[13px]">
                <thead>
                  <tr className="text-left text-[11px] uppercase text-slate-500 border-b border-slate-100">
                    <th className="py-2 font-semibold">Source</th>
                    <th className="py-2 font-semibold text-right">Citations</th>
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
        )}

        {tab === "questions" && (
          <Box title="Questions">
            <p className="text-[22px] font-semibold"><CellView cell={reports.questions} /></p>
            <p className="text-[12px] text-slate-500 mt-2">{reports.questions?.hint}</p>
          </Box>
        )}

        {honesty ? <p className="text-[11px] text-slate-400">{honesty}</p> : null}
        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
      </div>
    </div>
  );
}
