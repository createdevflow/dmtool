import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getContentTemplate = vi.fn();
const saveContentTemplate = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getContentTemplate: (...args: unknown[]) => getContentTemplate(...args),
    saveContentTemplate: (...args: unknown[]) => saveContentTemplate(...args),
  },
}));

import { ContentTemplatePanel } from "./content-template";

const empty = {
  data: {
    limits: { plan_label: "Free", templates_lifetime: 1, keywords_per_template: 10, seo_ideas_per_month: 10, export_doc: false, unlimited: false },
    used_templates: 0,
    remaining_templates: 1,
    used_units: 0,
    remaining_units: 10,
    available: false,
    configured: true,
    keywords: [],
    reports: {
      rivals: [],
      related_keywords: [],
      recommended_length: { status: "empty" },
      readability: { status: "empty" },
      video_usage: { status: "empty" },
      backlink_domains: { status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    ...empty.data,
    keywords: ["seo tools"],
    used_templates: 1,
    used_units: 1,
    available: true,
    reports: {
      ...empty.data.reports,
      rivals: [{ position: 1, title: "Guide", url: "https://ex.com", domain: "ex.com", word_count: 0, fetched: false, has_video: false, keyword_hits: 0 }],
      related_keywords: [{ keyword: "keyword research", volume: 5400, kd: 48 }],
      title_advice: "Include “seo tools” in the title (about 50–60 characters).",
      h1_advice: "Use “seo tools” in the H1.",
      body_advice: "Use “seo tools” at least once in the body.",
    },
  },
};

describe("SEO Content Template Semrush workspace", () => {
  beforeEach(() => {
    getContentTemplate.mockReset();
    getContentTemplate.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Create, FAQ, and honest empty / Not implemented cells", async () => {
    render(<ContentTemplatePanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "SEO Content Template" })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Create" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is SEO Content Template?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
    expect(screen.getByText("Referring domains")).toBeInTheDocument();
  });

  it("shows rivals after Create and keeps referring domains unimplemented", async () => {
    getContentTemplate
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: filled });
    const user = userEvent.setup();
    render(<ContentTemplatePanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "SEO Content Template" })).toBeInTheDocument());
    await user.type(screen.getByPlaceholderText("Target keywords, one per line or comma-separated"), "seo tools");
    await user.click(screen.getByRole("button", { name: "Create" }));
    await waitFor(() => expect(screen.getByText("Guide")).toBeInTheDocument());
    expect(screen.getByText("keyword research")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getContentTemplate.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
