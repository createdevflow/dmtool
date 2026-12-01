import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

vi.mock("@/components/ui/toaster", () => ({ toast: vi.fn() }));

const getSEOWritingAssistant = vi.fn();
const saveSWADocument = vi.fn();
const swaRewrite = vi.fn();
vi.mock("@/lib/api-client", () => ({
  dashboardApi: {
    getSEOWritingAssistant: (...args: unknown[]) => getSEOWritingAssistant(...args),
    saveSWADocument: (...args: unknown[]) => saveSWADocument(...args),
    swaRewrite: (...args: unknown[]) => swaRewrite(...args),
  },
}));

import { SEOWritingAssistantPanel } from "./seo-writing-assistant";

const empty = {
  data: {
    limits: { plan_label: "Free", documents_lifetime: 2, smart_writer_words: 500, smart_writer_monthly: false, unlimited_docs: false, plagiarism_implemented: false },
    used_docs: 0,
    remaining_docs: 2,
    used_words: 0,
    remaining_words: 500,
    openai: false,
    documents: [],
    score: {
      originality: { status: "not_implemented", label: "Not implemented" },
      word_count: 0,
      tone: "neutral",
      honesty: "Empty cells stay —.",
    },
    addons: { status: "not_implemented", label: "Not implemented" },
  },
};

describe("SEO Writing Assistant Semrush workspace", () => {
  beforeEach(() => {
    getSEOWritingAssistant.mockReset();
    saveSWADocument.mockReset();
    swaRewrite.mockReset();
    getSEOWritingAssistant.mockResolvedValue({ data: empty });
  });

  it("renders editor, FAQ, and honest originality / add-ons", async () => {
    render(<SEOWritingAssistantPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "SEO Writing Assistant" })).toBeInTheDocument());
    expect(screen.getByPlaceholderText("Title")).toBeInTheDocument();
    expect(screen.getByPlaceholderText("Write your draft here.")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "FAQ" })).toBeInTheDocument();
    expect(screen.getByText("What is SEO Writing Assistant?")).toBeInTheDocument();
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
    expect(screen.getByRole("heading", { name: "Add-ons" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Plagiarism" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Rephrase" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Ask AI" })).toBeInTheDocument();
  });

  it("creates a document without inventing originality", async () => {
    saveSWADocument.mockResolvedValue({
      data: {
        data: {
          ...empty.data,
          used_docs: 1,
          document: { id: 7, title: "Draft", body: "Hello", keywords: "seo tools" },
          score: { ...empty.data.score, word_count: 1 },
          message: "Draft saved.",
        },
      },
    });
    const user = userEvent.setup();
    render(<SEOWritingAssistantPanel projectId={1} />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "SEO Writing Assistant" })).toBeInTheDocument());
    await user.type(screen.getByPlaceholderText("Title"), "Draft");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(saveSWADocument).toHaveBeenCalled());
    expect(screen.getAllByText("Not implemented").length).toBeGreaterThan(0);
  });
});
