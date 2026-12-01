"use client";

import { useState } from "react";
import type { AdminUserUnits } from "@/lib/api-client";
import { dash } from "./account-chrome";

const PLAN_OPTIONS = [
  { code: "free", label: "Free (10 reports/day)" },
  { code: "pro_monthly", label: "SEO / Pro monthly (3,000/day)" },
  { code: "pro_yearly", label: "Pro+ yearly (5,000/day)" },
];

export function UserUnitsPanel({
  units,
  busy,
  onAssign,
}: {
  units: AdminUserUnits | null;
  busy?: boolean;
  onAssign: (planCode: string) => Promise<void>;
}) {
  const [planCode, setPlanCode] = useState(units?.plan_code || "free");

  if (!units) {
    return <div className="text-sm text-slate-500 py-8 text-center">Units unavailable. Empty stays —.</div>;
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold text-slate-900">Units</h2>
          <p className="text-xs text-slate-500 mt-0.5">
            Plan {dash(units.plan_label)} ({dash(units.plan_code)})
            {units.staff_hint ? ` · ${units.staff_hint}` : ""}
          </p>
        </div>
        <form
          className="flex items-center gap-2"
          onSubmit={async (e) => {
            e.preventDefault();
            if (!planCode) return;
            await onAssign(planCode);
          }}
        >
          <label className="text-xs text-slate-500" htmlFor="assign-plan">
            Assign plan
          </label>
          <select
            id="assign-plan"
            value={planCode}
            onChange={(e) => setPlanCode(e.target.value)}
            className="rounded-md border border-slate-200 bg-white px-3 py-1.5 text-sm"
          >
            {PLAN_OPTIONS.map((p) => (
              <option key={p.code} value={p.code}>
                {p.label}
              </option>
            ))}
          </select>
          <button
            type="submit"
            disabled={busy}
            className="rounded-md bg-slate-900 text-white px-3 py-1.5 text-sm font-medium disabled:opacity-50"
          >
            Assign
          </button>
        </form>
      </div>
      <p className="text-xs text-slate-500">
        Assigning a plan changes this user’s daily caps. It does not charge a card.
      </p>

      <div className="rounded-lg border border-slate-200 bg-white overflow-hidden">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-xs uppercase tracking-wide text-slate-500 border-b border-slate-200">
              <th className="px-4 py-3 font-medium">Tool</th>
              <th className="px-4 py-3 font-medium">Used</th>
              <th className="px-4 py-3 font-medium">Limit</th>
              <th className="px-4 py-3 font-medium">Remaining</th>
              <th className="px-4 py-3 font-medium">Period</th>
            </tr>
          </thead>
          <tbody>
            {(units.tools || []).length === 0 ? (
              <tr>
                <td className="px-4 py-6 text-slate-500" colSpan={5}>
                  —
                </td>
              </tr>
            ) : (
              units.tools.map((t) => (
                <tr key={t.name} className="border-b border-slate-100">
                  <td className="px-4 py-3 text-slate-900">{dash(t.name)}</td>
                  <td className="px-4 py-3 tabular-nums">{typeof t.used === "number" ? t.used.toLocaleString() : "—"}</td>
                  <td className="px-4 py-3 tabular-nums">{typeof t.limit === "number" ? t.limit.toLocaleString() : "—"}</td>
                  <td className="px-4 py-3 tabular-nums">{typeof t.remaining === "number" ? t.remaining.toLocaleString() : "—"}</td>
                  <td className="px-4 py-3 text-slate-500">{dash(t.period)}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {units.honesty ? <p className="text-[11px] text-slate-400">{units.honesty}</p> : null}
    </div>
  );
}
