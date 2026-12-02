"use client";

import { useEffect, useState, type ReactNode } from "react";
import Link from "next/link";
import { Download, Loader2, Monitor } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { FaqBlock } from "./topic-research";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type TabId = "overview" | "personal" | "deviations" | "winners";

const TABS: { id: TabId; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "personal", label: "Personal Score" },
  { id: "deviations", label: "Deviations" },
  { id: "winners", label: "Winners & Losers" },
];

const FAQS = [
  { q: "What is Sensor?", a: "Semrush Sensor is a 0–10 SERP volatility score on their fixed keyword sample. We do not have that feed, so the market score stays Not implemented." },
  { q: "What is Personal Score?", a: "Semrush Personal Score tracks your Position Tracking keywords. We show ranks from this project’s latest Position Tracking snapshot and do not invent a 0–10 score." },
  { q: "Why is the market score Not implemented?", a: "DataForSEO has no Sensor. Historical SERPs per keyword would be expensive and still would not be Semrush’s sample, so we do not invent a number." },
  { q: "Which countries are included?", a: "This replica is United States only. Other Sensor databases stay Not implemented." },
  { q: "What are Deviations and Winners & Losers?", a: "Those Semrush market reports need their sample and history. Campaign history is not archived yet, so those tabs stay Not implemented." },
  { q: "Does opening this page spend DataForSEO credits?", a: "No. Sensor reads your Position Tracking snapshot. Refresh ranks on Position Tracking if the table is empty." },
  { q: "Can I export?", a: "Export CSV is off on Free. SEO and above can download the Personal Score keyword table." },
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

export function SensorPanel({
  projectId,
}: {
  projectId?: number;
  defaultDomain?: string;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState<TabId>("overview");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const load = async () => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getSensor(projectId);
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const personal = reports.personal ?? {};
  const keywords: any[] = Array.isArray(personal.keywords) ? personal.keywords : [];
  const buckets = personal.buckets ?? {};
  const host = data?.domain || "—";
  const honesty = reports.honesty || data?.message || "";

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!keywords.length) {
      toast("Nothing to export yet.");
      return;
    }
    const header = "keyword,position,url,serp_features";
    const lines: unknown[][] = keywords.map((r: any) => [r.keyword, r.position, r.url, (r.serp_features || []).join("|")]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `sensor-personal-${host || "export"}.csv`;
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
        <div className="px-4 pt-3 pb-2">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}
            <span className="text-slate-600">Extras</span>
            {" › "}
            <span className="text-slate-600">Sensor</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">Sensor</h1>
            {limits.plan_label ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {limits.plan_label}
              </span>
            ) : null}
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
            <span className="text-slate-400" title="Other Sensor databases are Not implemented.">🇬🇧 UK</span>
            <span className="text-slate-400">🇩🇪 DE</span>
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
        {data?.message ? <p className="text-[13px] text-slate-600">{data.message}</p> : null}

        {tab === "overview" && (
          <>
            <div className="grid grid-cols-2 md:grid-cols-4 bg-white border border-slate-200">
              {[
                { label: "Market score", cell: reports.market_score },
                { label: "Categories", cell: reports.categories },
                { label: "Other countries", cell: reports.other_countries },
                { label: "30-day graph", cell: reports.market_graph },
              ].map((m, i) => (
                <div key={m.label} className={`px-4 py-3 min-h-[96px] ${i ? "border-l border-slate-200" : ""}`}>
                  <p className="text-[12px] text-slate-500">{m.label}</p>
                  <p className="mt-0.5 text-[22px] font-semibold text-slate-900 leading-tight"><CellView cell={m.cell} /></p>
                </div>
              ))}
            </div>
            <Box title="What this is">
              <p className="text-[13px] text-slate-600">{honesty}</p>
              <p className="text-[13px] text-slate-500 mt-2">
                Track keywords in <Link href="/seo/position-tracking" className="font-medium" style={{ color: ORANGE }}>Position Tracking</Link>, then return here for the Personal Score analog.
              </p>
            </Box>
          </>
        )}

        {tab === "personal" && (
          <>
            <div className="grid grid-cols-2 md:grid-cols-5 bg-white border border-slate-200">
              {[
                { label: "Personal Score", cell: personal.score },
                { label: "Tracked", cell: personal.tracked },
                { label: "Ranked", cell: personal.ranked },
                { label: "Avg. position", cell: personal.avg_position },
                { label: "Visibility", cell: personal.visibility },
              ].map((m, i) => (
                <div key={m.label} className={`px-4 py-3 min-h-[96px] ${i ? "border-l border-slate-200" : ""}`}>
                  <p className="text-[12px] text-slate-500">{m.label}</p>
                  <p className="mt-0.5 text-[22px] font-semibold text-slate-900 leading-tight"><CellView cell={m.cell} /></p>
                </div>
              ))}
            </div>
            <div className="grid md:grid-cols-4 gap-4">
              <Box title="Top 3"><p className="text-[22px] font-semibold tabular-nums">{buckets.top3 ?? "—"}</p></Box>
              <Box title="Top 10"><p className="text-[22px] font-semibold tabular-nums">{buckets.top10 ?? "—"}</p></Box>
              <Box title="Top 30"><p className="text-[22px] font-semibold tabular-nums">{buckets.top30 ?? "—"}</p></Box>
              <Box title="Beyond 30"><p className="text-[22px] font-semibold tabular-nums">{buckets.beyond ?? "—"}</p></Box>
            </div>
            <div className="bg-white border border-slate-200">
              <div className="px-4 py-3 border-b border-slate-100">
                <h2 className="text-[15px] font-semibold text-slate-900">Tracked keywords</h2>
                <p className="text-[12px] text-slate-400">Latest Position Tracking snapshot. Change vs yesterday stays —.</p>
              </div>
              <table className="w-full text-[13px]">
                <thead>
                  <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                    <th className="text-left px-4 py-2">Keyword</th>
                    <th className="text-right py-2">Position</th>
                    <th className="text-right py-2">Change</th>
                    <th className="text-left px-4 py-2">URL</th>
                  </tr>
                </thead>
                <tbody>
                  {keywords.length === 0 ? (
                    <tr><td colSpan={4} className="px-4 py-6 text-slate-400">{data?.message || "—"}</td></tr>
                  ) : keywords.map((r: any) => (
                    <tr key={r.keyword} className="border-t border-slate-100">
                      <td className="px-4 py-2">{r.keyword || "—"}</td>
                      <td className="py-2 text-right tabular-nums">{r.position > 0 ? r.position : "—"}</td>
                      <td className="py-2 text-right"><CellView cell={r.change} /></td>
                      <td className="px-4 py-2 truncate max-w-[280px]">{r.url || "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}

        {tab === "deviations" && (
          <Box title="Deviations">
            <p className="text-[22px] font-semibold"><CellView cell={reports.deviations} /></p>
            <p className="text-[13px] text-slate-500 mt-2">{reports.deviations?.hint}</p>
          </Box>
        )}

        {tab === "winners" && (
          <Box title="Winners & Losers">
            <p className="text-[22px] font-semibold"><CellView cell={reports.winners_losers} /></p>
            <p className="text-[13px] text-slate-500 mt-2">{reports.winners_losers?.hint}</p>
          </Box>
        )}

        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
      </div>
    </div>
  );
}
