"use client";

import { ContentPageShell } from "@/components/content/content-shared";
import { ContentDashboardPanel } from "@/components/content/dashboard";

export default function ContentDashboardPage() {
  return (
    <ContentPageShell>
      {(ctx) => <ContentDashboardPanel projectId={ctx.projectId} />}
    </ContentPageShell>
  );
}
