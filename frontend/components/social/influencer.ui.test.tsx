import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

const getSocialInfluencer = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getSocialInfluencer: (...args: unknown[]) => getSocialInfluencer(...args),
  },
}));

import { SocialInfluencerPanel } from "./influencer";

describe("Influencer Analytics workspace", () => {
  beforeEach(() => {
    getSocialInfluencer.mockReset();
    getSocialInfluencer.mockResolvedValue({
      data: {
        limits: { plan_label: "Free" },
        available: false,
        message: "Influencer Analytics has no vendor.",
        reports: {
          discovery: { status: "locked", label: "Locked" },
          campaigns: { status: "locked", label: "Locked" },
          youtube: { status: "not_implemented", label: "Not implemented" },
          instagram: { status: "not_implemented", label: "Not implemented" },
          tiktok: { status: "not_implemented", label: "Not implemented" },
          twitch: { status: "not_implemented", label: "Not implemented" },
          fit_score: { status: "not_implemented", label: "Not implemented" },
        },
      },
    });
  });

  it("does not invent a fit score", async () => {
    render(<SocialInfluencerPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "Influencer Analytics" })).toBeInTheDocument());
    expect(screen.getByText("What is Influencer Analytics?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByText("Locked")).toBeInTheDocument();
  });
});
