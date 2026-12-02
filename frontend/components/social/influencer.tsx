"use client";

import { useEffect, useState } from "react";
import { dashboardApi } from "@/lib/api-client";
import { Box, CellView, SocialShell, type Cell } from "./chrome";

const TABS = [
  { id: "discovery", label: "Discovery" },
  { id: "campaigns", label: "Campaigns" },
  { id: "networks", label: "Networks" },
];

const FAQS = [
  { q: "What is Influencer Analytics?", a: "Semrush Business add-on for finding and tracking influencers on YouTube, Instagram, TikTok, and Twitch." },
  { q: "Why is everything Not implemented?", a: "We have no influencer graph or fit score. We will not invent one." },
  { q: "Which plan unlocks it?", a: "The Advanced analog of Semrush Business shows the workspace. The vendor is still missing, so scores stay Not implemented." },
];

export function SocialInfluencerPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState("discovery");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const load = async () => {
    if (!projectId) { setData(null); setLoading(false); return; }
    setLoading(true);
    try {
      const res = await dashboardApi.getSocialInfluencer(projectId);
      setData(res.data?.data ?? res.data);
    } catch (err) { console.error(err); }
    finally { setLoading(false); }
  };
  useEffect(() => { load(); }, [projectId]);

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};

  return (
    <SocialShell
      title="Influencer Analytics"
      planLabel={limits.plan_label}
      loading={loading}
      message={data?.message}
      tabs={TABS}
      tab={tab}
      onTab={setTab}
      faqs={FAQS}
      openFaq={openFaq}
      setOpenFaq={setOpenFaq}
    >
      {tab === "discovery" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="Discovery"><CellView cell={reports.discovery as Cell} /></Box>
          <Box title="Fit score"><CellView cell={reports.fit_score as Cell} /></Box>
        </div>
      )}
      {tab === "campaigns" && (
        <Box title="Campaigns"><CellView cell={reports.campaigns as Cell} /></Box>
      )}
      {tab === "networks" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="YouTube"><CellView cell={reports.youtube as Cell} /></Box>
          <Box title="Instagram"><CellView cell={reports.instagram as Cell} /></Box>
          <Box title="TikTok"><CellView cell={reports.tiktok as Cell} /></Box>
          <Box title="Twitch"><CellView cell={reports.twitch as Cell} /></Box>
        </div>
      )}
    </SocialShell>
  );
}
