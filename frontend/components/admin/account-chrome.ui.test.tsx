import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

import { AccountChrome, AccountFaq } from "./account-chrome";

describe("AccountChrome Semrush admin", () => {
  it("renders User Management chrome with locked Invite, Buy more, and Guests", () => {
    render(
      <AccountChrome title="User Management" subtitle="Accounts" active="users">
        <div>table</div>
      </AccountChrome>,
    );
    expect(screen.getByRole("heading", { name: "User Management" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Invite users/ })).toBeDisabled();
    expect(screen.getByRole("button", { name: /Buy more/ })).toBeDisabled();
    expect(screen.getByText("Guests")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Query Log" })).toHaveAttribute("href", "/admin/query-log");
    expect(screen.getByRole("link", { name: "Activity Log" })).toHaveAttribute("href", "/admin/audit-log");
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
  });

  it("renders FAQ", () => {
    render(<AccountFaq items={[{ q: "What is Query Log?", a: "Stored Search rows." }]} />);
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is Query Log?")).toBeInTheDocument();
  });
});
