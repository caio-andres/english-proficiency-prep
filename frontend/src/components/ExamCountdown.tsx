"use client";

import { useEffect, useState } from "react";

/** Exam date, in the user's own timezone. */
const EXAM_DATE = new Date("2026-12-18T00:00:00-03:00");

/**
 * Runs on the client only. Reading the clock during prerender would make
 * the server and client markup disagree, and Next refuses it outright.
 */
export function ExamCountdown() {
  const [days, setDays] = useState<number | null>(null);

  useEffect(() => {
    const tick = () =>
      setDays(
        Math.max(0, Math.ceil((EXAM_DATE.getTime() - Date.now()) / 86_400_000)),
      );
    tick();
    const id = setInterval(tick, 60_000);
    return () => clearInterval(id);
  }, []);

  if (days === null) return null;

  return (
    <span
      className="hidden shrink-0 items-center gap-1.5 rounded-full bg-surface px-2.5 py-1 text-xs font-medium tabular-nums text-muted ring-1 ring-line lg:flex"
      suppressHydrationWarning
    >
      <span className="size-1.5 rounded-full bg-accent" />
      {days > 0 ? `${days} days to exam` : "Exam day"}
    </span>
  );
}
