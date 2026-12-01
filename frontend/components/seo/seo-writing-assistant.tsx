"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ChevronDown, HelpCircle, Loader2 } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };

function fmtScore(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  return v.toFixed(1);
}

function CellView({ cell }: { cell?: Cell }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400">{cell.label || "Not implemented"}</span>;
  }
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  return <span className="tabular-nums">{fmtScore(cell.value)}</span>;
}

const FAQS = [
  { q: "What is SEO Writing Assistant?", a: "An in-app editor that scores readability (Flesch), SEO (your keywords), and tone (a contraction and sentence-length heuristic). Originality / Copyleaks stays Not implemented." },
  { q: "Are Google Docs, WordPress, and Word add-ons included?", a: "No. Those add-ons stay Not implemented. Write in this editor." },
  { q: "How is the overall score built?", a: "It averages the implemented components: readability, SEO, and tone. Originality is not in the average." },
  { q: "What are Smart Writer Words?", a: "Rephrase, Simplify, Expand, Summarize, Compose, and Ask AI. Free and SEO get 500 lifetime words. Pro+ 1,000/month. Advanced 2,000/month. Missing OPENAI_API_KEY is honesty and is not billed." },
  { q: "How many documents can I create?", a: "Free and SEO get 2 lifetime documents. Pro+ and Advanced are unlimited." },
  { q: "Does plagiarism checking work?", a: "No. Copyleaks is not connected. Extra plagiarism packs stay Not implemented." },
];

