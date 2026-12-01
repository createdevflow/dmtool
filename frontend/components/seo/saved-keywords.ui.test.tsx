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

const getSavedKeywords = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getSavedKeywords: (...args: unknown[]) => getSavedKeywords(...args),
  },
}));

import { SavedKeywordsPanel } from "./saved-keywords";

const empty = {
  data: {
    limits: { plan_label: "Free", adds_per_day: 10, keywords_per_add: 10, list_capacity: 5000, refreshes_per_month: 0, export_csv: false },
    used_today: 0,
    remaining: 10,
    used_refreshes: 0,
    remaining_refresh: 0,
    available: false,
    configured: true,
    lists: [],
    reports: {
      rows: [],
      volume_chart: [],
      keyword_count: 0,
      total_volume: 0,
      generate_content: { status: "not_implemented", label: "Not implemented" },
      share: { status: "not_implemented", label: "Not implemented" },
      top_competitors: { status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    limits: { plan_label: "SEO", adds_per_day: 3000, keywords_per_add: 30, list_capacity: 5000, refreshes_per_month: 250, export_csv: true },
    used_today: 1,
    remaining: 2999,
    used_refreshes: 0,
    remaining_refresh: 250,
    available: true,
    configured: true,
    list: { id: 7, name: "seo tools", keyword_count: 1 },
    lists: [{ id: 7, name: "seo tools", keyword_count: 1 }],
    reports: {
      rows: [
        {
          keyword: "seo tools",
          tags: ["blog"],
          intent: "commercial",
          volume: 12000,
          kd: 55,
          cpc: 1.2,
          found: true,
          trend: [{ year: 2026, month: 9, volume: 12000 }],
          updated: "2026-12-01",
        },
      ],
      volume_chart: [{ keyword: "seo tools", volume: 12000 }],
      keyword_count: 1,
      total_volume: 12000,
      average_kd: 55,
      generate_content: { status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

describe("Saved Keywords Semrush workspace", () => {
  beforeEach(() => {
    getSavedKeywords.mockReset();
    getSavedKeywords.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Create list, FAQ, and honest empty / Not implemented cells", async () => {
    render(<SavedKeywordsPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Saved Keywords" })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: /^Create list$/ })).toBeDisabled();
    expect(screen.getByRole("button", { name: /^Add keywords$/ })).toBeDisabled();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Your lists" })).toBeInTheDocument();
    expect(screen.getByText("What is Saved Keywords?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: /^Share$/ })).toBeDisabled();
    expect(screen.getByRole("button", { name: /^Export$/ })).toBeDisabled();
    expect(screen.getByRole("button", { name: /^Update metrics$/ })).toBeDisabled();
  });

  it("shows volume graph and table after Add keywords and keeps Generate content unimplemented", async () => {
    getSavedKeywords.mockResolvedValue({ data: empty });
    const user = userEvent.setup();
    render(<SavedKeywordsPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Saved Keywords" })).toBeInTheDocument());
    await user.type(screen.getByPlaceholderText("One keyword per line"), "seo tools");
    getSavedKeywords.mockResolvedValue({ data: filled });
    await user.click(screen.getByRole("button", { name: /^Add keywords$/ }));
    await waitFor(() => expect(screen.getByText("seo tools")).toBeInTheDocument());
    expect(screen.getByRole("heading", { name: "Volume Overview" })).toBeInTheDocument();
    expect(screen.getAllByText("12.0k").length).toBeGreaterThan(0);
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getSavedKeywords.mock.calls.some((c) => (c[1] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
