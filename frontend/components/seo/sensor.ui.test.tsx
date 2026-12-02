import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getSensor = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getSensor: (...args: unknown[]) => getSensor(...args),
  },
}));

import { SensorPanel } from "./sensor";

const empty = {
  data: {
    limits: { plan_label: "Free", export_csv: false, results_per_report: 10 },
    available: false,
    domain: "example.com",
    reports: {
      market_score: { status: "not_implemented", label: "Not implemented" },
      market_graph: { status: "not_implemented", label: "Not implemented" },
      categories: { status: "not_implemented", label: "Not implemented" },
      other_countries: { status: "not_implemented", label: "Not implemented" },
      deviations: { status: "not_implemented", label: "Not implemented" },
      winners_losers: { status: "not_implemented", label: "Not implemented" },
      personal: {
        score: { status: "not_implemented", label: "Not implemented" },
        tracked: { status: "empty" },
        ranked: { status: "empty" },
        avg_position: { status: "empty" },
        visibility: { status: "empty" },
        buckets: {},
        keywords: [],
      },
      honesty: "Empty cells stay —.",
    },
  },
};

describe("Sensor Semrush workspace", () => {
  beforeEach(() => {
    getSensor.mockReset();
    getSensor.mockResolvedValue({ data: empty });
  });

  it("renders chrome, FAQ, and honest Not implemented market score", async () => {
    render(<SensorPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Sensor" })).toBeInTheDocument());
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is Sensor?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Overview" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Personal Score" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
  });

  it("shows tracked keywords on Personal Score without inventing a 0–10", async () => {
    getSensor.mockResolvedValue({
      data: {
        ...empty.data,
        available: true,
        reports: {
          ...empty.data.reports,
          personal: {
            ...empty.data.reports.personal,
            tracked: { value: 2, status: "ok" },
            ranked: { value: 1, status: "ok" },
            keywords: [{ keyword: "seo tools", position: 4, url: "https://example.com", change: { status: "empty" } }],
          },
        },
      },
    });
    const user = userEvent.setup();
    render(<SensorPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Sensor" })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Personal Score" }));
    await waitFor(() => expect(screen.getByText("seo tools")).toBeInTheDocument());
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
  });
});
