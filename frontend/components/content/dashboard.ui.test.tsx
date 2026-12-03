import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getContentDashboard = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getContentDashboard: (...args: unknown[]) => getContentDashboard(...args),
  },
}));

import { ContentDashboardPanel } from "./dashboard";

const empty = {
  data: {
    limits: { plan_label: "Free", export_csv: false },
    drafts: [],
    honesty: "Create / Optimize / Repurpose are the Semrush Content Dashboard cards.",
  },
};

describe("Content Dashboard workspace", () => {
  beforeEach(() => {
    getContentDashboard.mockReset();
    getContentDashboard.mockResolvedValue({ data: empty });
  });

  it("renders hub cards and empty drafts as —", async () => {
    render(<ContentDashboardPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Content Dashboard" })).toBeInTheDocument());
    expect(screen.getByRole("link", { name: /Create content/ })).toHaveAttribute("href", "/content/ai-article");
    expect(screen.getByRole("link", { name: /Optimize existing article/ })).toHaveAttribute("href", "/content/optimizer");
    expect(screen.getByRole("link", { name: /Repurpose article/ })).toHaveAttribute("href", "/content/repurpose");
    expect(screen.getByText("—")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("Is this SEO Content Ideas?")).toBeInTheDocument();
  });
});
