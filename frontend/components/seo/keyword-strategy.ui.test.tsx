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

const getKeywordStrategy = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getKeywordStrategy: (...args: unknown[]) => getKeywordStrategy(...args),
  },
}));

import { KeywordStrategyPanel } from "./keyword-strategy";

const empty = {
  data: {
    limits: { plan_label: "Free", actions_per_month: 0, refreshes_per_month: 0, results_per_list: 0, export_csv: false },
    used_month: 0,
    remaining: 0,
    used_refreshes: 0,
    remaining_refresh: 0,
    available: false,
    configured: true,
    lists: [],
    reports: {
      topics: [],
      pages: [],
      rows: [],
      seed_trend: [],
      total_volume: 0,
      generate_content: { status: "not_implemented", label: "Not implemented" },
      share: { status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

const filled = {
  data: {
    limits: { plan_label: "SEO", actions_per_month: 10, refreshes_per_month: 250, results_per_list: 50, export_csv: true },
    used_month: 1,
    remaining: 9,
    used_refreshes: 0,
    remaining_refresh: 250,
    available: true,
    configured: true,
    keyword: "seo tools",
    list: { id: 7, name: "seo tools", seeds: "seo tools", keyword_count: 2 },
    lists: [{ id: 7, name: "seo tools", seeds: "seo tools", keyword_count: 2 }],
    reports: {
      topics: [
        {
          key: "seed",
          label: "seed",
          volume: 12000,
          pages: [
            {
              key: "seed",
              title: "seo tools",
              kind: "pillar",
              topic: "seed",
              volume: 12000,
              avg_kd: 55,
              intent: "commercial",
              keywords: [{ keyword: "seo tools", volume: 12000, kd: 55, intent: "commercial" }],
            },
          ],
        },
        {
          key: "best",
          label: "best",
          volume: 880,
          pages: [
            {
              key: "best",
              title: "best seo tools",
              kind: "pillar",
              topic: "best",
              volume: 880,
              avg_kd: 21,
              intent: "commercial",
              keywords: [{ keyword: "best seo tools", volume: 880, kd: 21 }],
            },
          ],
        },
      ],
      pages: [
        { key: "seed", title: "seo tools", kind: "pillar", topic: "seed", volume: 12000, avg_kd: 55, intent: "commercial", keywords: [] },
        { key: "best", title: "best seo tools", kind: "pillar", topic: "best", volume: 880, avg_kd: 21, intent: "commercial", keywords: [] },
      ],
      rows: [
        { keyword: "seo tools", intent: "commercial", volume: 12000, kd: 55, topic: "seed", page: "seo tools", page_kind: "pillar" },
        { keyword: "best seo tools", intent: "commercial", volume: 880, kd: 21, topic: "best", page: "best seo tools", page_kind: "pillar" },
      ],
      seed_trend: [{ year: 2026, month: 9, volume: 12000 }],
      total_volume: 12880,
      average_kd: 38,
      generate_content: { status: "not_implemented", label: "Not implemented" },
      share: { status: "not_implemented", label: "Not implemented" },
      honesty: "Estimated from DataForSEO Labs.",
    },
  },
};

describe("Keyword Strategy Builder Semrush workspace", () => {
  beforeEach(() => {
    getKeywordStrategy.mockReset();
    getKeywordStrategy.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Create, lists, FAQ, and honest empty / Not implemented cells", async () => {
    render(<KeywordStrategyPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Keyword Strategy Builder" })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: /^Create$/ })).toBeDisabled();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Your lists" })).toBeInTheDocument();
    expect(screen.getByText("What is Keyword Strategy Builder?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: /^Share$/ })).toBeDisabled();
    expect(screen.getByRole("button", { name: /^Export$/ })).toBeDisabled();
  });

  it("shows topics and graphs after Create and keeps Generate content unimplemented", async () => {
    const paidHome = {
      data: {
        ...empty.data,
        limits: filled.data.limits,
      },
    };
    getKeywordStrategy.mockResolvedValue({ data: paidHome });
    const user = userEvent.setup();
    render(<KeywordStrategyPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Keyword Strategy Builder" })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: /^Create$/ })).toBeEnabled();
    await user.type(screen.getByPlaceholderText("Seed keyword"), "seo tools");
    getKeywordStrategy.mockResolvedValue({ data: filled });
    await user.click(screen.getByRole("button", { name: /^Create$/ }));
    await waitFor(() => expect(screen.getByText("best seo tools")).toBeInTheDocument());
    expect(screen.getByRole("heading", { name: "Topical Overview" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Trend" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Topics and pages" })).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getKeywordStrategy.mock.calls.some((c) => (c[1] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
