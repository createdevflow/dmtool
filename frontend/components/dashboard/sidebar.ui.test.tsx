import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import * as React from "react";

vi.mock("next/navigation", () => ({
  usePathname: () => "/seo/site-audit",
}));

vi.mock("next/link", () => ({
  default: ({
    children,
    href,
    ...props
  }: {
    children: React.ReactNode;
    href: string;
    onClick?: () => void;
    className?: string;
  }) => (
    <a href={href} {...props}>
      {children}
    </a>
  ),
}));

import { Sidebar } from "./sidebar";
import { SidebarDrawerProvider } from "./sidebar-drawer-context";

function renderNav() {
  return render(
    <SidebarDrawerProvider>
      <Sidebar />
    </SidebarDrawerProvider>
  );
}

describe("Semrush two-pane user nav", () => {
  it("shows SEO tools for /seo/site-audit and omits ModeSwitcher", () => {
    renderNav();

    expect(screen.getByRole("heading", { name: "SEO" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Site Audit" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Position Tracking" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Home" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "SEO" })).toBeInTheDocument();
    expect(screen.queryByRole("radiogroup", { name: "Dashboard mode" })).not.toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Organic Rankings" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Top Pages" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Keyword Magic Tool" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Keyword Strategy Builder" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Saved Keywords" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Topic Research" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "SEO Content Template" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "SEO Writing Assistant" })).toBeInTheDocument();
    expect(screen.queryByText("Keyword Magic Tool 2.0")).not.toBeInTheDocument();
    expect(screen.queryByText("Search")).not.toBeInTheDocument();
    expect(screen.queryByText("Combined")).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Prompt Research" })).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "AI Visibility", exact: true })).not.toBeInTheDocument();
  });

  it("switches the tool list when a rail is clicked", async () => {
    const user = userEvent.setup();
    renderNav();

    await user.click(screen.getByRole("button", { name: "Social" }));
    expect(screen.getByRole("heading", { name: "Social" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Profile Analyzer" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Site Audit" })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "AI" }));
    expect(screen.getByRole("heading", { name: "AI" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "AI Chat Assistant" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Content Generator" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "AI Visibility", exact: true })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "AI Visibility Gap", exact: true })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Prompt Research" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Brand Performance" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Perception" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Narrative Drivers" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Questions" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Site Audit" })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Content" }));
    expect(screen.getByRole("heading", { name: "Content" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Topic Finder" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "SEO Brief Generator" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "AI Article Generator" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Content Optimizer" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Content Repurposing" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "My Content" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Site Audit" })).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Topic Research" })).not.toBeInTheDocument();
  });
});
