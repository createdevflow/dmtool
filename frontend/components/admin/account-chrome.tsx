"use client";

import type { ReactNode } from "react";

export const ACCOUNT_ORANGE = "#ff642d";
export const ACCOUNT_PAGE_BG = "#f4f5f7";

export function AccountChrome({
  title,
  subtitle,
  children,
  extraActions,
}: {
  title: string;
  subtitle?: string;
  children: ReactNode;
  extraActions?: ReactNode;
}) {
  return (
    <div
      className="-mx-6 -mt-6 lg:-mx-8 lg:-mt-8 min-h-[calc(100vh-4rem)]"
      style={{ background: ACCOUNT_PAGE_BG }}
    >
      <div className="border-b border-slate-200 bg-white">
        <div className="px-6 lg:px-8 py-6">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h1 className="text-[22px] font-semibold text-slate-900 tracking-tight">{title}</h1>
              {subtitle ? <p className="text-sm text-slate-500 mt-1 max-w-2xl">{subtitle}</p> : null}
            </div>
            {extraActions ? <div className="flex items-center gap-2">{extraActions}</div> : null}
          </div>
        </div>
      </div>
      <div className="px-6 lg:px-8 py-6 space-y-6">{children}</div>
    </div>
  );
}

export function dash(v: unknown): string {
  if (v === null || v === undefined || v === "") return "—";
  return String(v);
}
