"use client";

import { useEffect, useState } from "react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, CellView, SocialShell, fmtNum, type Cell } from "./chrome";

const TABS = [
  { id: "overview", label: "Overview" },
  { id: "platforms", label: "Platforms" },
  { id: "reports", label: "Reports" },
];

const FAQS = [
  { q: "What is Social Analytics?", a: "First-party KPIs from connected accounts. We use live Meta or LinkedIn snapshots for this project." },
  { q: "PDF and email reports?", a: "Not implemented. Semrush emails those from their toolkit." },
  { q: "How is this different from Growth Tracking?", a: "Growth Tracking is the older chart page. This workspace matches Semrush Analytics chrome and honesty cells." },
];

export function SocialAnalyticsPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState("overview");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const load = async () => {
    if (!projectId) { setData(null); setLoading(false); return; }
    setLoading(true);
    try {
      const res = await dashboardApi.getSocialAnalytics(projectId);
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
    const header = "platform,followers,reach,engagement";
    const lines: unknown[][] = platforms.map((p: any) => [p.platform, p.followers?.value, p.reach?.value, p.engagement?.value]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "social-analytics.csv";
    a.click();
  };

  return (
    <SocialShell
      title="Social Analytics"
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
        <div className="grid md:grid-cols-3 gap-3">
          <Box title="Audience demographics"><CellView cell={reports.audience_demos as Cell} /></Box>
          <Box title="Profile visits"><CellView cell={reports.page_views as Cell} /></Box>
          <Box title="History points"><p className="text-[22px] font-semibold tabular-nums">{history.length ? fmtNum(history.length) : "—"}</p></Box>
        </div>
      )}
      {tab === "platforms" && (
        <div className="bg-white border border-slate-200 overflow-x-auto">
          <table className="w-full text-[13px]">
            <thead className="text-left text-slate-500 border-b border-slate-100">
              <tr>
                <th className="px-3 py-2">Platform</th>
                <th className="px-3 py-2">Followers</th>
                <th className="px-3 py-2">Reach</th>
                <th className="px-3 py-2">Engagement</th>
              </tr>
            </thead>
            <tbody>
              {platforms.length === 0 ? (
                <tr><td className="px-3 py-6 text-slate-400" colSpan={4}>No live platforms yet.</td></tr>
              ) : platforms.map((p: any) => (
                <tr key={p.platform} className="border-t border-slate-50">
                  <td className="px-3 py-2 capitalize">{p.platform}</td>
                  <td className="px-3 py-2"><CellView cell={p.followers} /></td>
                  <td className="px-3 py-2"><CellView cell={p.reach} /></td>
                  <td className="px-3 py-2"><CellView cell={p.engagement} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {tab === "reports" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="PDF export"><CellView cell={reports.pdf_export as Cell} /></Box>
          <Box title="Email reports"><CellView cell={reports.email_reports as Cell} /></Box>
        </div>
      )}
    </SocialShell>
  );
}
