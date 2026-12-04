import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

const stats = vi.fn();
vi.mock("@/lib/api-client", () => ({
  adminApi: {
    stats: (...args: unknown[]) => stats(...args),
  },
}));

import AdminRevenuePage from "./page";

const payload = {
  total_users: 4,
  new_users_7d: 0,
  new_users_30d: 0,
  active_subs: 4,
  trialing_subs: 0,
  canceled_subs: 2,
  mrr_cents: 8216,
  mrr_monthly_cents: 5800,
  mrr_yearly_proxy_cents: 2416,
  arr_proxy_cents: 98592,
  revenue_available: true,
  plan_breakdown: { pro_monthly: 2, pro_yearly: 1, free: 1 },
  plan_revenue: [
    {
      plan_code: "free",
      plan_name: "Free",
      count: 1,
      monthly_cents: 0,
      yearly_cents: 0,
      contribution_cents: 0,
    },
    {
      plan_code: "pro_monthly",
      plan_name: "Pro · Monthly",
      count: 2,
      monthly_cents: 4900,
      yearly_cents: 0,
      contribution_cents: 9800,
    },
    {
      plan_code: "pro_yearly",
      plan_name: "Pro · Yearly",
      count: 1,
      monthly_cents: 0,
      yearly_cents: 59000,
      contribution_cents: 4916,
    },
  ],
  user_growth_30d: [],
  recent_activity: [],
  total_projects: 0,
  projects_new_7d: 0,
  projects_new_30d: 0,
  avg_health_score: 0,
  health_breakdown: {},
  goal_breakdown: {},
  feature_adoption: {},
};

describe("Admin revenue", () => {
  beforeEach(() => {
    stats.mockReset();
    stats.mockResolvedValue({ data: { data: payload } });
  });

  it("uses plan-table cents and does not invent $29/$290", async () => {
    render(<AdminRevenuePage />);
    await waitFor(() => expect(screen.getByText("Pro · Monthly")).toBeInTheDocument());
    expect(screen.getByText("2 subscribers × $49/mo")).toBeInTheDocument();
    expect(screen.getByText("1 subscriber × $590/yr (÷12)")).toBeInTheDocument();
    expect(screen.getByText("$98")).toBeInTheDocument();
    expect(screen.queryByText(/pro_monthly × \$29/)).not.toBeInTheDocument();
    expect(screen.queryByText("× $29/mo")).not.toBeInTheDocument();
    expect(screen.queryByText("× $290/yr (÷12)")).not.toBeInTheDocument();
    expect(screen.getByText(/plan-table monthly_cents/)).toBeInTheDocument();
  });
});
