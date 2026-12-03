"use client";

import { useState } from "react";
import { Loader2 } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, CellView, ContentCrumb, ContentFaq, ORANGE, PAGE_BG } from "./content-shared";

const FAQS = [
  { q: "What is Content Optimizer?", a: "Semrush scores pasted or URL content for SEO and AI search. We count words, Flesch readability, and keyword hits in pasted text. Content Score stays Not implemented." },
  { q: "Can I paste a URL?", a: "URL import stays Not implemented. Paste the article." },
];

export function ContentOptimizerPanel({ projectId }: { projectId?: number }) {
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [keywords, setKeywords] = useState("");
  const [data, setData] = useState<any>(null);
  const [running, setRunning] = useState(false);

  const run = async () => {
    if (!projectId) return;
    setRunning(true);
    try {
      const res = await dashboardApi.postContentOptimizer({
        project_id: projectId,
        title: title.trim(),
        body,
        keywords: keywords.split(",").map((s) => s.trim()).filter(Boolean),
      });
      setData(res.data.data);
    } catch (err: any) {
      toast(err?.response?.data?.error || "Optimizer failed", "error");
    } finally {
      setRunning(false);
    }
  };

  const reports = data?.reports || {};

  return (
    <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="max-w-5xl mx-auto px-6 py-6 space-y-4">
        <ContentCrumb current="Content Optimizer" />
        <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">Content Optimizer</h1>
        <p className="text-[13px] text-slate-500">{data?.honesty || reports.honesty}</p>
        <div className="bg-white border border-slate-200 p-4 space-y-3">
          <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Title" className="h-9 px-3 text-[13px] border border-slate-200 rounded-sm w-full" />
          <input value={keywords} onChange={(e) => setKeywords(e.target.value)} placeholder="Target keywords, comma separated" className="h-9 px-3 text-[13px] border border-slate-200 rounded-sm w-full" />
          <textarea value={body} onChange={(e) => setBody(e.target.value)} rows={10} placeholder="Paste article text" className="w-full px-3 py-2 text-[13px] border border-slate-200 rounded-sm" />
          <button type="button" onClick={run} disabled={running || !projectId} className="h-9 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm" style={{ background: ORANGE }}>
            {running ? <Loader2 className="w-3.5 h-3.5 animate-spin inline" /> : "Check content"}
          </button>
        </div>
        <div className="grid sm:grid-cols-3 gap-3">
          <Box title="Content Score"><CellView cell={reports.content_score} /></Box>
          <Box title="Word count"><CellView cell={reports.word_count} /></Box>
          <Box title="Readability"><CellView cell={reports.readability} /></Box>
        </div>
        <Box title="AI SEO">
          {(reports.ai_seo || []).length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
            <ul className="text-[13px] space-y-1">
              {reports.ai_seo.map((c: any) => (
                <li key={c.key}>{c.label}: <span className="text-slate-400">{c.status === "not_implemented" ? "Not implemented" : c.detail || "—"}</span></li>
              ))}
            </ul>
          )}
        </Box>
        <Box title="SEO checks">
          {(reports.seo || []).length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
            <ul className="text-[13px] space-y-1">
              {reports.seo.map((c: any, i: number) => <li key={i}>{c.detail}</li>)}
            </ul>
          )}
        </Box>
        <ContentFaq items={FAQS} />
      </div>
    </div>
  );
}
