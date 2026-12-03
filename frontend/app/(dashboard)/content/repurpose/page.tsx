"use client";

import { ContentPageShell } from "@/components/content/content-shared";
import { ContentRepurposePanel } from "@/components/content/repurpose";

export default function ContentRepurposePage() {
  return (
    <ContentPageShell>
      {(ctx) => <ContentRepurposePanel projectId={ctx.projectId} />}
    </ContentPageShell>
  );
}
