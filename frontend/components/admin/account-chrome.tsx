"use client";

import Link from "next/link";
import { Lock, UserPlus } from "lucide-react";
import { cn } from "@/lib/utils";
import type { ReactNode } from "react";

export const ACCOUNT_ORANGE = "#ff642d";
export const ACCOUNT_PAGE_BG = "#f4f5f7";

export type AccountTab = "users" | "guests" | "query-log" | "activity" | "projects";

const TABS: { key: AccountTab; href: string; label: string; locked?: boolean }[] = [
  { key: "users", href: "/admin/users", label: "Users" },
  { key: "guests", href: "/admin/users", label: "Guests", locked: true },
  { key: "query-log", href: "/admin/query-log", label: "Query Log" },
  { key: "activity", href: "/admin/audit-log", label: "Activity Log" },
  { key: "projects", href: "/admin/projects", label: "Projects" },
];

export function AccountChrome({
  title,
  subtitle,
  active,
  children,
  extraActions,
  showTeamActions = true,
  showTabs = true,
}: {
  title: string;
  subtitle?: string;
  active?: AccountTab;
  children: ReactNode;
  extraActions?: ReactNode;
  showTeamActions?: boolean;
  showTabs?: boolean;
}) {
  return (
    <div
      className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]"
      style={{ background: ACCOUNT_PAGE_BG }}
    >
      <div className="border-b border-slate-200 bg-white">
        <div className="px-6 lg:px-8 pt-6">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">{title}</h1>
              {subtitle ? <p className="text-sm text-slate-500 mt-1 max-w-2xl">{subtitle}</p> : null}
            </div>
            <div className="flex items-center gap-2">
              {extraActions}
              {showTeamActions ? (
                <>
                  <button
                    type="button"
                    disabled
                    title="Not implemented"
                    className="inline-flex items-center gap-1.5 rounded-md border border-slate-200 bg-white px-3 py-1.5 text-sm font-medium text-slate-400 cursor-not-allowed"
                  >
                    <UserPlus className="w-4 h-4" />
                    Invite users
                    <Lock className="w-3 h-3" />
                    <span className="sr-only">Not implemented</span>
                  </button>
                  <button
                    type="button"
                    disabled
                    title="Not implemented"
                    className="inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium text-white cursor-not-allowed opacity-60"
                    style={{ background: ACCOUNT_ORANGE }}
                  >
                    Buy more
                    <Lock className="w-3 h-3" />
                    <span className="sr-only">Not implemented</span>
                  </button>
                </>
              ) : null}
            </div>
          </div>
          {showTabs ? (
            <nav className="mt-4 flex items-end gap-1 overflow-x-auto" aria-label="Account admin">
              {TABS.map((tab) => {
                const isActive = tab.key === active && !tab.locked;
                if (tab.locked) {
                  return (
                    <span
                      key={tab.key}
                      title="Not implemented"
                      className="inline-flex items-center gap-1.5 px-3 py-2.5 text-sm text-slate-400 cursor-not-allowed border-b-2 border-transparent"
                    >
                      {tab.label}
                      <Lock className="w-3 h-3" />
                      <span className="sr-only">Not implemented</span>
                    </span>
                  );
                }
                return (
                  <Link
                    key={tab.key}
                    href={tab.href}
                    className={cn(
                      "px-3 py-2.5 text-sm font-medium border-b-2 -mb-px whitespace-nowrap",
                      isActive
                        ? "text-slate-900"
                        : "border-transparent text-slate-500 hover:text-slate-800",
                    )}
                    style={isActive ? { borderBottomColor: ACCOUNT_ORANGE } : undefined}
                  >
                    {tab.label}
                  </Link>
                );
              })}
            </nav>
          ) : (
            <div className="h-3" />
          )}
        </div>
      </div>
      <div className="px-6 lg:px-8 py-6 space-y-6">{children}</div>
    </div>
  );
}

export function AccountFaq({ items }: { items: { q: string; a: string }[] }) {
  return (
    <section className="max-w-3xl">
      <h2 className="text-[15px] font-semibold text-slate-900">FAQ</h2>
      <dl className="mt-3 space-y-3">
        {items.map((item) => (
          <div key={item.q} className="rounded-lg border border-slate-200 bg-white px-4 py-3">
            <dt className="text-sm font-medium text-slate-900">{item.q}</dt>
            <dd className="text-sm text-slate-600 mt-1">{item.a}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

export function dash(v: unknown): string {
  if (v === null || v === undefined || v === "") return "—";
  return String(v);
}
