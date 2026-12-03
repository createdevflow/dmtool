import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getTopicFinder = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getTopicFinder: (...args: unknown[]) => getTopicFinder(...args),
  },
}));

import { TopicFinderPanel } from "./topic-finder";

describe("Topic Finder workspace", () => {
  beforeEach(() => {
    getTopicFinder.mockReset();
    getTopicFinder.mockResolvedValue({
      data: {
        data: {
          available: true,
          keyword: "project management",
          reports: {
            keyword_count: { status: "ok", value: 2 },
            total_volume: { status: "ok", value: 1800 },
            avg_kd: { status: "ok", value: 35 },
            intent: { status: "ok", text: "informational" },
            rotation: { status: "not_implemented", label: "Not implemented" },
            topics: [
              {
                key: "software",
                label: "software",
                keyword_n: 1,
                volume: 1000,
                avg_kd: 40,
                why_works: { status: "not_implemented", label: "Not implemented" },
                opportunity: { status: "not_implemented", label: "Not implemented" },
              },
            ],
            titles: [{ position: 1, title: "Agile project management" }],
            honesty: "Topic Rotation stays Not implemented.",
          },
        },
      },
    });
  });

  it("renders leftover topics and keeps Topic Rotation Not implemented", async () => {
    render(<TopicFinderPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: /Topic Finder/ })).toBeInTheDocument());
    expect(screen.getByText("software")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByText("Agile project management")).toBeInTheDocument();
    expect(screen.queryByText("low-hanging fruit")).not.toBeInTheDocument();
  });
});
