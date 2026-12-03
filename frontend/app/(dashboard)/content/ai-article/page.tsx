"use client";

import { ContentPageShell } from "@/components/content/content-shared";
import { AIArticlePanel } from "@/components/content/ai-article";

export default function AIArticlePage() {
  return (
    <ContentPageShell>
      {(ctx) => <AIArticlePanel projectId={ctx.projectId} />}
    </ContentPageShell>
  );
}
