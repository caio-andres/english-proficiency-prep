"use client";

import { useMemo, useState } from "react";
import type { Finding, Severity } from "@/lib/types";

const SEVERITY_STYLE: Record<Severity, string> = {
  error:
    "border-red-300 bg-red-50 text-red-900 dark:border-red-900 dark:bg-red-950/40 dark:text-red-200",
  warning:
    "border-amber-300 bg-amber-50 text-amber-900 dark:border-amber-900 dark:bg-amber-950/40 dark:text-amber-200",
  hint: "border-sky-300 bg-sky-50 text-sky-900 dark:border-sky-900 dark:bg-sky-950/40 dark:text-sky-200",
};

const SEVERITY_LABEL: Record<Severity, string> = {
  error: "Error",
  warning: "Warning",
  hint: "Hint",
};

interface Props {
  findings: Finding[];
  /** Hide hints until asked, so the list stays actionable while writing. */
  compact?: boolean;
}

export function FindingsPanel({ findings, compact = false }: Props) {
  const [showHints, setShowHints] = useState(!compact);

  const visible = useMemo(
    () => (showHints ? findings : findings.filter((f) => f.severity !== "hint")),
    [findings, showHints],
  );

  const hintCount = findings.filter((f) => f.severity === "hint").length;

  if (findings.length === 0) {
    return (
      <div className="rounded-lg border border-emerald-300 bg-emerald-50 p-4 text-sm text-emerald-900 dark:border-emerald-900 dark:bg-emerald-950/40 dark:text-emerald-200">
        Nothing flagged. Mechanics are clean — which is the entry fee, not the
        ceiling. Check the structure panel next.
      </div>
    );
  }

  return (
    <div className="space-y-2">
      {!showHints && hintCount > 0 && (
        <button
          onClick={() => setShowHints(true)}
          className="text-xs text-neutral-500 underline hover:text-neutral-800 dark:hover:text-neutral-200"
        >
          Show {hintCount} hint{hintCount === 1 ? "" : "s"}
        </button>
      )}

      <ul className="space-y-2">
        {visible.map((f, i) => (
          <li
            key={`${f.rule}-${f.line ?? 0}-${i}`}
            className={`rounded-lg border p-3 text-sm ${SEVERITY_STYLE[f.severity]}`}
          >
            <div className="flex flex-wrap items-center gap-2">
              <span className="rounded bg-black/10 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide dark:bg-white/15">
                {SEVERITY_LABEL[f.severity]}
              </span>
              <span className="text-[11px] font-medium opacity-70">
                {f.categoryName}
                {f.line ? ` · line ${f.line}` : ""}
              </span>
            </div>

            {f.match && (
              <p className="mt-2 font-mono text-[13px] opacity-90">
                “{f.match}”
              </p>
            )}

            <p className="mt-1.5">{f.message}</p>

            {f.suggestion && (
              <p className="mt-1.5 font-medium">→ {f.suggestion}</p>
            )}

            <p className="mt-2 font-mono text-[10px] opacity-50">{f.rule}</p>
          </li>
        ))}
      </ul>
    </div>
  );
}
