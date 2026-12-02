import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getSemrushRank = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getSemrushRank: (...args: unknown[]) => getSemrushRank(...args),
  },
}));

import { DomainRankPanel } from "./domain-rank";

const empty = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, export_csv: false },
    used_today: 0,
    available: false,
    configured: true,
    domain: "example.com",
    reports: {
      semrush_rank: { status: "not_implemented", label: "Not implemented" },
      authority_score: { status: "not_implemented", label: "Not implemented" },
      moz_da: { status: "not_implemented", label: "Not implemented" },
      monthly_visits: { status: "not_implemented", label: "Not implemented" },
      global_leaderboard: { status: "not_implemented", label: "Not implemented" },
      history: { status: "not_implemented", label: "Not implemented" },
      overview: {
        organic_etv: { status: "empty" },
        organic_count: { status: "empty" },
        traffic_cost: { status: "empty" },
      },
      rows: [],
      competitors: [],
      honesty: "Empty cells stay —.",
    },
  },
};

describe("Domain Rank Semrush workspace", () => {
  beforeEach(() => {
    getSemrushRank.mockReset();
    getSemrushRank.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Analyze, FAQ, and honest Semrush Rank Not implemented", async () => {
    render(<DomainRankPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Domain Rank/ })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Analyze" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("Is this Semrush Rank?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
  });

  it("shows Labs ETV after Analyze and does not invent a Semrush Rank number", async () => {
    getSemrushRank
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({
        data: {
          ...empty.data,
          available: true,
          reports: {
            ...empty.data.reports,
            overview: { organic_etv: { value: 900, status: "ok" }, organic_count: { value: 40, status: "ok" }, traffic_cost: { value: 100, status: "ok" } },
            rows: [{ list_rank: 1, domain: "example.com", organic_etv: 900, organic_count: 40, organic_ok: true }],
          },
        },
      });
    const user = userEvent.setup();
    render(<DomainRankPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Domain Rank/ })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Analyze" }));
    await waitFor(() => expect(screen.getByText("900")).toBeInTheDocument());
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getSemrushRank.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
