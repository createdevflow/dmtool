import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

vi.mock("recharts", () => ({
  ResponsiveContainer: ({ children }: { children: unknown }) => <div data-testid="chart">{children as never}</div>,
  BarChart: ({ children }: { children: unknown }) => <div>{children as never}</div>,
  Bar: () => null,
  XAxis: () => null,
  YAxis: () => null,
  CartesianGrid: () => null,
  Tooltip: () => null,
}));

const getKeywordMagic = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getKeywordMagic: (...args: unknown[]) => getKeywordMagic(...args),
  },
}));

import { KeywordMagicPanel } from "./keyword-magic";

const empty = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, seeds_per_hour: 10, results_per_report: 10, export_csv: false, personalized: false },
    used_today: 0,
    remaining: 10,
    used_hour: 0,
    remaining_hour: 10,
    available: false,
    configured: true,
    keyword: "",
    reports: {
      rows: [],
      groups: [],
      seed_trend: [],
      total_volume: 0,
      pkd: { status: "not_implemented", label: "Not implemented" },
      potential_traffic: { status: "not_implemented", label: "Not implemented" },
      related_percent: { status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, seeds_per_hour: 10, results_per_report: 10, export_csv: false, personalized: false },
    used_today: 1,
    remaining: 9,
    used_hour: 1,
    remaining_hour: 9,
    available: true,
    configured: true,
    keyword: "seo tools",
    reports: {
      rows: [
        { keyword: "seo tools", intent: "commercial", volume: 12000, kd: 55, cpc: 2.1, competition: 0.4, results: 0, trend: [{ year: 2026, month: 9, volume: 12000 }], group: "seed", subgroup: "", broad: true, phrase: true, exact: true, related: false, question: false, is_seed: true },
        { keyword: "best seo tools", intent: "commercial", volume: 880, kd: 21, cpc: 1.1, competition: 0.3, results: 0, trend: [], group: "best", subgroup: "", broad: true, phrase: true, exact: true, related: false, question: false, is_seed: false },
        { keyword: "how to use seo tools", intent: "informational", volume: 200, kd: 12, cpc: 0.4, competition: 0.1, results: 0, trend: [], group: "how", subgroup: "to", broad: true, phrase: true, exact: false, related: false, question: true, is_seed: false },
        { keyword: "keyword research", intent: "informational", volume: 5400, kd: 48, cpc: 1.8, competition: 0.5, results: 0, trend: [], group: "keyword", subgroup: "research", broad: false, phrase: false, exact: false, related: true, question: false, is_seed: false },
      ],
      groups: [
        { key: "keyword", label: "keyword", count: 1, volume: 5400, children: [{ key: "keyword/research", label: "research", count: 1, volume: 5400, parent: "keyword" }] },
        { key: "best", label: "best", count: 1, volume: 880, children: [] },
        { key: "how", label: "how", count: 1, volume: 200, children: [{ key: "how/to", label: "to", count: 1, volume: 200, parent: "how" }] },
        { key: "seed", label: "seed", count: 1, volume: 12000, children: [] },
      ],
      seed_trend: [{ year: 2026, month: 9, volume: 12000 }],
      total_volume: 18480,
      average_kd: 34,
      pkd: { status: "not_implemented", label: "Not implemented" },
      potential_traffic: { status: "not_implemented", label: "Not implemented" },
      related_percent: { status: "not_implemented", label: "Not implemented" },
      honesty: "Estimated from DataForSEO Labs.",
    },
  },
};

describe("Keyword Magic Tool Semrush workspace", () => {
  beforeEach(() => {
    getKeywordMagic.mockReset();
    getKeywordMagic.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Search, groups, FAQ, and honest empty / Not implemented cells", async () => {
    render(<KeywordMagicPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Keyword Magic Tool" })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Search" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Groups" })).toBeInTheDocument();
    expect(screen.getByText("What is Keyword Magic Tool?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByText("Broad")).toBeInTheDocument();
    expect(screen.getByText("Phrase")).toBeInTheDocument();
    expect(screen.getByText("Exact")).toBeInTheDocument();
    expect(screen.getByText("Related")).toBeInTheDocument();
    expect(screen.getByText("Questions")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Trend" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Keyword Magic Tool 2.0" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
  });

  it("shows vendor rows after Search and keeps PKD unimplemented", async () => {
    getKeywordMagic
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: filled });
    const user = userEvent.setup();
    render(<KeywordMagicPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Keyword Magic Tool" })).toBeInTheDocument());
    await user.type(screen.getByPlaceholderText("Enter a keyword"), "seo tools");
    await user.click(screen.getByRole("button", { name: "Search" }));
    await waitFor(() => expect(screen.getByText("best seo tools")).toBeInTheDocument());
    expect(screen.getByText("12.0k")).toBeInTheDocument();
    expect(screen.getByText("keyword research")).toBeInTheDocument();
    expect(screen.getByText("how to use seo tools")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getKeywordMagic.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });

  it("filters Questions without inventing rows", async () => {
    getKeywordMagic.mockResolvedValue({ data: filled });
    const user = userEvent.setup();
    render(<KeywordMagicPanel projectId={1} />);
    await waitFor(() => expect(screen.getByText("best seo tools")).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Questions" }));
    expect(screen.getByText("how to use seo tools")).toBeInTheDocument();
    expect(screen.queryByText("best seo tools")).not.toBeInTheDocument();
    expect(screen.queryByText("keyword research")).not.toBeInTheDocument();
  });
});
