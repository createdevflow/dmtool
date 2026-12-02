"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Download, Globe, Loader2, Lock, Search } from "lucide-react";
import { dashboardApi } from "@/lib/api-client";
import { toast } from "@/components/ui/toaster";
import { FaqBlock } from "./topic-research";

const ORANGE = "#ff642d";
const PAGE_BG = "#f4f5f7";

type Cell = { value?: number | null; text?: string; status?: string; label?: string; hint?: string };
type ListTab = "all" | "whitelist" | "remove" | "disavow";

const FAQS = [
  { q: "What is Backlink Audit?", a: "A campaign for your domain using the DataForSEO Backlinks index. It is not Semrush Toxicity Score and not a Google Disavow upload." },
  { q: "Why is Toxicity Score Not implemented?", a: "Toxicity Score is Semrush proprietary. We show vendor spam_score and do not invent a composite." },
  { q: "Are whitelist / remove / disavow sent to Google?", a: "No. Those lists stay in this account. Download disavow.txt is a local file. Google Search Console upload stays Not implemented." },
  { q: "Can I email webmasters?", a: "Removal email (Gmail/Outlook) stays Not implemented." },
  { q: "How often can I re-run?", a: "Free can re-run once per 7 days. SEO, Pro+, and Advanced are unlimited. Results still cache 24 hours." },
  { q: "What are Target Pages and Lost & Found?", a: "Paid-only, matching Semrush. Free shows Upgrade. Paid shows DataForSEO indexed pages and new/lost months." },
  { q: "Does opening this page spend credits?", a: "No. GET is cache-only. Run audit spends a re-run even when a 24-hour cache is returned." },
];

function fmtNum(n: unknown): string {
  const v = Number(n);
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 1_000_000) return `${(v / 1_000_000).toFixed(1)}M`;
  if (Math.abs(v) >= 1_000) return `${(v / 1_000).toFixed(1)}k`;
  return Number.isInteger(v) ? v.toLocaleString() : v.toFixed(0);
}

function CellView({ cell }: { cell?: Cell }) {
  if (!cell || cell.status === "empty") return <span className="text-slate-400">—</span>;
  if (cell.status === "not_implemented" || cell.status === "locked") {
    return <span className="text-[12px] text-slate-400">{cell.label || "Not implemented"}</span>;
  }
  if (cell.text) return <span>{cell.text}</span>;
  if (cell.value == null) return <span className="text-slate-400">—</span>;
  return <span className="tabular-nums">{fmtNum(cell.value)}</span>;
}

