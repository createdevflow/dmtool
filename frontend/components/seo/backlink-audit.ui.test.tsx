import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getBacklinkAudit = vi.fn();
const saveBacklinkAuditCampaign = vi.fn();
const saveBacklinkAuditItem = vi.fn();
const deleteBacklinkAuditItem = vi.fn();
const getBacklinkAuditDisavow = vi.fn();

vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getBacklinkAudit: (...args: unknown[]) => getBacklinkAudit(...args),
    saveBacklinkAuditCampaign: (...args: unknown[]) => saveBacklinkAuditCampaign(...args),
    saveBacklinkAuditItem: (...args: unknown[]) => saveBacklinkAuditItem(...args),
    deleteBacklinkAuditItem: (...args: unknown[]) => deleteBacklinkAuditItem(...args),
    getBacklinkAuditDisavow: (...args: unknown[]) => getBacklinkAuditDisavow(...args),
  },
}));

import { BacklinkAuditPanel } from "./backlink-audit";

const empty = {
  data: {
    limits: { plan_label: "Free", unlimited_run: false, export_csv: false, target_pages: false, lost_found: false },
    used_week: 0,
    available: false,
    configured: true,
    domain: "example.com",
    reports: {
      overview: {
        backlinks: { status: "empty" },
        referring_domains: { status: "empty" },
        rank: { status: "empty" },
        spam_score: { status: "empty" },
        broken_backlinks: { status: "empty" },
      },
      referring: [],
      items: [],
      toxicity_score: { status: "not_implemented", label: "Not implemented" },
      authority_score: { status: "not_implemented", label: "Not implemented" },
      monthly_visits: { status: "not_implemented", label: "Not implemented" },
      gsc: { status: "not_implemented", label: "Not implemented" },
      ga: { status: "not_implemented", label: "Not implemented" },
      majestic: { status: "not_implemented", label: "Not implemented" },
      email: { status: "not_implemented", label: "Not implemented" },
      target_pages_lock: { status: "locked", label: "Upgrade" },
      lost_found_lock: { status: "locked", label: "Upgrade" },
      honesty: "Empty cells stay —.",
    },
  },
};

describe("Backlink Audit Semrush workspace", () => {
  beforeEach(() => {
    getBacklinkAudit.mockReset();
    saveBacklinkAuditCampaign.mockReset();
    getBacklinkAudit.mockResolvedValue({ data: empty });
    saveBacklinkAuditCampaign.mockResolvedValue({ data: { campaign: {} } });
  });

  it("renders chrome, Run audit, FAQ, and honest Not implemented / Upgrade cells", async () => {
    render(<BacklinkAuditPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Backlink Audit/ })).toBeInTheDocument());
    expect(screen.getByRole("button", { name: "Run audit" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is Backlink Audit?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getAllByText("Upgrade").length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Export" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Download disavow.txt" })).toBeInTheDocument();
  });

  it("Run audit saves the campaign then fetches with fetch=1", async () => {
    getBacklinkAudit
      .mockResolvedValueOnce({ data: empty })
      .mockResolvedValueOnce({ data: empty });
    const user = userEvent.setup();
    render(<BacklinkAuditPanel projectId={1} defaultDomain="example.com" />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Backlink Audit/ })).toBeInTheDocument());
    await user.click(screen.getByRole("button", { name: "Run audit" }));
    await waitFor(() => expect(saveBacklinkAuditCampaign).toHaveBeenCalled());
    expect(getBacklinkAudit.mock.calls.some((c) => (c[2] as { fetch?: boolean })?.fetch === true)).toBe(true);
  });
});
