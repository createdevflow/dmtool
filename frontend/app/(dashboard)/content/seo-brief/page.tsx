"use client";

import { ContentPageShell } from "@/components/content/content-shared";
import { SEOBriefPanel } from "@/components/content/seo-brief";

export default function SEOBriefPage() {
  return (
    <ContentPageShell>
      {(ctx) => <SEOBriefPanel projectId={ctx.projectId} />}
    </ContentPageShell>
  );
}
