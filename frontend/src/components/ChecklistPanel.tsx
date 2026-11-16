"use client";

import type { Check } from "@/lib/types";
import { cx } from "./ui";

export function ChecklistPanel({ checklist }: { checklist: Check[] }) {
  return (
    <ul className="space-y-2.5">
      {checklist.map((c) => (
        <li key={c.id} className="flex gap-2.5 text-sm">
          <span
            aria-hidden
            className={cx(
              "mt-0.5 grid size-4 shrink-0 place-items-center rounded-full text-[10px] font-bold text-white",
              c.passed ? "bg-emerald-500" : "bg-line",
            )}
          >
            {c.passed ? "✓" : ""}
          </span>
          <div>
            <p className={c.passed ? "text-ink" : "text-muted"}>
              {c.label}
              <span className="sr-only">{c.passed ? " — passed" : " — not met"}</span>
            </p>
            {!c.passed && c.detail && (
              <p className="mt-0.5 text-xs text-muted">{c.detail}</p>
            )}
          </div>
        </li>
      ))}
    </ul>
  );
}
