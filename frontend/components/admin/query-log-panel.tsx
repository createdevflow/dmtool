"use client";

import { useCallback, useEffect, useState } from "react";
import { Search } from "lucide-react";
import { adminApi, type AdminQueryLogEntry } from "@/lib/api-client";
import { formatDateTime } from "@/lib/utils";
import { AccountChrome, AccountFaq, dash } from "./account-chrome";

const REPORT_TYPES = [
  "Keyword Overview",
  "Keyword Magic Tool",
  "Keyword Strategy Builder",
  "Saved Keywords",
  "Domain Overview",
  "Organic Rankings",
  "Top Pages",
];

const FAQS = [
  {
    q: "What is Query Log?",
    a: "Every stored Search on Keyword Overview, Keyword Magic Tool, Keyword Strategy Builder, Saved Keywords, Domain Overview, Organic Rankings, and Top Pages. Rows come from the request tables, never invented.",
  },
  {
    q: "Which database is recorded?",
    a: "Google United States, English, desktop. Other countries and devices stay Not implemented.",
  },
  {
    q: "What does Historical mean?",
    a: "Semrush marks whether a lookup used historical data. DMTool does not store that flag, so Historical stays Not implemented.",
  },
  {
    q: "Does opening this page spend units?",
    a: "No. Query Log is a read of stored Search rows.",
  },
];

export function QueryLogPanel() {
  const [entries, setEntries] = useState<AdminQueryLogEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [reportType, setReportType] = useState("");
  const [page, setPage] = useState(1);
  const [honesty, setHonesty] = useState("");
  const size = 25;

  const fetchLog = useCallback(async () => {
    setLoading(true);
    try {
      const r = await adminApi.queryLog({
        page,
        size,
        search: search || undefined,
        report_type: reportType || undefined,
      });
      setEntries(r.data.data.entries || []);
      setTotal(r.data.data.total);
      setHonesty(r.data.data.honesty || "");
    } catch {
      setEntries([]);
    } finally {
      setLoading(false);
    }
  }, [page, search, reportType]);

  useEffect(() => {
    fetchLog();
  }, [fetchLog]);

  return (
    <AccountChrome
      title="Query Log"
      subtitle="Stored Search rows across keyword and competitive-analysis tools."
      active="query-log"
    >
      <div className="flex flex-wrap items-center gap-2">
        <div className="relative flex-1 min-w-[220px] max-w-sm">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
          <input
            value={search}
            onChange={(e) => {
              setPage(1);
              setSearch(e.target.value);
            }}
            placeholder="Search query"
            className="w-full rounded-md border border-slate-200 bg-white pl-9 pr-3 py-1.5 text-sm"
          />
        </div>
        <select
          value={reportType}
          onChange={(e) => {
            setPage(1);
            setReportType(e.target.value);
          }}
          className="rounded-md border border-slate-200 bg-white px-3 py-1.5 text-sm"
        >
          <option value="">All reports</option>
          {REPORT_TYPES.map((t) => (
            <option key={t} value={t}>
              {t}
            </option>
          ))}
        </select>
      </div>

      <div className="rounded-lg border border-slate-200 bg-white overflow-hidden">
        {loading ? (
          <div className="p-8 text-center text-slate-400">Loading…</div>
        ) : entries.length === 0 ? (
          <div className="p-8 text-center text-slate-500">No matching searches. Empty stays —.</div>
        ) : (
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-xs uppercase tracking-wide text-slate-500 border-b border-slate-200">
                <th className="px-4 py-3 font-medium">User</th>
                <th className="px-4 py-3 font-medium">Time</th>
                <th className="px-4 py-3 font-medium">Database</th>
                <th className="px-4 py-3 font-medium">Report type</th>
                <th className="px-4 py-3 font-medium">Query</th>
                <th className="px-4 py-3 font-medium">Historical</th>
              </tr>
            </thead>
            <tbody>
              {entries.map((e, i) => (
                <tr key={`${e.user_id}-${e.created_at}-${i}`} className="border-b border-slate-100">
                  <td className="px-4 py-3">
                    <div className="font-medium text-slate-900">{dash(e.email)}</div>
                    <div className="text-xs text-slate-500">{dash(e.name)}</div>
                  </td>
                  <td className="px-4 py-3 text-slate-500 tabular-nums whitespace-nowrap">
                    {e.created_at ? formatDateTime(e.created_at) : "—"}
                  </td>
                  <td className="px-4 py-3 text-slate-700">{dash(e.database)}</td>
                  <td className="px-4 py-3 text-slate-700">{dash(e.report_type)}</td>
                  <td className="px-4 py-3 text-slate-900">{dash(e.query)}</td>
                  <td className="px-4 py-3 text-slate-400">{e.historical?.label || "Not implemented"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {total > size ? (
        <div className="flex items-center justify-between text-sm text-slate-500">
          <span>
            Showing {(page - 1) * size + 1}–{Math.min(page * size, total)} of {total}
          </span>
          <div className="flex gap-2">
            <button
              type="button"
              disabled={page === 1}
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              className="px-3 py-1 rounded-md border border-slate-200 disabled:opacity-50 bg-white"
            >
              Prev
            </button>
            <button
              type="button"
              disabled={page * size >= total}
              onClick={() => setPage((p) => p + 1)}
              className="px-3 py-1 rounded-md border border-slate-200 disabled:opacity-50 bg-white"
            >
              Next
            </button>
          </div>
        </div>
      ) : null}

      <AccountFaq items={FAQS} />
      {honesty ? <p className="text-[11px] text-slate-400">{honesty}</p> : null}
    </AccountChrome>
  );
}
