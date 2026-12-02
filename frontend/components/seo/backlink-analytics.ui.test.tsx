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

const getBacklinks = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getBacklinks: (...args: unknown[]) => getBacklinks(...args),
  },
}));

import { BacklinkAnalyticsPanel } from "./backlink-analytics";

const empty = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, results_per_report: 10, export_csv: false, network_graph_full: false },
    used_today: 0,
    remaining: 10,
    available: false,
    configured: true,
    domain: "example.com",
    reports: {
      overview: {
        backlinks: { status: "empty" },
        referring_domains: { status: "empty" },
        rank: { status: "empty" },
        spam_score: { status: "empty" },
        broken_backlinks: { status: "empty" },
        referring_ips: { status: "empty" },
      },
      referring: [],
      backlinks: [],
      anchors: [],
      indexed_pages: [],
      competitors: [],
      new_lost: [],
      network_graph: { status: "not_implemented", label: "Not implemented" },
      outbound: { status: "not_implemented", label: "Not implemented" },
      authority_score: { status: "not_implemented", label: "Not implemented" },
      monthly_visits: { status: "not_implemented", label: "Not implemented" },
      toxicity_score: { status: "not_implemented", label: "Not implemented" },
      moz_da: { status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    ...empty.data,
    available: true,
    used_today: 1,
    remaining: 9,
    reports: {
      ...empty.data.reports,
      overview: {
        backlinks: { value: 7, status: "ok" },
        referring_domains: { value: 2, status: "ok" },
        rank: { value: 10, status: "ok" },
        spam_score: { value: 4, status: "ok" },
        broken_backlinks: { status: "empty" },
        referring_ips: { status: "empty" },
      },
      referring: [{ domain: "news.site", rank: 80, backlinks: 3, spam_score: 1 }],
      backlinks: [{ url_from: "https://news.site/a", anchor: "tools", url_to: "https://example.com", rank: 12, dofollow: true }],
    },
  },
};

describe("Backlink Analytics Semrush workspace", () => {
  beforeEach(() => {
    getBacklinks.mockReset();
    getBacklinks.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Analyze, FAQ, and honest empty / Not implemented cells", async () => {
    render(<BacklinkAnalyticsPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Backlink Analytics/ })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Analyze" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is Backlink Analytics?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Overview" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Network Graph" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
  });

  it("shows referring rows after Analyze and keeps proprietary scores unimplemented", async () => {
    getBacklinks
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: filled });
    const user = userEvent.setup();
    render(<BacklinkAnalyticsPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Backlink Analytics/ })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Analyze" }));
    await waitFor(() => expect(screen.getByText("7")).toBeInTheDocument());
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getBacklinks.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
