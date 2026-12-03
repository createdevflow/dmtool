"use client";

import { ContentPageShell } from "@/components/content/content-shared";
import { TopicFinderPanel } from "@/components/content/topic-finder";

export default function TopicFinderPage() {
  return (
    <ContentPageShell>
      {(ctx) => <TopicFinderPanel projectId={ctx.projectId} />}
    </ContentPageShell>
  );
}
