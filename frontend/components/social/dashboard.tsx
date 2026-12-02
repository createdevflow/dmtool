"use client";

import { useEffect, useState } from "react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, CellView, SocialShell, fmtNum, type Cell } from "./chrome";

const TABS = [
  { id: "overview", label: "Overview" },
  { id: "platforms", label: "Platforms" },
  { id: "tips", label: "Posting tips" },
];

const FAQS = [
  { q: "What is Social Dashboard?", a: "Semrush’s helicopter view of connected social accounts. We show live Meta or LinkedIn snapshots for this project plus scheduled calendar posts." },
  { q: "Where does audience come from?", a: "Sum of followers on live (non-simulated) snapshots. Simulated estimates are hidden. Empty stays —." },
  { q: "What are posting tips?", a: "Semrush AI cadence tips stay Not implemented. Best posting day uses stored follower-active times when Meta saved them." },
  { q: "Are impressions the same as Semrush?", a: "We show stored reach when present and label impressions as that. We do not invent a Semrush impressions series." },
];

export function SocialDashboardPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState("overview");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const load = async () => {
    if (!projectId) { setData(null); setLoading(false); return; }
    setLoading(true);
    try {
      const res = await dashboardApi.getSocialDashboard(projectId);
      setData(res.data?.data ?? res.data);
    } catch (err) { console.error(err); }
    finally { setLoading(false); }
  };
  useEffect(() => { load(); }, [projectId]);

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const platforms: any[] = Array.isArray(reports.platforms) ? reports.platforms : [];
  const history: any[] = Array.isArray(reports.history) ? reports.history : [];

  const exportCSV = () => {
    if (!limits.export_csv) { toast("Export is not included on Free."); return; }
    if (!platforms.length) { toast("Nothing to export yet."); return; }
    const header = "platform,handle,followers,reach,engagement";
    const lines: unknown[][] = platforms.map((p: any) => [p.platform, p.handle, p.followers?.value, p.reach?.value, p.engagement?.value]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "social-dashboard.csv";
    a.click();
  };

  return (
    <SocialShell
      title="Dashboard"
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
      {tab === "overview" && (
        <>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
            <Box title="Audience"><p className="text-[22px] font-semibold"><CellView cell={reports.audience as Cell} /></p></Box>
            <Box title="Engagement"><p className="text-[22px] font-semibold"><CellView cell={reports.engagement as Cell} /></p></Box>
            <Box title="Impressions"><p className="text-[22px] font-semibold"><CellView cell={reports.impressions as Cell} /></p></Box>
            <Box title="Scheduled this month"><p className="text-[22px] font-semibold"><CellView cell={reports.scheduled_this_month as Cell} /></p></Box>
          </div>
          <Box title="Honesty"><p className="text-[13px] text-slate-600">{reports.honesty}</p></Box>
        </>
      )}
      {tab === "platforms" && (
        <div className="bg-white border border-slate-200 overflow-x-auto">
          <table className="w-full text-[13px]">
            <thead className="text-left text-slate-500 border-b border-slate-100">
              <tr>
                <th className="px-3 py-2">Platform</th>
                <th className="px-3 py-2">Handle</th>
                <th className="px-3 py-2">Followers</th>
                <th className="px-3 py-2">Reach</th>
                <th className="px-3 py-2">Engagement</th>
                <th className="px-3 py-2">Source</th>
              </tr>
            </thead>
            <tbody>
              {platforms.length === 0 ? (
                <tr><td className="px-3 py-6 text-slate-400" colSpan={6}>No live platforms yet.</td></tr>
              ) : platforms.map((p: any) => (
                <tr key={p.platform} className="border-t border-slate-50">
                  <td className="px-3 py-2 capitalize">{p.platform}</td>
                  <td className="px-3 py-2">{p.handle || "—"}</td>
                  <td className="px-3 py-2"><CellView cell={p.followers} /></td>
                  <td className="px-3 py-2"><CellView cell={p.reach} /></td>
                  <td className="px-3 py-2"><CellView cell={p.engagement} /></td>
                  <td className="px-3 py-2 text-slate-500">{p.source || "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {tab === "tips" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="AI posting tips"><CellView cell={reports.ai_posting_tips as Cell} /></Box>
          <Box title="Best posting day"><CellView cell={reports.best_time as Cell} /></Box>
          <Box title="History points">
            <p className="text-[22px] font-semibold tabular-nums">{history.length ? fmtNum(history.length) : "—"}</p>
          </Box>
        </div>
      )}
    </SocialShell>
  );
}
