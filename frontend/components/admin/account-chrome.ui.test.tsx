import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

import { AccountChrome } from "./account-chrome";

describe("AccountChrome staff admin", () => {
  it("renders a working page header without locked Semrush actions", () => {
    render(
      <AccountChrome title="Users" subtitle="Open a user to assign a plan.">
        <div>table</div>
      </AccountChrome>,
    );
    expect(screen.getByRole("heading", { name: "Users" })).toBeInTheDocument();
    expect(screen.getByText("Open a user to assign a plan.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Invite users/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Buy more/ })).not.toBeInTheDocument();
    expect(screen.queryByText("Guests")).not.toBeInTheDocument();
    expect(screen.queryByText("Not implemented")).not.toBeInTheDocument();
  });
});
