"use client";

import { useEffect, useState, type ReactNode } from "react";
import Link from "next/link";
import { ChevronDown, Download, HelpCircle, Loader2 } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type Rival = {
  position: number;
  title: string;
  url: string;
  domain: string;
  word_count: number;
  readability?: number | null;
  has_video: boolean;
  h1?: string;
  fetched: boolean;
  keyword_hits: number;
};
type Related = { keyword: string; volume: number; kd: number };

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v) || v === 0) return "—";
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

const FAQS = [
  { q: "What is SEO Content Template?", a: "It reads the Google organic top 10 for your first target keyword (United States) and Labs related keywords, then recommends length, readability, title, H1, and body use. It is not Topic Research and not the $60 Content Toolkit." },
  { q: "Which keywords are analyzed?", a: "The SERP pull is for the first keyword only. Extra keywords are Labs related/overview targets and count as SEO Ideas units (one unit each)." },
  { q: "Where do word count and Flesch come from?", a: "Only from rival pages we actually fetched. Unfetched rivals stay —." },
  { q: "Why are referring domains Not implemented?", a: "Backlink-domains-to-acquire needs a per-URL backlink pull we do not run here." },
  { q: "What is the Export file?", a: "HTML saved with a .doc extension so Word can open it. It is not a Microsoft Word binary." },
  { q: "What is Real-time Content Check?", a: "It opens SEO Writing Assistant with this brief. Google Docs, WordPress, and MS Word add-ons stay Not implemented." },
  { q: "How many templates do I get?", a: "Free and SEO get 1 lifetime template. Pro+ and Advanced are unlimited. Monthly SEO Ideas units: Free 10, SEO 500, Pro+ 800, Advanced 2,000." },
];

