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
  Legend: () => null,
}));

const getTopPages = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getTopPages: (...args: unknown[]) => getTopPages(...args),
  },
}));

import { TopPagesPanel } from "./top-pages";

const empty = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, results_per_report: 10, export_csv: false, historical: false },
    used_today: 0,
    remaining: 10,
    available: false,
    configured: true,
    domain: "example.com",
    reports: {
      overview: {
        pages: { status: "empty" },
        traffic: { status: "empty" },
        traffic_cost: { status: "empty" },
        cited_pages: { status: "not_implemented", label: "Not implemented" },
      },
      trend: { status: "empty", buckets: [] },
      pages: [],
      historical_trend: { locked: true, status: "locked", label: "Upgrade to unlock" },
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    limits: { plan_label: "SEO", requests_per_day: 3000, results_per_report: 50, export_csv: true, historical: false },
    used_today: 1,
    remaining: 2999,
    available: true,
    configured: true,
    domain: "example.com",
    reports: {
      overview: {
        pages: { value: 12, status: "ok" },
        traffic: { value: 1200, status: "ok", hint: "Labs ETV" },
        traffic_cost: { value: 20, status: "ok" },
        cited_pages: { status: "not_implemented", label: "Not implemented" },
      },
      trend: {
        status: "ok",
        hint: "Current Labs snapshot.",
        buckets: [
          { key: "pages", label: "Organic pages", value: 1, color: "#ff642d" },
          { key: "traffic", label: "Organic traffic", value: 1200, color: "#3d7eff" },
        ],
      },
      pages: [
        {
          url: "https://example.com/buy",
          traffic: 1200,
          traffic_pct: 40,
          keywords: 8,
          traffic_diff: { status: "not_implemented", label: "Not implemented" },
          main_keyword: { status: "not_implemented", label: "Not implemented" },
          referring_domains: { status: "not_implemented", label: "Not implemented" },
          llm_prompts: { status: "not_implemented", label: "Not implemented" },
          intent: { status: "not_implemented", label: "Not implemented" },
          source_organic: true,
        },
      ],
      historical_trend: { locked: true, status: "locked", label: "Upgrade to unlock" },
      honesty: "Estimated from DataForSEO Labs relevant_pages.",
    },
  },
};

describe("Top Pages Semrush workspace", () => {
  beforeEach(() => {
    getTopPages.mockReset();
    getTopPages.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Analyze, FAQ, and honest empty / Not implemented cells", async () => {
    render(<TopPagesPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Top Pages/ })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: /Analyze/ })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is Top Pages?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: /^Export$/ })).toBeDisabled();
    expect(screen.queryByText("Keyword Magic Tool 2.0")).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Pages and traffic trend" })).toBeInTheDocument();
    expect(screen.getByText("Cited Pages")).toBeInTheDocument();
  });

  it("shows vendor traffic after Analyze and keeps traffic difference unimplemented", async () => {
    getTopPages
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: filled });
    const user = userEvent.setup();
    render(<TopPagesPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Top Pages/ })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: /Analyze/ }));
    await waitFor(() => expect(screen.getAllByText("1.2k").length).toBeGreaterThan(0));
    expect(screen.getByText("example.com/buy")).toBeInTheDocument();
    expect(screen.getByText("40.0%")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getTopPages.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
