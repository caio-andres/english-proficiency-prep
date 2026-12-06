"use client";

import { useCallback, useEffect, useState } from "react";
import { api } from "@/lib/api";
import type { AssessmentRecord } from "@/lib/types";
import { Alert, Button, Card, cx, formatBand, SectionLabel } from "./ui";

const POLL_MS = 2500;

/**
 * The automatic band for a saved Writing attempt or Speaking interview.
 * Marking runs in the background on the server, so this polls until the
 * examiner has finished, then shows the criteria and the feedback.
 */
export function AssessmentPanel({
  subject,
  id,
  initial,
  onBand,
}: {
  subject: "attempt" | "result";
  id: number;
  initial?: AssessmentRecord;
  onBand?: (band: number) => void;
}) {
  const [rec, setRec] = useState<AssessmentRecord | undefined>(initial);
  const [error, setError] = useState<string | null>(null);
  const [seconds, setSeconds] = useState(0);
  // Sessions saved before automatic marking existed have no assessment:
  // offer to mark them rather than wait for one that is never coming.
  const [none, setNone] = useState(false);

  const load = useCallback(async () => {
    const row = subject === "attempt" ? await api.attempt(id) : await api.result(id);
    return row.assessment;
  }, [subject, id]);

  // Poll while there is nothing yet or the examiner is still marking.
  const pending = !none && (!rec || rec.status === "pending");
  useEffect(() => {
    if (!pending) return;
    let live = true;
    const tick = setInterval(() => setSeconds((s) => s + 1), 1000);
    const poll = setInterval(() => {
      load()
        .then((a) => {
          if (!live) return;
          if (a) setRec(a);
          else setNone(true);
        })
        .catch(() => {
          if (live) setError("Cannot reach the API to fetch the marking.");
        });
    }, POLL_MS);
    return () => {
      live = false;
      clearInterval(tick);
      clearInterval(poll);
    };
  }, [pending, load]);

  useEffect(() => {
    if (rec?.status === "done" && rec.band !== undefined) onBand?.(rec.band);
  }, [rec, onBand]);

  const again = async () => {
    setError(null);
    setSeconds(0);
    setNone(false);
    try {
      if (subject === "attempt") await api.assessAttempt(id);
      else await api.assessResult(id);
      setRec((r) => (r ? { ...r, status: "pending" } : r));
    } catch {
      setError("Could not start the marking again.");
    }
  };

  if (none) {
    return (
      <Card className="p-5">
        <SectionLabel>Examiner&apos;s band</SectionLabel>
        <p className="mt-3 text-sm text-muted">
          This session was saved before automatic marking existed.
        </p>
        {error && (
          <div className="mt-3">
            <Alert>{error}</Alert>
          </div>
        )}
        <div className="mt-3 flex justify-end">
          <Button size="sm" variant="primary" onClick={() => void again()}>
            Mark now
          </Button>
        </div>
      </Card>
    );
  }

  if (!rec || rec.status === "pending") {
    return (
      <Card className="p-5">
        <SectionLabel>Examiner&apos;s band</SectionLabel>
        <div className="mt-4 flex items-center gap-3 text-sm text-muted">
          <span className="size-4 animate-spin rounded-full border-2 border-line border-t-accent" />
          Marking against the official descriptors… {seconds > 0 && `${seconds}s`}
        </div>
        <p className="mt-2 text-xs text-muted">
          Usually 20–60 seconds. It is saved either way — you can leave this page
          and find it in Progress.
        </p>
        {error && (
          <div className="mt-3">
            <Alert>{error}</Alert>
          </div>
        )}
      </Card>
    );
  }

  if (rec.status === "failed" || !rec.report) {
    return (
      <Card className="p-5">
        <SectionLabel>Examiner&apos;s band</SectionLabel>
        <div className="mt-3">
          <Alert>{rec.error || "The marking failed."}</Alert>
        </div>
        <div className="mt-3 flex justify-end">
          <Button size="sm" onClick={() => void again()}>
            Try again
          </Button>
        </div>
      </Card>
    );
  }

  const a = rec.report;
  return (
    <Card className="overflow-hidden">
      <div className="flex flex-wrap items-center gap-5 p-5">
        <div>
          <SectionLabel>Examiner&apos;s band</SectionLabel>
          <p className="mt-1 text-5xl font-semibold tabular-nums">{formatBand(a.band)}</p>
        </div>
        <div className="min-w-0 flex-1">
          <span
            className={cx(
              "inline-block rounded-md px-2 py-0.5 text-[11px] font-semibold",
              a.engine === "claude"
                ? "bg-accent/10 text-accent"
                : "bg-amber-500/10 text-amber-700 dark:text-amber-400",
            )}
          >
            {a.engine === "claude"
              ? `Claude examiner${a.model ? ` · ${a.model}` : ""}`
              : "Offline estimate"}
          </span>
          <p className="mt-2 text-sm leading-relaxed">{a.summary}</p>
        </div>
      </div>

      <div className="grid border-t border-line sm:grid-cols-2">
        {a.criteria.map((c) => (
          <div key={c.id} className="border-b border-line p-4 sm:odd:border-r">
            <div className="flex items-baseline justify-between gap-3">
              <p className="text-sm font-medium">{c.name}</p>
              <span className="text-xl font-semibold tabular-nums">{formatBand(c.band)}</span>
            </div>
            {c.comment && (
              <p className="mt-1.5 text-xs leading-relaxed text-muted">{c.comment}</p>
            )}
          </div>
        ))}
      </div>

      <div className="space-y-5 p-5">
        {a.improvements && a.improvements.length > 0 && (
          <List title="What would raise the band" items={a.improvements} ordered />
        )}
        {a.strengths && a.strengths.length > 0 && (
          <List title="Strengths" items={a.strengths} />
        )}
        {a.corrections && a.corrections.length > 0 && (
          <div>
            <SectionLabel>Corrections</SectionLabel>
            <ul className="mt-2 space-y-2.5">
              {a.corrections.map((c, i) => (
                <li key={i} className="text-sm leading-relaxed">
                  <span className="text-red-600 line-through decoration-red-400/60 dark:text-red-400">
                    {c.original}
                  </span>{" "}
                  → <span className="font-medium text-emerald-700 dark:text-emerald-400">{c.corrected}</span>
                  {c.explanation && (
                    <span className="block text-xs text-muted">{c.explanation}</span>
                  )}
                </li>
              ))}
            </ul>
          </div>
        )}
        {a.notes && a.notes.length > 0 && (
          <div className="space-y-1 rounded-lg bg-surface-2/60 px-3 py-2 text-xs text-muted">
            {a.notes.map((n) => (
              <p key={n}>{n}</p>
            ))}
          </div>
        )}
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end">
          <Button size="sm" variant="ghost" onClick={() => void again()}>
            Mark again
          </Button>
        </div>
      </div>
    </Card>
  );
}

function List({
  title,
  items,
  ordered,
}: {
  title: string;
  items: string[];
  ordered?: boolean;
}) {
  return (
    <div>
      <SectionLabel>{title}</SectionLabel>
      <ul className="mt-2 space-y-1.5 text-sm leading-relaxed">
        {items.map((s, i) => (
          <li key={i} className="flex gap-2">
            <span className="w-4 shrink-0 text-muted tabular-nums">
              {ordered ? `${i + 1}.` : "•"}
            </span>
            <span>{s}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
