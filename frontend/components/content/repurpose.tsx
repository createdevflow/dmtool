"use client";

import { useState } from "react";
import Link from "next/link";
import { Loader2 } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, ContentCrumb, ContentFaq, ORANGE, PAGE_BG } from "./content-shared";

const FAQS = [
  { q: "What is Content Repurposing?", a: "Semrush turns an article into social and email drafts and can publish via Social Poster, Mailchimp, or WordPress. We rewrite pasted text with the configured LLM. Mailchimp, WordPress, and GBP publish stay Not implemented." },
];

const FORMATS = [
  { id: "linkedin", label: "LinkedIn" },
  { id: "facebook", label: "Facebook" },
  { id: "instagram", label: "Instagram" },
  { id: "x", label: "X" },
  { id: "pinterest", label: "Pinterest" },
  { id: "email", label: "Email" },
  { id: "gbp", label: "Google Business Profile" },
];

export function ContentRepurposePanel({ projectId }: { projectId?: number }) {
  const [body, setBody] = useState("");
  const [format, setFormat] = useState("linkedin");
  const [data, setData] = useState<any>(null);
  const [running, setRunning] = useState(false);

  const run = async () => {
    if (!projectId) return;
    setRunning(true);
    try {
      const res = await dashboardApi.postContentRepurpose({ project_id: projectId, body, format });
      setData(res.data.data);
      if (res.data.data?.locked) toast("No LLM key is configured.", "error");
    } catch (err: any) {
      toast(err?.response?.data?.error || "Repurpose failed", "error");
    } finally {
      setRunning(false);
    }
  };

  return (
    <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="max-w-5xl mx-auto px-6 py-6 space-y-4">
        <ContentCrumb current="Content Repurposing" />
        <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">Content Repurposing</h1>
        <p className="text-[13px] text-slate-500">{data?.honesty}</p>
        <div className="bg-white border border-slate-200 p-4 space-y-3">
          <select value={format} onChange={(e) => setFormat(e.target.value)} className="h-9 px-2 text-[12px] border border-slate-200 bg-white rounded-sm">
            {FORMATS.map((f) => <option key={f.id} value={f.id}>{f.label}</option>)}
          </select>
          <textarea value={body} onChange={(e) => setBody(e.target.value)} rows={8} placeholder="Paste article text" className="w-full px-3 py-2 text-[13px] border border-slate-200 rounded-sm" />
          <button type="button" onClick={run} disabled={running || !projectId || !body.trim()} className="h-9 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm" style={{ background: ORANGE }}>
            {running ? <Loader2 className="w-3.5 h-3.5 animate-spin inline" /> : "Repurpose"}
          </button>
        </div>
        <Box title="Draft">
          {!data?.draft?.body ? <p className="text-[13px] text-slate-400">—</p> : (
            <p className="text-[13px] whitespace-pre-wrap">{data.draft.body}</p>
          )}
          <Link href="/social/poster" className="inline-block mt-3 text-[12px] font-semibold" style={{ color: ORANGE }}>Open Social Poster</Link>
        </Box>
        <ContentFaq items={FAQS} />
      </div>
    </div>
  );
}
