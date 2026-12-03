import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const postContentOptimizer = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    postContentOptimizer: (...args: unknown[]) => postContentOptimizer(...args),
  },
}));

import { ContentOptimizerPanel } from "./optimizer";

describe("Content Optimizer workspace", () => {
  beforeEach(() => {
    postContentOptimizer.mockReset();
    postContentOptimizer.mockResolvedValue({
      data: {
        data: {
          honesty: "Content Score is Semrush's unified 0–100 and stays Not implemented.",
          reports: {
            content_score: { status: "not_implemented", label: "Not implemented" },
            word_count: { status: "ok", value: 8 },
            readability: { status: "ok", value: 70, text: "Flesch" },
            ai_seo: [
              { key: "authorship", label: "Authorship credentials", status: "not_implemented" },
            ],
            seo: [],
            honesty: "Content Score is Semrush's unified 0–100 and stays Not implemented.",
          },
        },
      },
    });
  });

  it("shows Content Score as Not implemented after a check", async () => {
    const user = userEvent.setup();
    render(<ContentOptimizerPanel projectId={1} />);
    await user.type(screen.getByPlaceholderText("Title"), "SEO tools");
    await user.type(screen.getByPlaceholderText("Paste article text"), "SEO tools help writers.");
    await user.click(screen.getByRole("button", { name: "Check content" }));
    await waitFor(() => expect(postContentOptimizer).toHaveBeenCalled());
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByText("8")).toBeInTheDocument();
    expect(screen.getByText(/Authorship credentials/)).toBeInTheDocument();
  });
});
