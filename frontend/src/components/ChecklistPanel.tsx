"use client";

import type { Check } from "@/lib/types";

export function ChecklistPanel({ checklist }: { checklist: Check[] }) {
  const passed = checklist.filter((c) => c.passed).length;

  return (
    <div className="rounded-lg border border-black/10 bg-white p-4 dark:border-white/15 dark:bg-neutral-900">
      <div className="flex items-baseline justify-between">
        <h3 className="text-xs font-semibold uppercase tracking-wide text-neutral-500">
          Structure
        </h3>
        <span className="font-mono text-sm tabular-nums text-neutral-500">
          {passed}/{checklist.length}
        </span>
      </div>

      <ul className="mt-3 space-y-2">
        {checklist.map((c) => (
          <li key={c.id} className="flex gap-2.5 text-sm">
            <span
              aria-hidden
              className={`mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-full text-[10px] font-bold text-white ${
                c.passed ? "bg-emerald-500" : "bg-neutral-300 dark:bg-neutral-700"
              }`}
            >
              {c.passed ? "✓" : ""}
            </span>
            <div>
              <p
                className={
                  c.passed
                    ? "text-neutral-900 dark:text-neutral-100"
                    : "text-neutral-500"
                }
              >
                {c.label}
                <span className="sr-only">{c.passed ? " — passed" : " — not met"}</span>
              </p>
              {!c.passed && c.detail && (
                <p className="mt-0.5 text-xs text-neutral-500">{c.detail}</p>
              )}
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}
