"use client";

import { useEffect, useState } from "react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, CellView, SocialShell, type Cell } from "./chrome";

const TABS = [
  { id: "posts", label: "Posts" },
  { id: "mix", label: "Content mix" },
  { id: "tags", label: "Tags" },
];

const FAQS = [
  { q: "What is Social Content Insights?", a: "Semrush’s tagged post-performance report. We read top posts and content-mix JSON from live social snapshots, plus tags on calendar posts." },
  { q: "Is this the same as Content Analytics?", a: "No. Content Analytics is AI insight cards. This page is stored post performance." },
  { q: "Where are campaigns?", a: "Not implemented. We do not invent campaign IDs." },
];

export function SocialContentInsightsPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState("posts");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const load = async () => {
    if (!projectId) { setData(null); setLoading(false); return; }
    setLoading(true);
    try {
      const res = await dashboardApi.getSocialContentInsights(projectId);
      setData(res.data?.data ?? res.data);
    } catch (err) { console.error(err); }
    finally { setLoading(false); }
  };
  useEffect(() => { load(); }, [projectId]);

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const posts: any[] = Array.isArray(reports.posts) ? reports.posts : [];
  const mix: any[] = Array.isArray(reports.content_mix) ? reports.content_mix : [];

  const exportCSV = () => {
    if (!limits.export_csv) { toast("Export is not included on Free."); return; }
    if (!posts.length) { toast("Nothing to export yet."); return; }
    const header = "platform,type,interactions,caption";
    const lines: unknown[][] = posts.map((p: any) => [p.platform, p.type, p.interactions?.value, p.caption]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "social-content-insights.csv";
    a.click();
  };

  return (
    <SocialShell
      title="Social Content Insights"
      planLabel={limits.plan_label}
      loading={loading}
      message={data?.message}
      tabs={TABS}
      tab={tab}
      onTab={setTab}
      onExport={exportCSV}
      exportEnabled={!!limits.export_csv}
      faqs={FAQS}
      openFaq={openFaq}
      setOpenFaq={setOpenFaq}
    >
      {tab === "posts" && (
        <>
          <div className="grid grid-cols-2 gap-3">
            <Box title="Published"><CellView cell={reports.published as Cell} /></Box>
            <Box title="Engagement"><CellView cell={reports.engagement as Cell} /></Box>
          </div>
          <div className="bg-white border border-slate-200 overflow-x-auto">
            <table className="w-full text-[13px]">
              <thead className="text-left text-slate-500 border-b border-slate-100">
                <tr>
                  <th className="px-3 py-2">Platform</th>
                  <th className="px-3 py-2">Type</th>
                  <th className="px-3 py-2">Interactions</th>
                  <th className="px-3 py-2">Caption</th>
                </tr>
              </thead>
              <tbody>
                {posts.length === 0 ? (
                  <tr><td className="px-3 py-6 text-slate-400" colSpan={4}>No stored posts yet. Sync a connected Instagram account.</td></tr>
                ) : posts.map((p: any, i: number) => (
                  <tr key={i} className="border-t border-slate-50">
                    <td className="px-3 py-2 capitalize">{p.platform}</td>
                    <td className="px-3 py-2">{p.type || "—"}</td>
                    <td className="px-3 py-2"><CellView cell={p.interactions} /></td>
                    <td className="px-3 py-2 max-w-[360px] truncate">{p.caption || "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
      {tab === "mix" && (
        <div className="bg-white border border-slate-200 overflow-x-auto">
          <table className="w-full text-[13px]">
            <thead className="text-left text-slate-500 border-b border-slate-100">
              <tr><th className="px-3 py-2">Type</th><th className="px-3 py-2">Count</th></tr>
            </thead>
            <tbody>
              {mix.length === 0 ? (
                <tr><td className="px-3 py-6 text-slate-400" colSpan={2}>No content mix stored.</td></tr>
              ) : mix.map((m: any) => (
                <tr key={m.type} className="border-t border-slate-50">
                  <td className="px-3 py-2">{m.type}</td>
                  <td className="px-3 py-2"><CellView cell={m.count} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {tab === "tags" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="Tags"><CellView cell={reports.tags as Cell} /></Box>
          <Box title="Campaigns"><CellView cell={reports.campaigns as Cell} /></Box>
        </div>
      )}
    </SocialShell>
  );
}
