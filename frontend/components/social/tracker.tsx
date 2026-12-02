"use client";

import { useEffect, useState } from "react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, CellView, SocialShell, type Cell } from "./chrome";

const TABS = [
  { id: "profiles", label: "Profiles" },
  { id: "networks", label: "Networks" },
];

const FAQS = [
  { q: "What is Social Tracker?", a: "Semrush competitor benchmarking of public profiles. We track Instagram handles you add. Live figures come from Meta Business Discovery or a public Instagram lookup." },
  { q: "Does opening this page spend a request?", a: "No. GET is cache-only. Analyze spends one daily request even when a 24-hour cache is returned." },
  { q: "Why are Facebook and YouTube Not implemented?", a: "Those competitor feeds are not connected. We do not invent follower counts for them." },
  { q: "Are estimates used?", a: "No. Hash estimates and hardcoded famous-account numbers are discarded." },
];

export function SocialTrackerPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [tab, setTab] = useState("profiles");
  const [openFaq, setOpenFaq] = useState<number | null>(0);
  const [handle, setHandle] = useState("");

  const load = async (opts?: { fetch?: boolean }) => {
    if (!projectId) { setData(null); setLoading(false); return; }
    if (opts?.fetch) setSearching(true);
    else setLoading(true);
    try {
      const res = await dashboardApi.getSocialTracker(projectId, opts);
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Tracker request failed.");
    } finally {
      setLoading(false);
      setSearching(false);
    }
  };
  useEffect(() => { load(); }, [projectId]);

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const rows: any[] = Array.isArray(reports.rows) ? reports.rows : [];

  const add = async () => {
    if (!projectId || !handle.trim()) return;
    try {
      await dashboardApi.addSocialTracker({ project_id: projectId, handle: handle.trim(), platform: "instagram" });
      setHandle("");
      await load();
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Could not add handle.");
    }
  };

  const remove = async (id: number) => {
    if (!projectId) return;
    try {
      await dashboardApi.deleteSocialTracker(projectId, id);
      await load();
    } catch { toast("Could not remove handle."); }
  };

  const exportCSV = () => {
    if (!limits.export_csv) { toast("Export is not included on Free."); return; }
    if (!rows.length) { toast("Nothing to export yet."); return; }
    const header = "handle,platform,followers,posts,source";
    const lines: unknown[][] = rows.map((r: any) => [r.handle, r.platform, r.followers?.value, r.posts?.value, r.source]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "social-tracker.csv";
    a.click();
  };

  return (
    <SocialShell
      title="Social Tracker"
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
      {tab === "profiles" && (
        <>
          <div className="flex flex-wrap gap-2 items-center">
            <input
              className="h-9 px-2 border border-slate-200 text-[13px] min-w-[200px]"
              placeholder="Instagram handle"
              value={handle}
              onChange={(e) => setHandle(e.target.value)}
            />
            <button type="button" onClick={add} className="h-9 px-3 text-[13px] border border-slate-200 bg-white">Add</button>
            <button type="button" disabled={searching} onClick={() => load({ fetch: true })} className="h-9 px-3 text-[13px] text-white" style={{ background: "#ff642d" }}>
              {searching ? "Analyzing…" : "Analyze"}
            </button>
            <span className="text-[12px] text-slate-500">{data?.used_today ?? 0} / {limits.requests_per_day ?? 0} today · {limits.competitor_profiles ?? 0} profile cap</span>
          </div>
          <div className="bg-white border border-slate-200 overflow-x-auto">
            <table className="w-full text-[13px]">
              <thead className="text-left text-slate-500 border-b border-slate-100">
                <tr>
                  <th className="px-3 py-2">Handle</th>
                  <th className="px-3 py-2">Followers</th>
                  <th className="px-3 py-2">Posts</th>
                  <th className="px-3 py-2">Engagement</th>
                  <th className="px-3 py-2">Top posts</th>
                  <th className="px-3 py-2"></th>
                </tr>
              </thead>
              <tbody>
                {rows.length === 0 ? (
                  <tr><td className="px-3 py-6 text-slate-400" colSpan={6}>Add an Instagram competitor and click Analyze.</td></tr>
                ) : rows.map((r: any) => (
                  <tr key={r.id} className="border-t border-slate-50">
                    <td className="px-3 py-2">@{r.handle}</td>
                    <td className="px-3 py-2"><CellView cell={r.followers} /></td>
                    <td className="px-3 py-2"><CellView cell={r.posts} /></td>
                    <td className="px-3 py-2"><CellView cell={r.engagement} /></td>
                    <td className="px-3 py-2"><CellView cell={r.top_posts} /></td>
                    <td className="px-3 py-2">
                      <button type="button" className="text-[12px] text-slate-500" onClick={() => remove(r.id)}>Remove</button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
      {tab === "networks" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="Facebook"><CellView cell={reports.facebook as Cell} /></Box>
          <Box title="YouTube"><CellView cell={reports.youtube as Cell} /></Box>
          <Box title="Pinterest"><CellView cell={reports.pinterest as Cell} /></Box>
          <Box title="TikTok"><CellView cell={reports.tiktok as Cell} /></Box>
          <Box title="Hashtags"><CellView cell={reports.hashtags as Cell} /></Box>
          <Box title="History"><CellView cell={reports.history as Cell} /></Box>
        </div>
      )}
    </SocialShell>
  );
}
