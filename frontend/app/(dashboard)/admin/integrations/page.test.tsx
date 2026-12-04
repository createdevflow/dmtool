import { describe, expect, it, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";

vi.mock("next/link", () => ({
  default: ({ href, children, ...rest }: { href: string; children: unknown }) => (
    <a href={href} {...rest}>{children as never}</a>
  ),
}));

const integrationsStatus = vi.fn();
vi.mock("@/lib/api-client", () => ({
  adminApi: {
    integrationsStatus: (...args: unknown[]) => integrationsStatus(...args),
  },
}));

import AdminIntegrationsPage from "./page";

describe("Admin integrations", () => {
  beforeEach(() => {
    integrationsStatus.mockReset();
  });

  it("shows OpenAI and RapidAPI configured flags without keys", async () => {
    integrationsStatus.mockResolvedValue({
      data: {
        data: {
          total_connections: 0,
          active_connections: 0,
          unique_users: 0,
          unique_projects: 0,
          providers: [],
          dataforseo: { configured: true, label: "DataForSEO Labs", hint: "Keys live in server env." },
          openai: { configured: true, label: "OpenAI / LLM", hint: "Keys live in server env." },
          rapidapi: { configured: false, label: "RapidAPI", hint: "Keys live in server env." },
        },
      },
    });
    render(<AdminIntegrationsPage />);
    await waitFor(() => expect(screen.getByText("OpenAI / LLM")).toBeInTheDocument());
    expect(screen.getByText("RapidAPI")).toBeInTheDocument();
    expect(screen.getByText("DataForSEO Labs")).toBeInTheDocument();
    expect(screen.getAllByText("Connected").length).toBeGreaterThanOrEqual(2);
    expect(screen.getByText("Not connected")).toBeInTheDocument();
    expect(screen.queryByText(/sk-/)).not.toBeInTheDocument();
  });
});
