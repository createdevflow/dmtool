"use client";

import { useEffect, useState } from "react";
import { Loader2, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, CellView, ContentCrumb, ContentFaq, ORANGE, PAGE_BG } from "./content-shared";

const FAQS = [
  { q: "What is Topic Finder?", a: "Semrush clusters content topics with volume, KD, intent, and title ideas. We group DataForSEO Labs related keywords by leftover words and list depth-10 Google titles." },
  { q: "Why is Topic Rotation Not implemented?", a: "Weekly topic refresh is Semrush's saved-list feature. We do not invent a rotation feed." },
  { q: "Does Search spend credits?", a: "GET is cache-only. Search uses one daily request and vendor credits. Results cache 24 hours." },
];

export function TopicFinderPanel({ projectId }: { projectId?: number }) {
  const [keyword, setKeyword] = useState("");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);

  const load = async (fetch = false) => {
    if (!projectId) { setData(null); setLoading(false); return; }
    setLoading(true);
    try {
      const res = await dashboardApi.getTopicFinder(projectId, keyword.trim(), fetch ? { fetch: true } : {});
      setData(res.data.data);
    } catch (err: any) {
      toast(err?.response?.data?.error || "Topic Finder failed", "error");
    } finally {
      setLoading(false);
      setSearching(false);
    }
  };

  useEffect(() => { load(false); }, [projectId]);

  const reports = data?.reports || {};
  const topics = reports.topics || [];

  return (
    <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <form
        className="bg-white border-b border-slate-200 px-6 py-3 flex flex-wrap gap-2 items-center"
        onSubmit={(e) => { e.preventDefault(); setSearching(true); load(true); }}
      >
        <input
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          placeholder="Starting topic"
          className="h-9 px-3 text-[13px] border border-slate-200 rounded-sm w-72"
        />
        <select disabled className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm">
          <option>United States</option>
        </select>
        <button type="submit" disabled={searching || !projectId} className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm" style={{ background: ORANGE }}>
          {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
          Find topics
        </button>
      </form>
      <div className="max-w-5xl mx-auto px-6 py-6 space-y-4">
        <ContentCrumb current="Topic Finder" />
        <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">Topic Finder{data?.keyword ? `: ${data.keyword}` : ""}</h1>
        <p className="text-[13px] text-slate-500">{data?.message || reports.honesty}</p>
        {loading ? <Loader2 className="w-6 h-6 animate-spin text-slate-300" /> : (
          <>
            <div className="grid sm:grid-cols-4 gap-3">
              <Box title="Keywords"><CellView cell={reports.keyword_count} /></Box>
              <Box title="Volume"><CellView cell={reports.total_volume} /></Box>
              <Box title="Avg KD"><CellView cell={reports.avg_kd} /></Box>
              <Box title="Intent"><CellView cell={reports.intent} /></Box>
            </div>
            <Box title="Topic Rotation"><CellView cell={reports.rotation} /></Box>
            <div className="space-y-3">
              {topics.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : topics.map((t: any) => (
                <div key={t.key} className="bg-white border border-slate-200 p-4">
                  <p className="text-[15px] font-semibold text-slate-900">{t.label}</p>
                  <p className="text-[12px] text-slate-500">{t.keyword_n} keywords · vol {t.volume || "—"} · KD {t.avg_kd ?? "—"}</p>
                  <p className="mt-2 text-[12px] text-slate-500">Why this topic works: <CellView cell={t.why_works} /></p>
                  <p className="text-[12px] text-slate-500">Opportunity: <CellView cell={t.opportunity} /></p>
                </div>
              ))}
            </div>
            <Box title="Title ideas">
              {(reports.titles || []).length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
                <ul className="text-[13px] space-y-1">
                  {reports.titles.map((t: any, i: number) => (
                    <li key={i}><span className="text-slate-400">{t.position}.</span> {t.title}</li>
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
