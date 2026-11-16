"use client";

import { useState } from "react";
import { roundBand, type Criterion } from "@/lib/bands";
import { cx, formatBand } from "./ui";

const BANDS = [4, 5, 6, 7, 8, 9];

/**
 * Self-assessment against the official criteria. Scoring each criterion
 * separately — rather than guessing one overall number — is what makes
 * the estimate honest: it forces a look at the weakest one.
 */
export function CriteriaRater({
  criteria,
  values,
  onChange,
}: {
  criteria: Criterion[];
  values: Record<string, number>;
  onChange: (id: string, band: number) => void;
}) {
  const [open, setOpen] = useState<string | null>(criteria[0]?.id ?? null);
  const scored = criteria.filter((c) => values[c.id] !== undefined);
  const mean =
    scored.length === criteria.length
      ? roundBand(scored.reduce((n, c) => n + values[c.id], 0) / criteria.length)
      : undefined;

  return (
    <div className="space-y-2">
      {criteria.map((c) => {
        const v = values[c.id];
        const shown = (v ?? 6) as 5 | 6 | 7 | 8;
        const desc = c.bands[Math.min(8, Math.max(5, shown)) as 5 | 6 | 7 | 8];
        return (
          <div key={c.id} className="rounded-xl border border-line p-3">
            <div className="flex flex-wrap items-center gap-3">
              <button
                type="button"
                onClick={() => setOpen(open === c.id ? null : c.id)}
                className="min-w-0 flex-1 text-left text-sm font-medium"
              >
                {c.label}
              </button>
              <div className="flex gap-1">
                {BANDS.map((b) => (
                  <button
                    key={b}
                    type="button"
                    onClick={() => {
                      onChange(c.id, b);
                      setOpen(c.id);
                    }}
                    className={cx(
                      "size-8 rounded-md text-sm font-semibold tabular-nums transition-colors",
                      v === b
                        ? "bg-accent text-accent-ink"
                        : "bg-surface-2 text-muted hover:text-ink",
                    )}
                  >
                    {b}
                  </button>
                ))}
              </div>
            </div>
            {open === c.id && (
              <p className="mt-2 text-[13px] leading-relaxed text-muted">
                <span className="font-semibold text-ink">
                  Band {Math.min(8, Math.max(5, shown))}:
                </span>{" "}
                {desc}
              </p>
            )}
          </div>
        );
      })}
      <p className="pt-1 text-sm">
        Overall from criteria:{" "}
        <span className="font-semibold tabular-nums">{formatBand(mean)}</span>
      </p>
    </div>
  );
}

export function criteriaBand(criteria: Criterion[], values: Record<string, number>) {
  if (criteria.some((c) => values[c.id] === undefined)) return undefined;
  return roundBand(criteria.reduce((n, c) => n + values[c.id], 0) / criteria.length);
}
