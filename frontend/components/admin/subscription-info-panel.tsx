"use client";

import { useEffect, useState } from "react";
import { adminApi, type AdminSubscriptionInfo } from "@/lib/api-client";
import { AccountChrome, dash } from "./account-chrome";

export function SubscriptionInfoPanel() {
  const [data, setData] = useState<AdminSubscriptionInfo | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    adminApi
      .subscriptionInfo()
      .then((r) => {
        if (!cancelled) setData(r.data.data);
      })
      .catch(() => {
        if (!cancelled) setData(null);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <AccountChrome
      title="Subscription Info"
      subtitle="Plan caps and real Search usage. Assign a plan on the user Units tab."
    >
      {loading ? (
        <div className="p-8 text-center text-slate-400">Loading…</div>
      ) : !data ? (
        <div className="p-8 text-center text-slate-500">Subscription Info is unavailable.</div>
      ) : (
        <>
          <div className="rounded-lg border border-slate-200 bg-white p-4 max-w-xl">
            <div className="text-xs font-medium text-slate-500 uppercase tracking-wide">
              {data.dataforseo?.label || "DataForSEO Labs"}
            </div>
            <div className="mt-2 text-lg font-semibold text-slate-900">
              {data.dataforseo?.configured ? "Connected" : "Not connected"}
            </div>
            <p className="text-xs text-slate-500 mt-1">{data.dataforseo?.hint || "—"}</p>
          </div>

          <div className="rounded-lg border border-slate-200 bg-white overflow-hidden">
            <div className="px-4 py-3 border-b border-slate-100">
              <h2 className="text-sm font-semibold text-slate-900">Plan catalog</h2>
              <p className="text-xs text-slate-500 mt-0.5">Daily reports for Keyword Overview, Magic, and competitive lookups.</p>
            </div>
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500 border-b border-slate-200">
                  <th className="px-4 py-3 font-medium">Plan</th>
                  <th className="px-4 py-3 font-medium">Code</th>
                  <th className="px-4 py-3 font-medium">Reports / day</th>
                </tr>
              </thead>
              <tbody>
                {(data.plan_catalog || []).map((p) => (
                  <tr key={p.plan_code} className="border-b border-slate-100">
                    <td className="px-4 py-3 font-medium text-slate-900">{dash(p.plan_label)}</td>
                    <td className="px-4 py-3 text-slate-600">{dash(p.plan_code)}</td>
                    <td className="px-4 py-3 tabular-nums">{p.reports_per_day?.toLocaleString?.() ?? "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="rounded-lg border border-slate-200 bg-white overflow-hidden">
            <div className="px-4 py-3 border-b border-slate-100">
              <h2 className="text-sm font-semibold text-slate-900">Platform usage</h2>
              <p className="text-xs text-slate-500 mt-0.5">Counts from stored Search rows for today (or this month for Strategy Builder).</p>
            </div>
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500 border-b border-slate-200">
                  <th className="px-4 py-3 font-medium">Tool</th>
                  <th className="px-4 py-3 font-medium">Used</th>
                  <th className="px-4 py-3 font-medium">Period</th>
                </tr>
              </thead>
              <tbody>
                {(data.platform_usage || []).length === 0 ? (
                  <tr>
                    <td className="px-4 py-6 text-slate-500" colSpan={3}>
                      —
                    </td>
                  </tr>
                ) : (
                  data.platform_usage.map((u) => (
                    <tr key={u.name} className="border-b border-slate-100">
                      <td className="px-4 py-3 text-slate-900">{dash(u.name)}</td>
                      <td className="px-4 py-3 tabular-nums">{typeof u.used === "number" ? u.used.toLocaleString() : "—"}</td>
                      <td className="px-4 py-3 text-slate-500">{dash(u.period)}</td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>

          {data.honesty ? <p className="text-[11px] text-slate-400">{data.honesty}</p> : null}
        </>
      )}
    </AccountChrome>
  );
}
