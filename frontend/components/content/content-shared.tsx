"use client";

import { useEffect, useState, type ReactNode } from "react";
import Link from "next/link";
import { Loader2 } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { FaqBlock } from "@/components/seo/topic-research";

export const ORANGE = "#ff642d";
export const PAGE_BG = "#f4f5f7";

export type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };

export function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(1);
}

export function CellView({ cell }: { cell?: Cell }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400" title={cell.hint}>{cell.label || "Not implemented"}</span>;
  }
  if (cell.text && cell.value == null) return <span>{cell.text}</span>;
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  return <span className="tabular-nums">{fmtNum(cell.value)}{cell.text ? ` ${cell.text}` : ""}</span>;
}

export function Box({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="bg-white border border-slate-200 p-4">
      <h3 className="text-[14px] font-semibold text-slate-800 mb-2">{title}</h3>
      {children}
    </div>
  );
}

export function ContentCrumb({ current }: { current: string }) {
  return (
    <p className="text-[11px] text-slate-400">
      <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
      {" › "}
      <Link href="/content/dashboard" className="hover:text-slate-600">Content</Link>
      {" › "}
      <span className="text-slate-600">{current}</span>
    </p>
  );
}

export function ContentFaq({ items }: { items: { q: string; a: string }[] }) {
  const [openFaq, setOpenFaq] = useState<number | null>(0);
  return <FaqBlock items={items} openFaq={openFaq} setOpenFaq={setOpenFaq} />;
}

export type ContentCtx = {
  projectId?: number;
  project: any;
  projects: any[];
  loading: boolean;
};

export function ContentPageShell({ children }: { children: (ctx: ContentCtx) => ReactNode }) {
  const [projects, setProjects] = useState<any[]>([]);
  const [project, setProject] = useState<any>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const pRes = await dashboardApi.getProjects();
        const allProjects = pRes.data.data ?? [];
        if (cancelled) return;
        setProjects(allProjects);
        if (allProjects.length > 0) {
          let savedProjectId = 0;
          try { savedProjectId = parseInt(localStorage.getItem("dmtool_active_project_id") || "0"); } catch {}
          const selected = allProjects.find((p: any) => p.id === savedProjectId) || allProjects[allProjects.length - 1];
          if (selected) localStorage.setItem("dmtool_active_project_id", selected.id.toString());
          setProject(selected);
        }
      } catch (err) {
        console.error(err);
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => { cancelled = true; };
  }, []);

  if (loading) {
    return (
      <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)] bg-[#f4f5f7] flex items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-slate-300" />
      </div>
    );
  }

  return <>{children({ projectId: project?.id, project, projects, loading: false })}</>;
}
