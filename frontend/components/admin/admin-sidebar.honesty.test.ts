import { describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({
  usePathname: () => "/admin",
}));

vi.mock("next/link", () => ({
  default: ({ children }: { children: unknown }) => children,
}));

import { adminNavGroups } from "./admin-sidebar";

function hrefs() {
  return adminNavGroups.flatMap((g) => g.items.map((i) => i.href));
}

function names() {
  return adminNavGroups.flatMap((g) => g.items.map((i) => i.name));
}

describe("adminNavGroups staff admin", () => {
  it("lists working Users, Subscription Info, and Query Log", () => {
    expect(hrefs()).toContain("/admin/users");
    expect(hrefs()).toContain("/admin/subscription-info");
    expect(hrefs()).toContain("/admin/query-log");
    expect(names()).toContain("Users");
    expect(names()).toContain("Subscription Info");
    expect(names()).toContain("Query Log");
    expect(names()).not.toContain("Guests");
    expect(names()).not.toContain("Invite users");
  });
});
