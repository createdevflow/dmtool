"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { dashboardApi } from "@/lib/api-client";
import { Box, ContentCrumb, ContentFaq, ORANGE, PAGE_BG } from "./content-shared";

const FAQS = [
  { q: "What is the Content Toolkit?", a: "Semrush's paid Content column: find topics, write a brief, generate an article, optimize, and repurpose. We analog those cards with DataForSEO and an optional LLM." },
  { q: "Is this SEO Content Ideas?", a: "No. Topic Research, SEO Content Template, and SEO Writing Assistant stay under SEO." },
  { q: "Does opening Dashboard spend credits?", a: "No. The hub only lists stored drafts and limits." },
];

const CARDS = [
  { href: "/content/ai-article", title: "Create content", body: "Generate a standard LLM draft from a topic. Not Semrush SEO-boosted." },
  { href: "/content/optimizer", title: "Optimize existing article", body: "Paste text. Content Score stays Not implemented." },
  { href: "/content/repurpose", title: "Repurpose article", body: "Rewrite pasted text for social or email. Mailchimp and WordPress stay Not implemented." },
];

export function ContentDashboardPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);

  useEffect(() => {
    if (!projectId) return;
    dashboardApi.getContentDashboard(projectId).then((res) => setData(res.data.data)).catch(() => setData(null));
  }, [projectId]);

  const drafts = data?.drafts || [];

  return (
    <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="max-w-5xl mx-auto px-6 py-6 space-y-4">
        <ContentCrumb current="Dashboard" />
        <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">Content Dashboard</h1>
        <p className="text-[13px] text-slate-500">{data?.honesty || "Create, optimize, and repurpose from one hub."}</p>
        <div className="grid md:grid-cols-3 gap-3">
          {CARDS.map((c) => (
            <Link key={c.href} href={c.href} className="bg-white border border-slate-200 p-4 hover:border-slate-300">
              <p className="text-[14px] font-semibold text-slate-900">{c.title}</p>
              <p className="mt-1 text-[12px] text-slate-500">{c.body}</p>
            </Link>
          ))}
        </div>
        <Box title="Recent in My Content">
          {drafts.length === 0 ? (
            <p className="text-[13px] text-slate-400">—</p>
          ) : (
            <ul className="text-[13px] space-y-1">
              {drafts.map((d: any) => (
                <li key={d.id} className="flex justify-between gap-2">
                  <span className="truncate">{d.title || d.keyword || d.kind}</span>
                  <span className="text-slate-400">{d.kind}</span>
                </li>
              ))}
            </ul>
          )}
          <Link href="/content/my-content" className="inline-block mt-3 text-[12px] font-semibold" style={{ color: ORANGE }}>View all</Link>
        </Box>
        <ContentFaq items={FAQS} />
      </div>
    </div>
  );
}