export function ContentTemplatePanel({
  projectId,
}: {
  projectId?: number;
  defaultDomain?: string;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [keywords, setKeywords] = useState("");
  const [device, setDevice] = useState("desktop");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  useEffect(() => {
    try {
      const q = new URLSearchParams(window.location.search).get("keyword");
      if (q) setKeywords(q);
    } catch {}
  }, []);

  const load = async () => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getContentTemplate(projectId, keywords.trim(), { device });
      setData(res.data?.data ?? res.data);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const runCreate = async () => {
    if (!projectId) return;
    setSearching(true);
    try {
      const res = await dashboardApi.getContentTemplate(projectId, keywords.trim(), { device, fetch: true });
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Create failed.");
    } finally {
      setSearching(false);
    }
  };

  const save = async () => {
    if (!projectId) return;
    try {
      const res = await dashboardApi.saveContentTemplate({ project_id: projectId, keywords: keywords.trim(), device });
      toast(res.data?.data?.message || "Template saved.");
      const next = await dashboardApi.getContentTemplate(projectId, keywords.trim(), { device });
      setData(next.data?.data ?? next.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Save failed.");
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const honesty = reports.honesty || data?.message || "";
  const rivals: Rival[] = reports.rivals ?? [];
  const related: Related[] = reports.related_keywords ?? [];
  const primary = Array.isArray(data?.keywords) ? data.keywords[0] : keywords.split(",")[0]?.trim();

  const exportDoc = () => {
    if (!limits.export_doc) {
      toast("Export is not included on Free.");
      return;
    }
    const html = `<!DOCTYPE html><html><head><meta charset="utf-8"><title>SEO Content Template</title></head><body>
      <h1>SEO Content Template${primary ? `: ${primary}` : ""}</h1>
      <p>HTML saved with a .doc extension. This is not a Microsoft Word binary.</p>
      <h2>Title</h2><p>${reports.title_advice || "—"}</p>
      <h2>H1</h2><p>${reports.h1_advice || "—"}</p>
      <h2>Body</h2><p>${reports.body_advice || "—"}</p>
      <h2>Related keywords</h2><ul>${related.map((r) => `<li>${r.keyword}</li>`).join("")}</ul>
    </body></html>`;
    const blob = new Blob([html], { type: "application/msword" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `seo-content-template-${primary || "export"}.doc`;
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
          className="flex flex-wrap items-start gap-2 px-4 py-2.5 border-b border-slate-100"
          onSubmit={(e) => { e.preventDefault(); runCreate(); }}
        >
          <textarea
            value={keywords}
            onChange={(e) => setKeywords(e.target.value)}
            placeholder="Target keywords, one per line or comma-separated"
            className="flex-1 min-w-[280px] max-w-xl h-20 px-3 py-2 text-[13px] border border-slate-200 bg-white rounded-sm"
          />
          <select
            value={device}
            onChange={(e) => setDevice(e.target.value)}
            className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm"
          >
            <option value="desktop">Desktop</option>
            <option value="mobile">Mobile</option>
          </select>
          <select disabled className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm">
            <option>United States</option>
          </select>
          <button
            type="submit"
            disabled={searching || !projectId}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
            style={{ background: ORANGE }}
          >
            {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : null}
            Create
          </button>
        </form>

        <div className="px-4 pt-3 pb-3">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}Content Ideas{" › "}
            <span className="text-slate-600">SEO Content Template</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">SEO Content Template</h1>
            {limits.plan_label ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {limits.plan_label}
              </span>
            ) : null}
            <span className="text-[11px] text-slate-400">
              {limits.unlimited ? "Unlimited templates" : `${data?.used_templates ?? 0}/${limits.templates_lifetime ?? 1} lifetime`}
              {" · "}
              {data?.used_units ?? 0}/{limits.seo_ideas_per_month ?? 10} SEO Ideas units this month
            </span>
            <button
              type="button"
              onClick={exportDoc}
              disabled={!limits.export_doc}
              className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white disabled:opacity-50 rounded-sm"
            >
              <Download className="w-3.5 h-3.5" /> Export
            </button>
          </div>
        </div>
      </div>

      <div className="px-4 py-4 space-y-4">
        {data?.configured === false ? <p className="text-[13px] text-slate-600">{data.message}</p> : null}

        <div className="grid grid-cols-2 md:grid-cols-4 bg-white border border-slate-200">
          {[
            { label: "Recommended length", cell: reports.recommended_length as Cell | undefined },
            { label: "Readability", cell: reports.readability as Cell | undefined },
            { label: "Video usage", cell: reports.video_usage as Cell | undefined },
            { label: "Referring domains", cell: reports.backlink_domains as Cell | undefined },
          ].map((m, i) => (
            <div key={m.label} className={`px-3 py-3 min-h-[72px] ${i ? "border-l border-slate-200" : ""}`}>
              <p className="text-[11px] text-slate-500">{m.label}</p>
              <p className="mt-0.5 text-[18px] font-semibold text-slate-900 leading-tight"><CellView cell={m.cell} /></p>
            </div>
          ))}
        </div>

        <div className="grid lg:grid-cols-[minmax(0,1fr)_280px] gap-4">
          <div className="bg-white border border-slate-200 overflow-x-auto">
            <div className="px-3 py-2.5 border-b border-slate-100">
              <h2 className="text-[13px] font-semibold text-slate-800">Rivals (Google top 10)</h2>
            </div>
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-left text-[11px] uppercase tracking-wide text-slate-500 border-b border-slate-200">
                  <th className="px-3 py-2">#</th>
                  <th className="px-3 py-2">Title</th>
                  <th className="px-3 py-2">Words</th>
                  <th className="px-3 py-2">Flesch</th>
                  <th className="px-3 py-2">Video</th>
                </tr>
              </thead>
              <tbody>
                {rivals.length === 0 ? (
                  <tr><td className="px-3 py-4 text-slate-400" colSpan={5}>—</td></tr>
                ) : rivals.map((r) => (
                  <tr key={r.url || r.position} className="border-t border-slate-100">
                    <td className="px-3 py-2 tabular-nums">{r.position || "—"}</td>
                    <td className="px-3 py-2">
                      <p className="truncate max-w-md">{r.title || "—"}</p>
                      <p className="text-[11px] text-slate-400 truncate">{r.domain || r.url}</p>
                    </td>
                    <td className="px-3 py-2 tabular-nums">{r.fetched && r.word_count ? r.word_count : "—"}</td>
                    <td className="px-3 py-2 tabular-nums">{r.fetched && r.readability != null ? r.readability : "—"}</td>
                    <td className="px-3 py-2">{r.has_video ? "Yes" : "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="space-y-4">
            <Box title="Title">
              <p className="text-[13px] text-slate-700">{reports.title_advice || "—"}</p>
            </Box>
            <Box title="H1">
              <p className="text-[13px] text-slate-700">{reports.h1_advice || "—"}</p>
            </Box>
            <Box title="Body">
              <p className="text-[13px] text-slate-700">{reports.body_advice || "—"}</p>
            </Box>
          </div>
        </div>

        <div className="bg-white border border-slate-200 p-4">
          <h2 className="text-[15px] font-semibold text-slate-900">Related keywords</h2>
          {related.length === 0 ? (
            <p className="text-[13px] text-slate-400 mt-2">—</p>
          ) : (
            <ul className="mt-2 grid sm:grid-cols-2 md:grid-cols-3 gap-x-4 gap-y-1">
              {related.map((r) => (
                <li key={r.keyword} className="text-[13px] text-slate-800 flex justify-between gap-2">
                  <span>{r.keyword}</span>
                  <span className="text-slate-400 tabular-nums">{r.volume ? fmtNum(r.volume) : "—"}</span>
                </li>
              ))}
            </ul>
          )}
        </div>

        <div className="flex flex-wrap gap-2">
          <button type="button" onClick={save} className="h-9 px-3 text-[12px] font-medium border border-slate-200 bg-white rounded-sm">
            Save template
          </button>
          <Link
            href={`/seo/seo-writing-assistant?keywords=${encodeURIComponent(keywords.trim())}`}
            className="inline-flex h-9 items-center px-3 text-[12px] font-semibold text-white rounded-sm"
            style={{ background: ORANGE }}
          >
            Real-time Content Check
          </Link>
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
                {openFaq === i ? <p className="px-4 pb-3 text-[13px] text-slate-600">{item.a}</p> : null}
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
