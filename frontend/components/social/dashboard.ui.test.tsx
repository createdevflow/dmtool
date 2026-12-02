import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getSocialDashboard = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getSocialDashboard: (...args: unknown[]) => getSocialDashboard(...args),
  },
}));

import { SocialDashboardPanel } from "./dashboard";

const empty = {
  data: {
    limits: { plan_label: "Free", export_csv: false },
    available: false,
    message: "Connect Meta or LinkedIn.",
    reports: {
      audience: { status: "empty" },
      engagement: { status: "empty" },
      impressions: { status: "empty" },
      scheduled_this_month: { status: "empty" },
      ai_posting_tips: { status: "not_implemented", label: "Not implemented" },
      best_time: { status: "empty" },
      platforms: [],
      history: [],
      honesty: "Empty cells stay —.",
    },
  },
};

describe("Social Dashboard workspace", () => {
  beforeEach(() => {
    getSocialDashboard.mockReset();
    getSocialDashboard.mockResolvedValue({ data: empty });
  });

  it("renders chrome, FAQ, and honest Not implemented AI tips", async () => {
    render(<SocialDashboardPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Dashboard" })).toBeInTheDocument());
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is Social Dashboard?")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
  });

  it("shows live audience without inventing tips", async () => {
    getSocialDashboard.mockResolvedValue({
      data: {
        ...empty.data,
        available: true,
        reports: {
          ...empty.data.reports,
          audience: { value: 40, status: "ok" },
        },
      },
    });
    render(<SocialDashboardPanel projectId={1} />);
    await waitFor(() => expect(screen.getByText("40")).toBeInTheDocument());
    const user = await import("@testing-library/user-event").then((m) => m.default.setup());
    await user.click(screen.getByRole("button", { name: "Posting tips" }));
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
  });
});
