"use client";

import { useEffect, useState } from "react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { Box, CellView, SocialShell, type Cell } from "./chrome";

const TABS = [
  { id: "calendar", label: "Calendar" },
  { id: "compose", label: "Compose" },
  { id: "platforms", label: "Platforms" },
];

const FAQS = [
  { q: "What is Social Poster?", a: "Semrush’s scheduler. We schedule Instagram, Facebook, and LinkedIn through this project’s calendar. The worker publishes when the due date arrives if OAuth is connected." },
  { q: "Which networks can I publish to?", a: "Instagram, Facebook, and LinkedIn. TikTok, Pinterest, Google Business Profile, and YouTube stay Not implemented." },
  { q: "Is there a Chrome extension?", a: "No. That Semrush extension is not this product." },
  { q: "CSV and RSS?", a: "CSV import and RSS ideas stay Not implemented." },
];

export function SocialPosterPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState("calendar");
  const [openFaq, setOpenFaq] = useState<number | null>(0);
  const [title, setTitle] = useState("");
  const [caption, setCaption] = useState("");
  const [platform, setPlatform] = useState("instagram");
  const [due, setDue] = useState("");
  const [saving, setSaving] = useState(false);

  const load = async () => {
    if (!projectId) { setData(null); setLoading(false); return; }
    setLoading(true);
    try {
      const res = await dashboardApi.getSocialPoster(projectId);
      setData(res.data?.data ?? res.data);
    } catch (err) { console.error(err); }
    finally { setLoading(false); }
  };
  useEffect(() => { load(); }, [projectId]);

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const posts: any[] = Array.isArray(reports.posts) ? reports.posts : [];

  const exportCSV = () => {
    if (!limits.export_csv) { toast("Export is not included on Free."); return; }
    if (!posts.length) { toast("Nothing to export yet."); return; }
    const header = "id,title,platform,due_date,publish_status";
    const lines: unknown[][] = posts.map((p: any) => [p.id, p.title, p.platform, p.due_date, p.publish_status]);
    const body = lines.map((row) => row.map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...body].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "social-poster.csv";
    a.click();
  };

  const schedule = async () => {
    if (!projectId || !title.trim()) { toast("Title is required."); return; }
    setSaving(true);
    try {
      await dashboardApi.createSocialPoster({
        project_id: projectId,
        title: title.trim(),
        platform,
        caption,
        due_date: due ? new Date(due).toISOString() : undefined,
      });
      toast("Post scheduled.");
      setTitle("");
      setCaption("");
      await load();
      setTab("calendar");
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || err?.response?.data?.message || "Could not schedule.");
    } finally { setSaving(false); }
  };

  return (
    <SocialShell
      title="Social Poster"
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
      {tab === "calendar" && (
        <div className="bg-white border border-slate-200 overflow-x-auto">
          <table className="w-full text-[13px]">
            <thead className="text-left text-slate-500 border-b border-slate-100">
              <tr>
                <th className="px-3 py-2">Title</th>
                <th className="px-3 py-2">Platform</th>
                <th className="px-3 py-2">Due</th>
                <th className="px-3 py-2">Status</th>
              </tr>
            </thead>
            <tbody>
              {posts.length === 0 ? (
                <tr><td className="px-3 py-6 text-slate-400" colSpan={4}>No scheduled posts yet.</td></tr>
              ) : posts.map((p: any) => (
                <tr key={p.id} className="border-t border-slate-50">
                  <td className="px-3 py-2">{p.title}</td>
                  <td className="px-3 py-2 capitalize">{p.platform || "—"}</td>
                  <td className="px-3 py-2">{p.due_date ? new Date(p.due_date).toLocaleString() : "—"}</td>
                  <td className="px-3 py-2">{p.publish_status || "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {tab === "compose" && (
        <div className="bg-white border border-slate-200 p-4 space-y-3 max-w-xl">
          <label className="block text-[12px] text-slate-500">Title
            <input className="mt-1 w-full h-9 px-2 border border-slate-200 text-[13px]" value={title} onChange={(e) => setTitle(e.target.value)} />
          </label>
          <label className="block text-[12px] text-slate-500">Caption
            <textarea className="mt-1 w-full min-h-[80px] px-2 py-1 border border-slate-200 text-[13px]" value={caption} onChange={(e) => setCaption(e.target.value)} />
          </label>
          <label className="block text-[12px] text-slate-500">Platform
            <select className="mt-1 w-full h-9 px-2 border border-slate-200 text-[13px]" value={platform} onChange={(e) => setPlatform(e.target.value)}>
              <option value="instagram">Instagram</option>
              <option value="facebook">Facebook</option>
              <option value="linkedin">LinkedIn</option>
              <option value="tiktok" disabled>TikTok (Not implemented)</option>
              <option value="pinterest" disabled>Pinterest (Not implemented)</option>
              <option value="youtube" disabled>YouTube (Not implemented)</option>
            </select>
          </label>
          <label className="block text-[12px] text-slate-500">Due
            <input type="datetime-local" className="mt-1 w-full h-9 px-2 border border-slate-200 text-[13px]" value={due} onChange={(e) => setDue(e.target.value)} />
          </label>
          <p className="text-[12px] text-slate-500">Scheduled this month: {reports.scheduled_used ?? 0}{limits.scheduled_posts_month >= 0 ? ` / ${limits.scheduled_posts_month}` : ""}</p>
          <button type="button" disabled={saving} onClick={schedule} className="h-9 px-3 text-[13px] text-white" style={{ background: "#ff642d" }}>
            {saving ? "Scheduling…" : "Schedule"}
          </button>
        </div>
      )}
      {tab === "platforms" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="Supported">{(reports.supported_platforms || []).join(", ") || "instagram, facebook, linkedin"}</Box>
          <Box title="Chrome extension"><CellView cell={reports.chrome_extension as Cell} /></Box>
          <Box title="CSV import"><CellView cell={reports.csv_import as Cell} /></Box>
          <Box title="RSS ideas"><CellView cell={reports.rss_ideas as Cell} /></Box>
          <Box title="TikTok"><CellView cell={reports.tiktok as Cell} /></Box>
          <Box title="Pinterest"><CellView cell={reports.pinterest as Cell} /></Box>
          <Box title="Google Business Profile"><CellView cell={reports.gbp as Cell} /></Box>
          <Box title="YouTube"><CellView cell={reports.youtube as Cell} /></Box>
        </div>
      )}
    </SocialShell>
  );
}
