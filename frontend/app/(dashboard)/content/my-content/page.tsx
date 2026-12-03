"use client";

import { ContentPageShell } from "@/components/content/content-shared";
import { MyContentPanel } from "@/components/content/my-content";

export default function MyContentPage() {
  return (
    <ContentPageShell>
      {(ctx) => <MyContentPanel projectId={ctx.projectId} />}
    </ContentPageShell>
  );
}
