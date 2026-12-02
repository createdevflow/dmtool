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

const getReferringDomains = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getReferringDomains: (...args: unknown[]) => getReferringDomains(...args),
  },
}));

import { ReferringDomainsPanel } from "./referring-domains";

const empty = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, results_per_report: 10, export_csv: false },
    used_today: 0,
    available: false,
    configured: true,
    domain: "example.com",
    reports: {
      total: { status: "empty" },
      referring: [],
      new_lost: [],
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    ...empty.data,
    available: true,
    reports: {
      ...empty.data.reports,
      total: { value: 2, status: "ok" },
      referring: [{ domain: "news.site", rank: 80, backlinks: 3, referring_pages: 2, spam_score: 1, first_seen: "2024-01-01" }],
    },
  },
};

describe("Referring Domains Semrush workspace", () => {
  beforeEach(() => {
    getReferringDomains.mockReset();
    getReferringDomains.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Analyze, FAQ, and honest empty cells", async () => {
    render(<ReferringDomainsPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Referring Domains/ })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Analyze" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is Referring Domains?")).toBeInTheDocument();
    expect(screen.getByText("Not implemented")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
  });

  it("shows a referring row after Analyze", async () => {
    getReferringDomains
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: filled });
    const user = userEvent.setup();
    render(<ReferringDomainsPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Referring Domains/ })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Analyze" }));
    await waitFor(() => expect(screen.getByText("news.site")).toBeInTheDocument());
    expect(getReferringDomains.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
