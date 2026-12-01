import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

const subscriptionInfo = vi.fn();
vi.mock("@/lib/api-client", () => ({
  adminApi: {
    subscriptionInfo: (...args: unknown[]) => subscriptionInfo(...args),
  },
}));

import { SubscriptionInfoPanel } from "./subscription-info-panel";

describe("Subscription Info", () => {
  beforeEach(() => {
    subscriptionInfo.mockReset();
    subscriptionInfo.mockResolvedValue({
      data: {
        data: {
          dataforseo: { configured: false, label: "DataForSEO Labs", hint: "Keys live in server env." },
          seats: { used: 1, limit: 1, status: "not_implemented", label: "Not implemented", hint: "Each signup is its own account." },
          sharing: { mode: "per_account", status: "not_implemented", label: "Not implemented", hint: "Needs team seats." },
          api_units: { status: "not_implemented", label: "Not implemented", hint: "Vendor spend is DataForSEO." },
          platform_usage: [
            { name: "Keyword Overview", used: 0, period: "day" },
            { name: "Keyword Magic Tool", used: 0, period: "day" },
          ],
          plan_catalog: [
            { plan_code: "free", plan_label: "Free", reports_per_day: 10 },
            { plan_code: "pro_monthly", plan_label: "SEO", reports_per_day: 3000 },
          ],
          honesty: "Limits follow each user's plan.",
        },
      },
    });
  });

  it("shows DataForSEO not connected, Free 10/day, and locked seats", async () => {
    render(<SubscriptionInfoPanel />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Subscription Info" })).toBeInTheDocument());
    expect(screen.getByText("Not connected")).toBeInTheDocument();
    expect(screen.getByText("Free")).toBeInTheDocument();
    expect(screen.getByText("10")).toBeInTheDocument();
    expect(screen.getByText("Keyword Overview")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Invite users/ })).not.toBeInTheDocument();
  });
});
