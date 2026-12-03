"use client";

import { useEffect, useState } from "react";
import { Loader2, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, CellView, ContentCrumb, ContentFaq, ORANGE, PAGE_BG } from "./content-shared";

const FAQS = [
  { q: "What is SEO Brief Generator?", a: "Semrush builds a writer brief from SERP rivals. We list depth-10 Google organic results and Labs related keywords. The outline is those rival titles." },
  { q: "Why is word count Not implemented?", a: "Semrush suggests length from competitor page bodies. We do not fetch those pages or invent a number." },
  { q: "Does Search spend credits?", a: "GET is cache-only. Search uses one daily request and vendor credits." },
];

export function SEOBriefPanel({ projectId }: { projectId?: number }) {
  const [keyword, setKeyword] = useState("");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);

  const load = async (fetch = false) => {
    if (!projectId) { setData(null); setLoading(false); return; }
    setLoading(true);
    try {
      const res = await dashboardApi.getSEOBrief(projectId, keyword.trim(), fetch ? { fetch: true } : {});
      setData(res.data.data);
    } catch (err: any) {
      toast(err?.response?.data?.error || "SEO Brief failed", "error");
    } finally {
      setLoading(false);
      setSearching(false);
    }
  };

  useEffect(() => { load(false); }, [projectId]);
  const reports = data?.reports || {};

  return (
    <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <form className="bg-white border-b border-slate-200 px-6 py-3 flex flex-wrap gap-2 items-center" onSubmit={(e) => { e.preventDefault(); setSearching(true); load(true); }}>
        <input value={keyword} onChange={(e) => setKeyword(e.target.value)} placeholder="Primary keyword" className="h-9 px-3 text-[13px] border border-slate-200 rounded-sm w-72" />
        <select disabled className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm"><option>United States</option></select>
        <button type="submit" disabled={searching || !projectId} className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm" style={{ background: ORANGE }}>
          {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
          Create brief
        </button>
      </form>
      <div className="max-w-5xl mx-auto px-6 py-6 space-y-4">
        <ContentCrumb current="SEO Brief Generator" />
        <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">SEO Brief Generator{data?.keyword ? `: ${data.keyword}` : ""}</h1>
        <p className="text-[13px] text-slate-500">{data?.message || reports.honesty}</p>
        {loading ? <Loader2 className="w-6 h-6 animate-spin text-slate-300" /> : (
          <>
            <div className="grid sm:grid-cols-2 gap-3">
              <Box title="Suggested word count"><CellView cell={reports.word_count} /></Box>
              <Box title="Meta description"><CellView cell={reports.meta} /></Box>
            </div>
            <Box title="Competitor articles">
              {(reports.rivals || []).length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
                <ul className="text-[13px] space-y-1">
                  {reports.rivals.map((t: any, i: number) => (
                    <li key={i}>{t.position}. {t.title} <span className="text-slate-400">{t.domain}</span></li>
                  ))}
                </ul>
              )}
            </Box>
            <Box title="Outline (rival titles)">
              {(reports.outline || []).length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
                <ol className="list-decimal pl-5 text-[13px] space-y-1">
                  {reports.outline.map((t: string, i: number) => <li key={i}>{t}</li>)}
                </ol>
              )}
            </Box>
            <Box title="Secondary keywords">
              {(reports.secondary || []).length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
                <ul className="text-[13px] space-y-1">
                  {reports.secondary.map((k: any) => (
                    <li key={k.keyword}>{k.keyword} <span className="text-slate-400">vol {k.volume || "—"} · KD {k.kd || "—"}</span></li>
                  ))}
                </ul>
              )}
            </Box>
          </>
        )}
        <ContentFaq items={FAQS} />
      </div>
    </div>
  );
}
