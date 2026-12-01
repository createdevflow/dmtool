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
  ZAxis: () => null,
  CartesianGrid: () => null,
  Tooltip: () => null,
  Legend: () => null,
  ScatterChart: ({ children }: { children: unknown }) => <div>{children as never}</div>,
  Scatter: () => null,
}));

const getOrganicRankings = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getOrganicRankings: (...args: unknown[]) => getOrganicRankings(...args),
  },
}));

import { OrganicRankingsPanel } from "./organic-rankings";

const empty = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, topics: false, export_csv: true, results_per_report: 10 },
    used_today: 0,
    remaining: 10,
    available: false,
    configured: true,
    domain: "example.com",
    reports: {
      overview: {
        keywords: { status: "empty" },
        traffic: { status: "empty" },
        traffic_cost: { status: "empty" },
        branded_traffic: { status: "not_implemented", label: "Not implemented" },
        non_branded_traffic: { status: "not_implemented", label: "Not implemented" },
      },
      trend: { status: "empty", buckets: [] },
      top_keywords: [],
      positions: [],
      competitors: [],
      topics: { locked: true, status: "locked" },
      subdomains: { locked: false, status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, topics: false, export_csv: true, results_per_report: 10 },
    used_today: 1,
    remaining: 9,
    available: true,
    configured: true,
    domain: "example.com",
    reports: {
      overview: {
        keywords: { value: 40, status: "ok" },
        traffic: { value: 1234.5, status: "ok", hint: "Labs ETV" },
        traffic_cost: { value: 88.2, status: "ok" },
        branded_traffic: { status: "not_implemented", label: "Not implemented" },
        non_branded_traffic: { status: "not_implemented", label: "Not implemented" },
      },
      trend: {
        status: "ok",
        hint: "Current Labs snapshot.",
        buckets: [
          { key: "top3", label: "Top 3", count: 7, color: "#f5c400" },
          { key: "4-10", label: "4-10", count: 10, color: "#6c5ce7" },
        ],
      },
      top_keywords: [{ keyword: "buy widgets", volume: 2200, cpc: 1.5, kd: 44, position: 3, intent: "transactional" }],
      positions: [{ keyword: "buy widgets", volume: 2200, cpc: 1.5, kd: 44, position: 3, intent: "transactional" }],
      intent: [{ intent: "transactional", count: 1 }],
      competitors: [{ domain: "rival.com", intersections: 12, organic_etv: 800, organic_count: 20 }],
      honesty: "Estimated from DataForSEO Labs.",
    },
  },
};

describe("Organic Rankings Semrush workspace", () => {
  beforeEach(() => {
    getOrganicRankings.mockReset();
    getOrganicRankings.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Analyze, and honest empty / Not implemented cells", async () => {
    render(<OrganicRankingsPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Organic Rankings/ })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: /Analyze/ })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Pages" })).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.queryByText("Keyword Magic Tool")).not.toBeInTheDocument();
    expect(screen.getByText("Organic Keywords Trend")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Open Top Pages" })).toHaveAttribute("href", "/seo/top-pages");
  });

  it("shows vendor traffic after Analyze and keeps branded traffic unimplemented", async () => {
    getOrganicRankings
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: filled });
    const user = userEvent.setup();
    render(<OrganicRankingsPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Organic Rankings/ })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: /Analyze/ }));
    await waitFor(() => expect(screen.getByText("1.2k")).toBeInTheDocument());
    expect(screen.getByText("buy widgets")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getOrganicRankings.mock.calls.some((c) => (c[2] as any)?.fetch === true)).toBe(true);
  });

  it("opens the Pages tab as a link to Top Pages", async () => {
    const user = userEvent.setup();
    render(<OrganicRankingsPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Organic Rankings/ })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Pages" }));
    expect(screen.getByRole("heading", { name: "Pages" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Open Top Pages" })).toHaveAttribute("href", "/seo/top-pages");
  });
});
