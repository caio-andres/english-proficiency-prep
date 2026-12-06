import type { PartScore } from "@/lib/types";
import { cx, SectionLabel } from "@/components/ui";

/** Score per section or per question type, with a bar for the share. */
export function Breakdown({
  title,
  parts,
  className,
}: {
  title: string;
  parts: PartScore[];
  className?: string;
}) {
  if (parts.length === 0) return null;
  return (
    <div className={className}>
      <SectionLabel>{title}</SectionLabel>
      <ul className="mt-3 space-y-2.5">
        {parts.map((p) => {
          const pct = p.max > 0 ? p.score / p.max : 0;
          return (
            <li key={p.key} className="flex items-center gap-3 text-sm">
              <span className="w-48 shrink-0 truncate">{p.label}</span>
              <span className="h-1.5 flex-1 overflow-hidden rounded-full bg-surface-2">
                <span
                  className={cx(
                    "block h-full rounded-full",
                    pct >= 0.75
                      ? "bg-emerald-500"
                      : pct >= 0.5
                        ? "bg-amber-500"
                        : "bg-red-500",
                  )}
                  style={{ width: `${pct * 100}%` }}
                />
              </span>
              <span className="w-24 text-right font-mono text-xs tabular-nums text-muted">
                {p.score}/{p.max} · {Math.round(pct * 100)}%
              </span>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
