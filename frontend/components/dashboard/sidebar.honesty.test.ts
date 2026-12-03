import { describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({
  usePathname: () => "/dashboard",
}));

vi.mock("next/link", () => ({
  default: ({ children }: { children: unknown }) => children,
}));

import { navGroups, pathRailId } from "./sidebar";

function hrefs() {
  return navGroups.flatMap((g) => g.sections.flatMap((s) => s.items.map((i) => i.href)));
}

function names() {
  return navGroups.flatMap((g) => g.sections.flatMap((s) => s.items.map((i) => i.name)));
}

function groupHrefs(id: string) {
  const g = navGroups.find((x) => x.id === id);
  return g ? g.sections.flatMap((s) => s.items.map((i) => i.href)) : [];
}

describe("navGroups honesty", () => {
  it("does not list Visual AI or Profile Discovery", () => {
    const all = hrefs();
    expect(all).toContain("/seo/backlinks");
    expect(all).toContain("/seo/ai-visibility");
    expect(all).toContain("/seo/ai-visibility-gap");
    expect(all).toContain("/seo/prompt-research");
    expect(all).toContain("/seo/brand-performance");
    expect(all).toContain("/seo/perception");
    expect(all).toContain("/seo/narrative-drivers");
    expect(all).toContain("/seo/questions");
    expect(all).toContain("/seo/keyword-gap");
    expect(all).toContain("/seo/domain-compare");
    expect(all).toContain("/seo/positioning-map");
    expect(all).toContain("/seo/content-gap");
    expect(all).toContain("/seo/citation-gap");
    expect(all).toContain("/seo/backlink-gap");
    expect(all).toContain("/seo/position-tracking");
    expect(all).toContain("/seo/site-audit");
    expect(all).toContain("/seo/domain-overview");
    expect(all).toContain("/seo/organic-rankings");
    expect(all).toContain("/seo/top-pages");
    expect(all).toContain("/seo/keyword-overview");
    expect(all).toContain("/seo/keyword-magic");
    expect(all).toContain("/seo/keyword-strategy");
    expect(all).toContain("/seo/saved-keywords");
    expect(all).toContain("/seo/topic-research");
    expect(all).toContain("/seo/content-template");
    expect(all).toContain("/seo/seo-writing-assistant");
    expect(all).toContain("/seo/referring-domains");
    expect(all).toContain("/seo/backlink-audit");
    expect(all).toContain("/alerts");
    expect(all).not.toContain("/ai/visual");
    expect(all).not.toContain("/social/competitors");
    expect(all).toContain("/social/dashboard");
    expect(all).toContain("/social/poster");
    expect(all).toContain("/social/tracker");
    expect(all).toContain("/social/content-insights");
    expect(all).toContain("/social/analytics");
    expect(all).toContain("/social/influencer");
    expect(all).toContain("/social/media-monitoring");
    expect(all).toContain("/content/dashboard");
    expect(all).toContain("/content/topic-finder");
    expect(all).toContain("/content/seo-brief");
    expect(all).toContain("/content/ai-article");
    expect(all).toContain("/content/optimizer");
    expect(all).toContain("/content/repurpose");
    expect(all).toContain("/content/my-content");
  });

  it("does not list Semrush-only tools we do not ship", () => {
    const all = names();
    expect(all).toContain("Prompt Research");
    expect(all).toContain("Brand Performance");
    expect(all).toContain("Perception");
    expect(all).toContain("Narrative Drivers");
    expect(all).toContain("Questions");
    expect(all).toContain("Keyword Magic Tool");
    expect(all).not.toContain("Keyword Magic Tool 2.0");
    expect(all).toContain("Keyword Strategy Builder");
    expect(all).toContain("Saved Keywords");
    expect(all).toContain("Keyword Overview");
    expect(all).toContain("Organic Rankings");
    expect(all).toContain("Top Pages");
    expect(all).toContain("Topic Research");
    expect(all).toContain("SEO Content Template");
    expect(all).toContain("SEO Writing Assistant");
    expect(all).toContain("Referring Domains");
    expect(all).toContain("Backlink Audit");
    expect(all).not.toContain("Link Building Tool");
    expect(all).not.toContain("Brand Mentions");
    expect(all).toContain("Social Poster");
    expect(all).toContain("Social Tracker");
    expect(all).toContain("Media Monitoring");
    expect(all).not.toContain("Organic Rankings 2.0");
    expect(all).not.toContain("Local");
    expect(all).not.toContain("AI PR");
    expect(all).not.toContain("Apps");
    expect(all).not.toContain("Traffic & Market");
    expect(all).toContain("Topic Finder");
    expect(all).toContain("AI Article Generator");
    expect(all).toContain("SEO Brief Generator");
    expect(all).toContain("Content Optimizer");
    expect(all).toContain("Content Repurposing");
    expect(all).toContain("My Content");
    expect(all).not.toContain("Content Ideas");
  });

  it("lists AI Visibility toolkit on the AI rail, not SEO", () => {
    const ai = groupHrefs("ai");
    const seo = groupHrefs("seo");
    for (const href of [
      "/seo/ai-visibility",
      "/seo/ai-visibility-gap",
      "/seo/prompt-research",
      "/seo/brand-performance",
      "/seo/perception",
      "/seo/narrative-drivers",
      "/seo/questions",
    ]) {
      expect(ai).toContain(href);
      expect(seo).not.toContain(href);
    }
    expect(ai).toContain("/ai/chat");
    expect(ai).toContain("/ai/content");
    expect(pathRailId("/seo/prompt-research")).toBe("ai");
    expect(pathRailId("/seo/ai-visibility")).toBe("ai");
    expect(pathRailId("/seo/ai-visibility-gap")).toBe("ai");
    expect(pathRailId("/seo/brand-performance")).toBe("ai");
    expect(pathRailId("/seo/site-audit")).toBe("seo");
    expect(pathRailId("/ai/chat")).toBe("ai");
  });

  it("lists Content Toolkit on the Content rail, not SEO", () => {
    const content = groupHrefs("content");
    const seo = groupHrefs("seo");
    for (const href of [
      "/content/dashboard",
      "/content/topic-finder",
      "/content/seo-brief",
      "/content/ai-article",
      "/content/optimizer",
      "/content/repurpose",
      "/content/my-content",
    ]) {
      expect(content).toContain(href);
      expect(seo).not.toContain(href);
    }
    expect(seo).toContain("/seo/topic-research");
    expect(seo).toContain("/seo/content-template");
    expect(pathRailId("/content/topic-finder")).toBe("content");
    expect(pathRailId("/seo/topic-research")).toBe("seo");
  });
});
