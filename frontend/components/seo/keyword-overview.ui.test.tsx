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

const getKeywordOverview = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getKeywordOverview: (...args: unknown[]) => getKeywordOverview(...args),
  },
}));

import { KeywordOverviewPanel } from "./keyword-overview";

const empty = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, bulk_max: 10, historical: false, export_csv: true, personalized: false },
    used_today: 0,
    remaining: 10,
    available: false,
    configured: true,
    keyword: "",
    reports: {
      overview: {
        volume: { status: "empty" },
        global_volume: { status: "not_implemented", label: "Not implemented" },
        kd: { status: "empty" },
        intent: { status: "empty" },
        cpc: { status: "empty" },
        competitive_density: { status: "empty" },
        results: { status: "empty" },
        pkd: { status: "not_implemented", label: "Not implemented" },
        potential_traffic: { status: "not_implemented", label: "Not implemented" },
        topical_authority: { status: "not_implemented", label: "Not implemented" },
        potential_position: { status: "not_implemented", label: "Not implemented" },
      },
      trend: [],
      serp_features: [],
      variations: [],
      questions: [],
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, bulk_max: 10, historical: false, export_csv: true, personalized: false },
    used_today: 1,
    remaining: 9,
    available: true,
    configured: true,
    keyword: "buy widgets",
    reports: {
      overview: {
        volume: { value: 2200, status: "ok" },
        global_volume: { status: "not_implemented", label: "Not implemented" },
        kd: { value: 44, status: "ok" },
        intent: { text: "commercial", status: "ok" },
        cpc: { value: 1.5, status: "ok" },
        competitive_density: { value: 0.42, status: "ok" },
        results: { value: 1850000000, status: "ok" },
        pkd: { status: "not_implemented", label: "Not implemented" },
        potential_traffic: { status: "not_implemented", label: "Not implemented" },
        topical_authority: { status: "not_implemented", label: "Not implemented" },
        potential_position: { status: "not_implemented", label: "Not implemented" },
      },
      trend: [
        { year: 2026, month: 8, volume: 1900 },
        { year: 2026, month: 9, volume: 2100 },
      ],
      serp_features: ["organic", "people_also_ask"],
      variations: [{ keyword: "best widgets", search_volume: 800, kd: 30, cpc: 1.1 }],
      questions: [{ keyword: "how to buy widgets", search_volume: 200, kd: 12, cpc: 0.4 }],
      honesty: "Estimated from DataForSEO Labs.",
    },
  },
};

describe("Keyword Overview Semrush workspace", () => {
  beforeEach(() => {
    getKeywordOverview.mockReset();
    getKeywordOverview.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Search, FAQ, and honest empty / Not implemented cells", async () => {
    render(<KeywordOverviewPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Keyword Overview/ })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Search" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What does Volume mean?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByText("Keyword Variations")).toBeInTheDocument();
    expect(screen.getByText("Questions")).toBeInTheDocument();
    expect(screen.getByText("SERP Analysis")).toBeInTheDocument();
    expect(screen.queryByText("Keyword Magic Tool")).not.toBeInTheDocument();
    expect(screen.getByText("Trend")).toBeInTheDocument();
  });

  it("shows vendor volume after Search and keeps PKD unimplemented", async () => {
    getKeywordOverview
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: filled });
    const user = userEvent.setup();
    render(<KeywordOverviewPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Keyword Overview/ })).toBeInTheDocument());
    await user.type(screen.getByPlaceholderText("Enter a keyword"), "buy widgets");
    await user.click(screen.getByRole("button", { name: "Search" }));
    await waitFor(() => expect(screen.getByText("2.2k")).toBeInTheDocument());
    expect(screen.getByText("1.9B")).toBeInTheDocument();
    expect(screen.getByText("best widgets")).toBeInTheDocument();
    expect(screen.getByText("how to buy widgets")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getKeywordOverview.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });

  it("opens Bulk Analysis without inventing rows", async () => {
    const user = userEvent.setup();
    render(<KeywordOverviewPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Keyword Overview/ })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Bulk Analysis" }));
    expect(screen.getByText(/Local city metrics are not available/)).toBeInTheDocument();
    expect(screen.getByPlaceholderText(/One keyword per line/)).toBeInTheDocument();
  });
});
