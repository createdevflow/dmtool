import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getSEOquake = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getSEOquake: (...args: unknown[]) => getSEOquake(...args),
  },
}));

import { SEOquakePanel } from "./seoquake";

const empty = {
  data: {
    limits: { plan_label: "Free", requests_per_day: 10, export_csv: false },
    used_today: 0,
    available: false,
    configured: true,
    url: "https://example.com",
    reports: {
      page: { title: { status: "empty" }, status_code: { status: "empty" }, word_count: { status: "empty" } },
      checks: [],
      density: [],
      links: [],
      h1s: [],
      semrush: {
        semrush_rank: { status: "not_implemented", label: "Not implemented" },
        authority_score: { status: "not_implemented", label: "Not implemented" },
        moz_da: { status: "not_implemented", label: "Not implemented" },
        monthly_visits: { status: "not_implemented", label: "Not implemented" },
      },
      serp_overlay: { status: "not_implemented", label: "Not implemented" },
      seobar: { status: "not_implemented", label: "Not implemented" },
      honesty: "Empty cells stay —.",
    },
  },
};

describe("SEOquake page inspector workspace", () => {
  beforeEach(() => {
    getSEOquake.mockReset();
    getSEOquake.mockResolvedValue({ data: empty });
  });

  it("renders chrome, Inspect, FAQ, and does not claim a Chrome extension", async () => {
    render(<SEOquakePanel projectId={1} defaultDomain="https://example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "SEOquake" })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Inspect" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("Is this the SEOquake extension?")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
  });

  it("shows page title after Inspect and keeps Semrush Rank unimplemented", async () => {
    getSEOquake
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({
        data: {
          ...empty.data,
          available: true,
          reports: {
            ...empty.data.reports,
            page: { title: { text: "Example", status: "ok" }, status_code: { value: 200, status: "ok" }, word_count: { value: 40, status: "ok" } },
            density: [{ word: "example", count: 4, percent: 10 }],
          },
        },
      });
    const user = userEvent.setup();
    render(<SEOquakePanel projectId={1} defaultDomain="https://example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "SEOquake" })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Inspect" }));
    await waitFor(() => expect(screen.getByText("Example")).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Semrush" }));
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(getSEOquake.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
