import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getTopicResearch = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getTopicResearch: (...args: unknown[]) => getTopicResearch(...args),
  },
}));

import { TopicResearchPanel } from "./topic-research";

const empty = {
  data: {
    limits: { plan_label: "Free", searches_lifetime: 2, results_per_report: 10, export_csv: false, unlimited: false },
    used_lifetime: 0,
    remaining: 2,
    available: false,
    configured: true,
    keyword: "",
    reports: {
      subtopics: [],
      headlines: [],
      questions: [],
      related_searches: [],
      total_volume: 0,
      topic_efficiency: { status: "not_implemented", label: "Not implemented" },
      facebook: { status: "not_implemented", label: "Not implemented" },
      trello: { status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    ...empty.data,
    keyword: "seo tools",
    used_lifetime: 1,
    remaining: 1,
    available: true,
    reports: {
      ...empty.data.reports,
      subtopics: [
        { key: "best", label: "best", volume: 880, avg_kd: 21, keyword_n: 1, covered: true, headlines: [{ title: "SEO tools list", url: "https://ex.com", domain: "ex.com", position: 1 }], questions: [], related: [], keywords: ["best seo tools"], efficiency: { status: "not_implemented", label: "Not implemented" } },
      ],
      headlines: [{ title: "SEO tools list", url: "https://ex.com", domain: "ex.com", position: 1 }],
      questions: ["how to use seo tools"],
      related_searches: ["keyword research"],
      total_volume: 880,
    },
  },
};

describe("Topic Research Semrush workspace", () => {
  beforeEach(() => {
    getTopicResearch.mockReset();
    getTopicResearch.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Search, FAQ, and honest empty / Not implemented cells", async () => {
    render(<TopicResearchPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Topic Research" })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Search" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is Topic Research?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Cards" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Explorer" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Overview" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Mind Map" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
    expect(screen.getByRole("heading", { name: "Trello" })).toBeInTheDocument();
  });

  it("shows leftover-word cards after Search and keeps efficiency unimplemented", async () => {
    getTopicResearch
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: filled });
    const user = userEvent.setup();
    render(<TopicResearchPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Topic Research" })).toBeInTheDocument());
    await user.type(screen.getByPlaceholderText("Enter a topic"), "seo tools");
    await user.click(screen.getByRole("button", { name: "Search" }));
    await waitFor(() => expect(screen.getByText("best")).toBeInTheDocument());
    expect(screen.getByText("SEO tools list")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getTopicResearch.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
