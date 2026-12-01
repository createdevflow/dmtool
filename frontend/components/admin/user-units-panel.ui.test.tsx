import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { UserUnitsPanel } from "./user-units-panel";
import type { AdminUserUnits } from "@/lib/api-client";

const freeUnits: AdminUserUnits = {
  plan_code: "free",
  plan_label: "Free",
  staff_admin: false,
  tools: [
    { name: "Keyword Overview", used: 0, limit: 10, remaining: 10, period: "day" },
    { name: "Keyword Strategy Builder", used: 0, limit: 0, remaining: 0, period: "month" },
  ],
  locked: [
    { key: "invite_users", status: "not_implemented", label: "Not implemented" },
    { key: "buy_seats", status: "not_implemented", label: "Not implemented" },
  ],
  honesty: "Caps follow this user's plan.",
};

describe("UserUnitsPanel", () => {
  it("shows Free 10/day without locked team features", () => {
    render(<UserUnitsPanel units={freeUnits} onAssign={vi.fn()} />);
    expect(screen.getByText("Keyword Overview")).toBeInTheDocument();
    expect(screen.getAllByText("10").length).toBeGreaterThan(0);
    expect(screen.getByText(/does not charge a card/i)).toBeInTheDocument();
    expect(screen.queryByText(/invite users/i)).not.toBeInTheDocument();
    expect(screen.queryByText("Team features")).not.toBeInTheDocument();
  });

  it("submits assign plan", async () => {
    const onAssign = vi.fn().mockResolvedValue(undefined);
    const user = userEvent.setup();
    render(<UserUnitsPanel units={freeUnits} onAssign={onAssign} />);
    await user.selectOptions(screen.getByLabelText("Assign plan"), "pro_monthly");
    await user.click(screen.getByRole("button", { name: "Assign" }));
    expect(onAssign).toHaveBeenCalledWith("pro_monthly");
  });
});
