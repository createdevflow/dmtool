import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

const queryLog = vi.fn();
vi.mock("@/lib/api-client", () => ({
  adminApi: {
    queryLog: (...args: unknown[]) => queryLog(...args),
  },
}));

import { QueryLogPanel } from "./query-log-panel";

describe("Query Log", () => {
  beforeEach(() => {
    queryLog.mockReset();
  });

  it("renders empty Query Log without inventing rows", async () => {
    queryLog.mockResolvedValue({
      data: { data: { entries: [], total: 0, page: 1, size: 25, honesty: "Empty stays —." } },
    });
    render(<QueryLogPanel />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Query Log" })).toBeInTheDocument());
    expect(screen.getByText(/No matching searches/)).toBeInTheDocument();
    expect(screen.queryByText("best crm")).not.toBeInTheDocument();
    expect(screen.queryByText("Not implemented")).not.toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "FAQ" })).not.toBeInTheDocument();
  });

  it("renders a stored Search row", async () => {
    queryLog.mockResolvedValue({
      data: {
        data: {
          entries: [
            {
              user_id: 2,
              email: "owner@x",
              name: "Owner",
              created_at: "2026-12-01T12:00:00Z",
              query: "best crm",
              report_type: "Keyword Overview",
              database: "United States",
              language: "en",
              device: "desktop",
              historical: { status: "not_implemented", label: "Not implemented" },
            },
          ],
          total: 1,
          page: 1,
          size: 25,
          honesty: "Query Log is stored Search rows.",
        },
      },
    });
    render(<QueryLogPanel />);
    await waitFor(() => expect(screen.getByText("best crm")).toBeInTheDocument());
    expect(screen.getAllByText("Keyword Overview").length).toBeGreaterThan(0);
    expect(screen.getByText("United States")).toBeInTheDocument();
    expect(screen.getByText("owner@x")).toBeInTheDocument();
    expect(screen.queryByText("Historical")).not.toBeInTheDocument();
    expect(screen.queryByText("Not implemented")).not.toBeInTheDocument();
  });

  it("lists billed Search tools in the report-type filter", async () => {
    queryLog.mockResolvedValue({
      data: { data: { entries: [], total: 0, page: 1, size: 25, honesty: "Empty stays —." } },
    });
    render(<QueryLogPanel />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Query Log" })).toBeInTheDocument());
    const select = screen.getByRole("combobox");
    for (const label of [
      "Content Toolkit",
      "Prompt Research",
      "Brand Performance",
      "Social Tracker",
      "SEOquake",
      "Domain Rank",
      "Backlink Analytics",
    ]) {
      expect(select).toHaveTextContent(label);
    }
  });
});
