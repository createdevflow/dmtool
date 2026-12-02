"use client";

import { useEffect, useState } from "react";
import { dashboardApi } from "@/lib/api-client";
import { Box, CellView, SocialShell, type Cell } from "./chrome";

const TABS = [
  { id: "mentions", label: "Mentions" },
  { id: "sources", label: "Sources" },
  { id: "sentiment", label: "Sentiment" },
];

const FAQS = [
  { q: "What is Media Monitoring?", a: "Semrush social listening across social, reviews, forums, news, blogs, and podcasts. Business plan, 10 keywords by default." },
  { q: "Why are mentions empty?", a: "We have no listening corpus. Mention volume and sentiment stay Not implemented." },
  { q: "Can I add keywords?", a: "The Advanced analog shows a 10-keyword cap. There is still no feed, so tracking is Not implemented." },
];

export function SocialMediaMonitoringPanel({ projectId }: { projectId?: number }) {
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [tab, setTab] = useState("mentions");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  const load = async () => {
    if (!projectId) { setData(null); setLoading(false); return; }
    setLoading(true);
    try {
      const res = await dashboardApi.getSocialMediaMonitoring(projectId);
      setData(res.data?.data ?? res.data);
    } catch (err) { console.error(err); }
    finally { setLoading(false); }
  };
  useEffect(() => { load(); }, [projectId]);

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};

  return (
    <SocialShell
      title="Media Monitoring"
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
      {tab === "mentions" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="Mentions"><CellView cell={reports.mentions as Cell} /></Box>
          <Box title="Keywords cap"><CellView cell={reports.keywords as Cell} /></Box>
        </div>
      )}
      {tab === "sources" && (
        <div className="grid md:grid-cols-2 gap-3">
          <Box title="Social"><CellView cell={reports.social as Cell} /></Box>
          <Box title="Reviews"><CellView cell={reports.reviews as Cell} /></Box>
          <Box title="Forums"><CellView cell={reports.forums as Cell} /></Box>
          <Box title="News"><CellView cell={reports.news as Cell} /></Box>
          <Box title="Blogs"><CellView cell={reports.blogs as Cell} /></Box>
          <Box title="Podcasts"><CellView cell={reports.podcasts as Cell} /></Box>
        </div>
      )}
      {tab === "sentiment" && (
        <Box title="Sentiment"><CellView cell={reports.sentiment as Cell} /></Box>
      )}
    </SocialShell>
  );
}