export function BacklinkAuditPanel({
  projectId,
  defaultDomain,
}: {
  projectId?: number;
  defaultDomain?: string;
  projects?: any[];
  project?: any;
  onProjectChange?: (p: any) => void;
}) {
  const [domain, setDomain] = useState(defaultDomain || "");
  const [brand, setBrand] = useState("");
  const [scope, setScope] = useState("root");
  const [data, setData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [searching, setSearching] = useState(false);
  const [listTab, setListTab] = useState<ListTab>("all");
  const [openFaq, setOpenFaq] = useState<number | null>(0);

  useEffect(() => {
    if (defaultDomain && !domain) setDomain(defaultDomain);
  }, [defaultDomain, domain]);

  const load = async () => {
    if (!projectId) {
      setData(null);
      setLoading(false);
      return;
    }
    setLoading(true);
    try {
      const res = await dashboardApi.getBacklinkAudit(projectId, domain.trim() || defaultDomain, {});
      const payload = res.data?.data ?? res.data;
      setData(payload);
      const camp = payload?.reports?.campaign;
      if (camp?.brand_name) setBrand(camp.brand_name);
      if (camp?.scope) setScope(camp.scope);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, [projectId]);

  const runAudit = async () => {
    if (!projectId) return;
    setSearching(true);
    try {
      await dashboardApi.saveBacklinkAuditCampaign({
        project_id: projectId,
        domain: domain.trim() || defaultDomain,
        scope,
        brand_name: brand.trim(),
      });
      const res = await dashboardApi.getBacklinkAudit(projectId, domain.trim() || defaultDomain, { fetch: true });
      setData(res.data?.data ?? res.data);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Run audit failed.");
    } finally {
      setSearching(false);
    }
  };

  const saveItem = async (kind: "whitelist" | "remove" | "disavow", target: string, sourceUrl?: string, anchor?: string) => {
    if (!projectId || !target) return;
    try {
      const res = await dashboardApi.saveBacklinkAuditItem({
        project_id: projectId,
        domain: data?.domain || domain,
        kind,
        scope: "url",
        target,
        source_url: sourceUrl || "",
        anchor: anchor || "",
      });
      const items = res.data?.data?.items ?? res.data?.items;
      if (items) setData((prev: any) => ({ ...prev, reports: { ...prev?.reports, items } }));
      toast(`Saved to ${kind}. Local list only.`);
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Could not save.");
    }
  };

  const removeItem = async (id: number) => {
    try {
      await dashboardApi.deleteBacklinkAuditItem(id);
      setData((prev: any) => ({
        ...prev,
        reports: { ...prev?.reports, items: (prev?.reports?.items ?? []).filter((it: any) => it.id !== id) },
      }));
    } catch (err: any) {
      toast(err?.response?.data?.error?.message || "Could not delete.");
    }
  };

  const downloadDisavow = async () => {
    if (!projectId) return;
    try {
      const res = await dashboardApi.getBacklinkAuditDisavow(projectId, data?.domain || domain);
      const blob = new Blob([res.data], { type: "text/plain" });
      const a = document.createElement("a");
      a.href = URL.createObjectURL(blob);
      a.download = `disavow-${data?.domain || "export"}.txt`;
      a.click();
    } catch {
      toast("Could not download disavow.txt.");
    }
  };

  const limits = data?.limits ?? {};
  const reports = data?.reports ?? {};
  const overview = reports.overview ?? {};
  const honesty = reports.honesty || data?.message || "";
  const host = data?.domain || domain.replace(/^https?:\/\//, "").replace(/\/.*$/, "") || "—";
  const referring: any[] = reports.referring ?? [];
  const items: any[] = reports.items ?? [];
  const listItems = listTab === "all" ? items : items.filter((it) => it.kind === listTab);

  const exportCSV = () => {
    if (!limits.export_csv) {
      toast("Export is not included on Free.");
      return;
    }
    if (!referring.length) {
      toast("No rows to export yet.");
      return;
    }
    const header = "domain,rank,backlinks,spam_score";
    const lines = referring.map((r) => [r.domain, r.rank, r.backlinks, r.spam_score].map((x) => `"${String(x ?? "").replace(/"/g, '""')}"`).join(","));
    const blob = new Blob([[header, ...lines].join("\n")], { type: "text/csv" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = `backlink-audit-${host || "export"}.csv`;
    a.click();
  };

  if (loading) {
    return (
      <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center" style={{ background: PAGE_BG }}>
        <Loader2 className="w-8 h-8 animate-spin text-slate-300" />
      </div>
    );
  }

  return (
    <div className="min-h-[calc(100vh-4rem)]" style={{ background: PAGE_BG }}>
      <div className="sticky top-0 z-20 bg-white border-b border-slate-200">
        <form
          className="flex flex-wrap items-center gap-2 px-4 py-2.5 border-b border-slate-100"
          onSubmit={(e) => { e.preventDefault(); runAudit(); }}
        >
          <div className="relative flex-1 min-w-[220px] max-w-xl">
            <Globe className="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
            <input
              value={domain}
              onChange={(e) => setDomain(e.target.value)}
              placeholder="yourdomain.com"
              className="w-full h-9 pl-8 pr-3 text-[13px] border border-slate-200 bg-white rounded-sm"
            />
          </div>
          <select
            value={scope}
            onChange={(e) => setScope(e.target.value)}
            className="h-9 px-2 text-[12px] border border-slate-200 bg-white text-slate-700 rounded-sm"
          >
            <option value="root">Root domain</option>
            <option value="subdomain">Subdomain</option>
          </select>
          <input
            value={brand}
            onChange={(e) => setBrand(e.target.value)}
            placeholder="Brand name (optional)"
            className="h-9 px-2 text-[12px] border border-slate-200 bg-white rounded-sm w-44"
          />
          <button
            type="submit"
            disabled={searching || !projectId}
            className="inline-flex h-9 items-center gap-1.5 px-4 text-[12px] font-semibold text-white disabled:opacity-60 rounded-sm"
            style={{ background: ORANGE }}
          >
            {searching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
            Run audit
          </button>
        </form>

        <div className="px-4 pt-3 pb-3">
          <p className="text-[11px] text-slate-400">
            <Link href="/dashboard" className="hover:text-slate-600">Home</Link>
            {" › "}SEO{" › "}Link Building{" › "}
            <span className="text-slate-600">Backlink Audit</span>
          </p>
          <div className="mt-1 flex flex-wrap items-center gap-2">
            <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">
              Backlink Audit{host && host !== "—" ? `: ${host}` : ""}
            </h1>
            {limits.plan_label ? (
              <span className="h-5 px-1.5 inline-flex items-center text-[10px] font-semibold uppercase tracking-wide bg-slate-100 text-slate-600">
                {limits.plan_label}
              </span>
            ) : null}
            <span className="text-[11px] text-slate-400">
              {limits.unlimited_run ? "Unlimited re-runs" : `${data?.used_week ?? 0}/1 this week`}
            </span>
            <button
              type="button"
              onClick={exportCSV}
              disabled={!limits.export_csv}
              className="ml-auto inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-50 rounded-sm"
            >
              <Download className="w-3.5 h-3.5" /> Export
            </button>
            <button
              type="button"
              onClick={downloadDisavow}
              className="inline-flex h-8 items-center gap-1.5 px-2.5 text-[12px] text-slate-700 border border-slate-200 bg-white hover:bg-slate-50 rounded-sm"
            >
              Download disavow.txt
            </button>
          </div>
        </div>
      </div>

      <div className="px-4 py-4 space-y-4 max-w-[1180px]">
        {data?.configured === false ? <p className="text-[13px] text-slate-600">{data.message}</p> : null}

        <div className="grid grid-cols-2 md:grid-cols-5 bg-white border border-slate-200">
          {[
            { key: "backlinks", label: "Backlinks" },
            { key: "referring_domains", label: "Referring domains" },
            { key: "rank", label: "Rank" },
            { key: "spam_score", label: "Spam score" },
            { key: "broken_backlinks", label: "Broken" },
          ].map((m, i) => (
            <div key={m.key} className={`px-4 py-3 min-h-[88px] ${i ? "border-l border-slate-200" : ""}`}>
              <p className="text-[12px] text-slate-500">{m.label}</p>
              <p className="mt-0.5 text-[22px] font-semibold text-slate-900"><CellView cell={overview[m.key]} /></p>
            </div>
          ))}
        </div>

        <div className="grid md:grid-cols-3 gap-4">
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Toxicity Score</h3>
            <CellView cell={reports.toxicity_score} />
          </div>
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Authority Score</h3>
            <CellView cell={reports.authority_score} />
          </div>
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Monthly visits</h3>
            <CellView cell={reports.monthly_visits} />
          </div>
        </div>

        <div className="grid md:grid-cols-4 gap-4">
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Google Search Console</h3>
            <CellView cell={reports.gsc} />
          </div>
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Google Analytics</h3>
            <CellView cell={reports.ga} />
          </div>
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Majestic</h3>
            <CellView cell={reports.majestic} />
          </div>
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2">Removal email</h3>
            <CellView cell={reports.email} />
          </div>
        </div>

        <div className="grid md:grid-cols-2 gap-4">
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2 inline-flex items-center gap-1">
              Target Pages {reports.target_pages_lock?.status === "locked" ? <Lock className="w-3 h-3" /> : null}
            </h3>
            {reports.target_pages_lock?.status === "locked" ? (
              <p className="text-[12px] text-slate-400">{reports.target_pages_lock.label || "Upgrade"}</p>
            ) : (reports.indexed_pages ?? []).length === 0 ? (
              <p className="text-[13px] text-slate-400">—</p>
            ) : (
              (reports.indexed_pages ?? []).slice(0, 8).map((p: any) => (
                <p key={p.url} className="text-[13px] truncate">{p.url}</p>
              ))
            )}
          </div>
          <div className="bg-white border border-slate-200 p-4">
            <h3 className="text-[14px] font-semibold text-slate-800 mb-2 inline-flex items-center gap-1">
              Lost & Found {reports.lost_found_lock?.status === "locked" ? <Lock className="w-3 h-3" /> : null}
            </h3>
            {reports.lost_found_lock?.status === "locked" ? (
              <p className="text-[12px] text-slate-400">{reports.lost_found_lock.label || "Upgrade"}</p>
            ) : (reports.new_lost ?? []).length === 0 ? (
              <p className="text-[13px] text-slate-400">—</p>
            ) : (
              (reports.new_lost ?? []).slice(-6).map((p: any) => (
                <p key={p.date} className="text-[13px]">{String(p.date).slice(0, 7)} · new {p.new_backlinks ?? 0} / lost {p.lost_backlinks ?? 0}</p>
              ))
            )}
          </div>
        </div>

        <div className="bg-white border border-slate-200">
          <div className="px-4 py-3 border-b border-slate-100">
            <h2 className="text-[15px] font-semibold text-slate-900">Referring domains</h2>
            <p className="text-[12px] text-slate-400">Whitelist, Remove, and Disavow stay in this account. They are not sent to Google.</p>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-[13px]">
              <thead>
                <tr className="text-[10px] uppercase tracking-wider text-slate-400">
                  <th className="text-left px-4 py-2">Domain</th>
                  <th className="text-right py-2">Rank</th>
                  <th className="text-right py-2">Backlinks</th>
                  <th className="text-right py-2">Spam score</th>
                  <th className="text-right px-4 py-2">Lists</th>
                </tr>
              </thead>
              <tbody>
                {referring.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="px-4 py-8 text-center text-slate-400">
                      {data?.message || "Enter a domain and click Run audit. Empty cells stay —."}
                    </td>
                  </tr>
                ) : referring.map((r) => (
                  <tr key={r.domain} className="border-t border-slate-100">
                    <td className="px-4 py-2">{r.domain}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.rank)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.backlinks)}</td>
                    <td className="py-2 text-right tabular-nums">{fmtNum(r.spam_score)}</td>
                    <td className="px-4 py-2 text-right space-x-2">
                      <button type="button" className="text-[12px]" style={{ color: ORANGE }} onClick={() => saveItem("whitelist", r.domain)}>Whitelist</button>
                      <button type="button" className="text-[12px] text-slate-600" onClick={() => saveItem("remove", r.domain)}>Remove</button>
                      <button type="button" className="text-[12px] text-slate-600" onClick={() => saveItem("disavow", r.domain)}>Disavow</button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        <div className="bg-white border border-slate-200">
          <div className="flex gap-4 px-4 text-[13px] border-b border-slate-100">
            {(["all", "whitelist", "remove", "disavow"] as ListTab[]).map((id) => (
              <button
                key={id}
                type="button"
                onClick={() => setListTab(id)}
                className={`h-10 capitalize border-b-2 ${listTab === id ? "border-[#ff642d] text-slate-900 font-medium" : "border-transparent text-slate-500"}`}
              >
                {id}
              </button>
            ))}
          </div>
          {listItems.length === 0 ? (
            <p className="px-4 py-6 text-[13px] text-slate-400">—</p>
          ) : listItems.map((it) => (
            <div key={it.id} className="px-4 py-2 border-t border-slate-100 flex items-center gap-2 text-[13px]">
              <span className="uppercase text-[10px] text-slate-400 w-20">{it.kind}</span>
              <span className="flex-1 truncate">{it.target}</span>
              <button type="button" className="text-[12px] text-slate-500" onClick={() => removeItem(it.id)}>Delete</button>
            </div>
          ))}
        </div>

        <FaqBlock items={FAQS} openFaq={openFaq} setOpenFaq={setOpenFaq} />
        <p className="text-[11px] text-slate-400 pb-8">{honesty}</p>
      </div>
    </div>
  );
}
