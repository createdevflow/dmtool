"use client";

import { useState } from "react";
import { Loader2 } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, ContentCrumb, ContentFaq, ORANGE, PAGE_BG } from "./content-shared";

const FAQS = [
  { q: "Is this Semrush's AI Article Generator?", a: "It is an analog. Drafts use the configured OpenAI-compatible LLM. SEO-boosted articles, Brand Voice, and AI images stay Not implemented." },
  { q: "Does Generate spend credits?", a: "Yes. One daily Content Toolkit request and one LLM draft. Missing LLM key returns Locked and is not billed." },
];

export function AIArticlePanel({ projectId }: { projectId?: number }) {
  const [keyword, setKeyword] = useState("");
  const [title, setTitle] = useState("");
  const [data, setData] = useState<any>(null);
  const [running, setRunning] = useState(false);

  const generate = async () => {
    if (!projectId) return;
    setRunning(true);
    try {
      const res = await dashboardApi.postAIArticle({ project_id: projectId, keyword: keyword.trim(), title: title.trim() });
      setData(res.data.data);
      if (res.data.data?.locked) toast("No LLM key is configured.", "error");
    } catch (err: any) {
      toast(err?.response?.data?.error || "Article generation failed", "error");
    } finally {
      setRunning(false);
    }
  };

  const draft = data?.draft;

  return (
    <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="max-w-5xl mx-auto px-6 py-6 space-y-4">
        <ContentCrumb current="AI Article Generator" />
        <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">AI Article Generator</h1>
        <p className="text-[13px] text-slate-500">{data?.honesty || "Standard LLM draft. Not a Semrush SEO-boosted article."}</p>
        <div className="bg-white border border-slate-200 p-4 space-y-3">
          <input value={keyword} onChange={(e) => setKeyword(e.target.value)} placeholder="Topic or keyword" className="h-9 px-3 text-[13px] border border-slate-200 rounded-sm w-full" />
          <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Working title (optional)" className="h-9 px-3 text-[13px] border border-slate-200 rounded-sm w-full" />
          <button type="button" onClick={generate} disabled={running || !projectId || !keyword.trim()} className="h-9 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm" style={{ background: ORANGE }}>
            {running ? <Loader2 className="w-3.5 h-3.5 animate-spin inline" /> : "Generate article"}
          </button>
        </div>
        {data?.locked ? <Box title="LLM"><p className="text-[13px] text-slate-400">Locked — no LLM key.</p></Box> : null}
        <Box title="Draft">
          {!draft?.body ? <p className="text-[13px] text-slate-400">—</p> : (
            <article className="text-[13px] text-slate-800 whitespace-pre-wrap">{draft.body}</article>
          )}
        </Box>
        <ContentFaq items={FAQS} />
      </div>
    </div>
  );
}
