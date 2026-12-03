"use client";

import { useEffect, useState } from "react";
import { dashboardApi } from "@/lib/api-client";
import { Box, ContentCrumb, ContentFaq, PAGE_BG } from "./content-shared";

const FAQS = [
  { q: "What is My Content?", a: "Semrush stores boards and drafts. We list articles, briefs, optimizer runs, and repurposed posts saved in DMTool. Boards, approvals, and WordPress publish stay Not implemented." },
];

export function MyContentPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);

  useEffect(() => {
    if (!projectId) return;
    dashboardApi.getContentMyContent(projectId).then((res) => setData(res.data.data)).catch(() => setData(null));
  }, [projectId]);

  const drafts = data?.drafts || [];

  return (
    <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="max-w-5xl mx-auto px-6 py-6 space-y-4">
        <ContentCrumb current="My Content" />
        <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">My Content</h1>
        <p className="text-[13px] text-slate-500">{data?.honesty}</p>
        <Box title="Drafts">
          {drafts.length === 0 ? <p className="text-[13px] text-slate-400">—</p> : (
            <ul className="text-[13px] divide-y divide-slate-100">
              {drafts.map((d: any) => (
                <li key={d.id} className="py-2">
                  <p className="font-medium text-slate-800">{d.title || d.keyword || d.kind}</p>
                  <p className="text-slate-400">{d.kind}{d.format ? ` · ${d.format}` : ""}</p>
                </li>
              ))}
            </ul>
          )}
        </Box>
        <ContentFaq items={FAQS} />
      </div>
    </div>
  );
}
