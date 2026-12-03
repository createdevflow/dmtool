"use client";

import { ContentPageShell } from "@/components/content/content-shared";
import { ContentOptimizerPanel } from "@/components/content/optimizer";

export default function ContentOptimizerPage() {
  return (
    <ContentPageShell>
      {(ctx) => <ContentOptimizerPanel projectId={ctx.projectId} />}
    </ContentPageShell>
  );
}
