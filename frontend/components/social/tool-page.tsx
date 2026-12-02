"use client";

import { useEffect, useState, type ComponentType } from "react";
import { Loader2 } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";

export function SocialToolPage({ Panel }: { Panel: ComponentType<{ projectId?: number }> }) {
  const [project, setProject] = useState<any>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      setLoading(true);
      try {
        const pRes = await dashboardApi.getProjects();
        const allProjects = pRes.data.data ?? [];
        if (!cancelled && allProjects.length > 0) {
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

  return (
    <div className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8">
      <Panel projectId={project?.id} />
    </div>
  );
}