export function SEOWritingAssistantPanel({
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
  const [saving, setSaving] = useState(false);
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [keywords, setKeywords] = useState("");
  const [docId, setDocId] = useState<number | undefined>();
  const [templateId, setTemplateId] = useState<number | undefined>();
  const [prompt, setPrompt] = useState("");
  const [openFaq, setOpenFaq] = useState<number | null>(0);
  const [aiBusy, setAiBusy] = useState(false);

  useEffect(() => {
    try {
      const q = new URLSearchParams(window.location.search);
      const kw = q.get("keywords") || q.get("keyword");
      if (kw) setKeywords(kw);
      const tid = Number(q.get("template_id") || 0);
      if (tid) setTemplateId(tid);
    } catch {}
  }, []);

  const load = async (id?: number) => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getSEOWritingAssistant(projectId, {
        docId: id,
        templateId,
        keywords: keywords.trim() || undefined,
      });
      const payload = res.data?.data ?? res.data;
      setData(payload);
      if (payload?.document) {
        setDocId(payload.document.id);
        setTitle(payload.document.title || "");
        setBody(payload.document.body || "");
        setKeywords(payload.document.keywords || keywords);
        setTemplateId(payload.document.template_id || templateId);
      }
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const save = async (asNew = false) => {
    if (!projectId) return;
    setSaving(true);
    try {
      const res = await dashboardApi.saveSWADocument({
        project_id: projectId,
        id: asNew ? 0 : docId || 0,
        title,
        body,
        keywords,
        template_id: templateId || 0,
      });
      const payload = res.data?.data ?? res.data;
      setData((prev: any) => ({ ...prev, ...payload }));
      if (payload?.document?.id) setDocId(payload.document.id);
      toast(payload?.message || "Draft saved.");
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Save failed.");
    } finally {
      setSaving(false);
    }
  };

  const runAI = async (action: string) => {
    if (!projectId) return;
    setAiBusy(true);
    try {
      const res = await dashboardApi.swaRewrite({
        project_id: projectId,
        action,
        text: action === "compose" || action === "ask" ? body : (window.getSelection()?.toString() || body),
        instruction: prompt,
      });
      const payload = res.data?.data ?? res.data;
      if (!payload?.configured) {
        toast(payload?.message || "OpenAI is not connected.");
        return;
      }
      if (payload?.text) {
        if (action === "compose" || action === "ask") setBody((prev) => (prev ? prev + "\n\n" + payload.text : payload.text));
        else setBody(payload.text);
      }
      setData((prev: any) => ({ ...prev, used_words: payload.used_words ?? prev?.used_words, remaining_words: payload.remaining_words ?? prev?.remaining_words }));
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "AI action failed.");
    } finally {
      setAiBusy(false);
    }
  };

  const limits = data?.limits ?? {};
  const score = data?.score ?? {};
  const honesty = score.honesty || data?.message || "";
  const docs = data?.documents ?? [];

  if (loading) {
    return (
      <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center" style={{ background: PAGE_BG }}>
        <Loader2 className="w-8 h-8 animate-spin text-slate-300" />
      </div>
    );
  }

  return (
    <div className="min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="sticky top-0 z-20 bg-white border-b border-slate-200 px-4 pt-3 pb-3">
        <p className="text-[11px] text-slate-400">
          <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
          {" › "}SEO{" › "}Content Ideas{" › "}
          <span className="text-slate-600">SEO Writing Assistant</span>
        </p>
        <div className="mt-1 flex flex-wrap items-center gap-2">
          <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">SEO Writing Assistant</h1>
          {limits.plan_label ? (
            <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
              {limits.plan_label}
            </span>
          ) : null}
          <span className="text-[11px] text-slate-400">
            {limits.unlimited_docs ? "Unlimited documents" : `${data?.used_docs ?? 0}/${limits.documents_lifetime ?? 2} documents`}
            {" · "}
            {data?.used_words ?? 0}/{limits.smart_writer_words ?? 500} Smart Writer Words
            {limits.smart_writer_monthly ? " this month" : " lifetime"}
          </span>
          <button
            type="button"
            onClick={() => save(true)}
            disabled={saving || !projectId}
            className="ml-auto inline-flex h-8 items-center px-3 text-[12px] font-semibold text-white rounded-sm disabled:opacity-60"
            style={{ background: ORANGE }}
          >
            New document
          </button>
        </div>
      </div>

      <div className="px-4 py-4 grid lg:grid-cols-[220px_minmax(0,1fr)_280px] gap-4 items-start">
        <aside className="bg-white border border-slate-200">
          <div className="px-3 py-2.5 border-b border-slate-100">
            <h2 className="text-[13px] font-semibold text-slate-800">Documents</h2>
          </div>
          {docs.length === 0 ? (
            <p className="px-3 py-3 text-[13px] text-slate-400">—</p>
          ) : docs.map((d: any) => (
            <button
              key={d.id}
              type="button"
              onClick={() => load(d.id)}
              className={`w-full text-left px-3 py-2 text-[12px] truncate ${docId === d.id ? "bg-slate-100 font-medium" : "text-slate-600 hover:bg-slate-50"}`}
            >
              {d.title || "Untitled"}
            </button>
          ))}
        </aside>

        <div className="space-y-3">
          <input
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Title"
            className="w-full h-10 px-3 text-[15px] font-medium border border-slate-200 bg-white rounded-sm"
          />
          <input
            value={keywords}
            onChange={(e) => setKeywords(e.target.value)}
            placeholder="Target keywords, comma-separated"
            className="w-full h-9 px-3 text-[13px] border border-slate-200 bg-white rounded-sm"
          />
          <textarea
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder="Write your draft here."
            className="w-full min-h-[360px] px-3 py-2 text-[14px] leading-6 border border-slate-200 bg-white rounded-sm"
          />
          <div className="flex flex-wrap gap-2">
            {(["rephrase", "simplify", "expand", "summarize"] as const).map((a) => (
              <button
                key={a}
                type="button"
                disabled={aiBusy}
                onClick={() => runAI(a)}
                className="h-8 px-2.5 text-[12px] border border-slate-200 bg-white rounded-sm disabled:opacity-50"
              >
                {a.charAt(0).toUpperCase() + a.slice(1)}
              </button>
            ))}
            <button type="button" disabled={aiBusy} onClick={() => runAI("compose")} className="h-8 px-2.5 text-[12px] border border-slate-200 bg-white rounded-sm disabled:opacity-50">
              Compose
            </button>
            <button type="button" disabled={aiBusy} onClick={() => runAI("ask")} className="h-8 px-2.5 text-[12px] border border-slate-200 bg-white rounded-sm disabled:opacity-50">
              Ask AI
            </button>
            <button type="button" onClick={() => save(false)} disabled={saving} className="h-8 px-3 text-[12px] font-semibold text-white rounded-sm disabled:opacity-60" style={{ background: ORANGE }}>
              Save
            </button>
          </div>
          <input
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            placeholder="Compose / Ask AI prompt"
            className="w-full h-9 px-3 text-[13px] border border-slate-200 bg-white rounded-sm"
          />
        </div>

        <aside className="space-y-3">
          <div className="bg-white border border-slate-200 p-4">
            <p className="text-[11px] text-slate-500">Overall</p>
            <p className="text-[28px] font-semibold text-slate-900">{score.overall != null ? fmtScore(score.overall) : "—"}</p>
            <dl className="mt-3 space-y-2 text-[13px]">
              <div className="flex justify-between"><dt className="text-slate-500">Readability</dt><dd>{score.readability != null ? fmtScore(score.readability) : "—"}</dd></div>
              <div className="flex justify-between"><dt className="text-slate-500">SEO</dt><dd>{score.seo != null ? fmtScore(score.seo) : "—"}</dd></div>
              <div className="flex justify-between"><dt className="text-slate-500">Tone</dt><dd>{score.tone || "—"}</dd></div>
              <div className="flex justify-between"><dt className="text-slate-500">Originality</dt><dd><CellView cell={score.originality} /></dd></div>
              <div className="flex justify-between"><dt className="text-slate-500">Words</dt><dd className="tabular-nums">{score.word_count || 0}</dd></div>
            </dl>
          </div>
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Add-ons</h3>
            <p className="text-[13px] text-slate-400">Not implemented</p>
            <p className="text-[11px] text-slate-400 mt-1">Google Docs, WordPress, and Microsoft Word stay out of this replica.</p>
          </div>
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Plagiarism</h3>
            <p className="text-[13px] text-slate-400">Not implemented</p>
          </div>
        </aside>
      </div>

      <div className="px-4 pb-8 space-y-4">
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
        <p className="text-[11px] text-slate-400">{honesty}</p>
      </div>
    </div>
  );
}
