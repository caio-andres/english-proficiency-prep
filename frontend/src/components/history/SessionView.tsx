"use client";

import { useEffect, useMemo, useState } from "react";
import { api, ApiError, OFFLINE_MESSAGE } from "@/lib/api";
import type {
  Attempt,
  Grade,
  GradeItem,
  Option,
  Result,
  SpeakingDetail,
  Visual,
} from "@/lib/types";
import { AssessmentPanel } from "@/components/AssessmentPanel";
import { ChecklistPanel } from "@/components/ChecklistPanel";
import { FindingsPanel } from "@/components/FindingsPanel";
import { Breakdown } from "@/components/test/Breakdown";
import { formatClock } from "@/components/test/TestRunner";
import { TaskVisual } from "@/components/writing/TaskVisual";
import {
  Alert,
  ButtonLink,
  Card,
  cx,
  formatBand,
  Loading,
  MODULE_META,
  PageHeader,
  Segmented,
  SectionLabel,
} from "@/components/ui";

/** Review of one saved session: a Writing attempt or a paper/interview. */
export function SessionView({
  kind,
  id,
}: {
  kind: "attempt" | "result";
  id: number;
}) {
  const [attempt, setAttempt] = useState<Attempt | null>(null);
  const [result, setResult] = useState<Result | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!Number.isInteger(id)) return;
    const load =
      kind === "attempt"
        ? api.attempt(id).then(setAttempt)
        : api.result(id).then(setResult);
    load.catch((e: unknown) =>
      setError(
        e instanceof ApiError && e.status === 404
          ? "This session no longer exists."
          : OFFLINE_MESSAGE,
      ),
    );
  }, [kind, id]);

  if (!Number.isInteger(id)) return <Alert>Not a session id.</Alert>;
  if (error) return <Alert>{error}</Alert>;
  if (attempt) return <AttemptView a={attempt} />;
  if (result) {
    return result.module === "speaking" ? (
      <SpeakingView r={result} />
    ) : (
      <PaperView r={result} />
    );
  }
  return <Loading />;
}

function when(iso: string) {
  return new Date(iso).toLocaleString("en-GB", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function Back() {
  return (
    <ButtonLink href="/history" size="sm" variant="ghost">
      ← Progress
    </ButtonLink>
  );
}

// ── Writing ────────────────────────────────────────────────────────────

function AttemptView({ a }: { a: Attempt }) {
  const [visual, setVisual] = useState<Visual | null>(null);
  const [panel, setPanel] = useState<"findings" | "structure">("findings");

  useEffect(() => {
    if (a.task !== "task1" || !a.refId) return;
    api
      .visuals()
      .then((vs) => setVisual(vs.find((v) => v.id === a.refId) ?? null))
      .catch(() => {});
  }, [a.task, a.refId]);

  const rep = a.report;
  return (
    <div>
      <PageHeader
        eyebrow={`Writing · ${when(a.createdAt)}${a.durationSeconds ? ` · ${formatClock(a.durationSeconds)}` : ""}`}
        title={a.task === "task1" ? "Task 1 — report" : "Task 2 — essay"}
        actions={<Back />}
      />

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)]">
        <div className="space-y-6">
          <Card className="p-5 sm:p-6">
            <SectionLabel>The task</SectionLabel>
            <p className="mt-2 text-[15px] font-medium leading-relaxed">
              {a.prompt || "No prompt was saved."}
            </p>
            {visual && (
              <div className="mt-4">
                <TaskVisual v={visual} />
              </div>
            )}
          </Card>

          <Card className="p-5 sm:p-6">
            <div className="mb-3 flex items-baseline justify-between">
              <SectionLabel>Your answer</SectionLabel>
              <span className="text-xs text-muted">
                {a.wordCount} words · {a.errors} errors · {a.warnings} warnings
              </span>
            </div>
            <div className="whitespace-pre-wrap font-serif text-[16px] leading-8">
              {a.answer}
            </div>
          </Card>
        </div>

        <div className="space-y-6">
          <AssessmentPanel subject="attempt" id={a.id} initial={a.assessment} />

          {(a.selfBand !== undefined || a.teacherBand !== undefined) && (
            <Card className="flex flex-wrap gap-8 p-5">
              {a.selfBand !== undefined && (
                <div>
                  <SectionLabel>Your own band</SectionLabel>
                  <p className="mt-1 text-2xl font-semibold tabular-nums">
                    {formatBand(a.selfBand)}
                  </p>
                  {a.notes && <p className="text-xs text-muted">{a.notes}</p>}
                </div>
              )}
              {a.teacherBand !== undefined && (
                <div>
                  <SectionLabel>Teacher&apos;s band</SectionLabel>
                  <p className="mt-1 text-2xl font-semibold tabular-nums">
                    {formatBand(a.teacherBand)}
                  </p>
                </div>
              )}
            </Card>
          )}

          {rep && (
            <Card className="p-5">
              <div className="mb-4">
                <Segmented
                  size="sm"
                  value={panel}
                  onChange={setPanel}
                  options={[
                    {
                      value: "findings",
                      label: `Language · ${rep.findings.filter((f) => f.severity !== "hint").length}`,
                    },
                    {
                      value: "structure",
                      label: `Structure · ${rep.checklist.filter((c) => c.passed).length}/${rep.checklist.length}`,
                    },
                  ]}
                />
              </div>
              {panel === "findings" ? (
                <FindingsPanel findings={rep.findings} compact />
              ) : (
                <ChecklistPanel checklist={rep.checklist} />
              )}
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}

// ── Speaking ───────────────────────────────────────────────────────────

const SPEAKING_LABEL: Record<keyof SpeakingDetail["criteria"], string> = {
  fluency: "FC",
  lexical: "LR",
  grammar: "GRA",
  pronunciation: "P",
};

function SpeakingView({ r }: { r: Result }) {
  const d = r.detail as SpeakingDetail | undefined;
  const self = d
    ? (Object.keys(SPEAKING_LABEL) as (keyof SpeakingDetail["criteria"])[]).filter(
        (k) => d.criteria[k] > 0,
      )
    : [];
  return (
    <div>
      <PageHeader
        eyebrow={`Speaking · ${when(r.createdAt)}${r.durationSeconds ? ` · ${formatClock(r.durationSeconds)}` : ""}`}
        title={r.title}
        actions={<Back />}
      />
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
        <div className="space-y-3">
          {!d || d.answers.length === 0 ? (
            <Alert tone="info">No answers were saved with this interview.</Alert>
          ) : (
            d.answers.map((a, i) => (
              <Card key={i} className="p-4">
                <div className="flex items-baseline gap-2">
                  <span className="rounded-md bg-speaking/10 px-1.5 py-0.5 text-[11px] font-semibold text-speaking">
                    Part {a.part}
                  </span>
                  <p className="flex-1 text-sm font-medium">{a.question}</p>
                  <span className="font-mono text-xs text-muted">{formatClock(a.seconds)}</span>
                </div>
                <p className="mt-3 text-sm leading-relaxed text-muted">
                  {a.transcript || <em>No transcript — speech recognition was off.</em>}
                </p>
              </Card>
            ))
          )}
        </div>
        <div className="space-y-6">
          <AssessmentPanel subject="result" id={r.id} initial={r.assessment} />
          {d && self.length > 0 && (
            <Card className="p-5">
              <SectionLabel>Your own marking</SectionLabel>
              <div className="mt-3 flex flex-wrap gap-6">
                {self.map((k) => (
                  <div key={k}>
                    <p className="text-xs text-muted">{SPEAKING_LABEL[k]}</p>
                    <p className="text-xl font-semibold tabular-nums">
                      {formatBand(d.criteria[k])}
                    </p>
                  </div>
                ))}
                {r.band !== undefined && (
                  <div className="ml-auto text-right">
                    <p className="text-xs text-muted">Band</p>
                    <p className="text-xl font-semibold tabular-nums">{formatBand(r.band)}</p>
                  </div>
                )}
              </div>
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}

// ── Listening and Reading ──────────────────────────────────────────────

function PaperView({ r }: { r: Result }) {
  const g = r.detail as Grade | undefined;
  const [only, setOnly] = useState<"wrong" | "all">("wrong");
  const meta = MODULE_META[r.module];

  const bySection = useMemo(() => {
    const out = new Map<number, GradeItem[]>();
    for (const it of g?.items ?? []) {
      if (only === "wrong" && it.correct) continue;
      const k = it.section ?? 0;
      out.set(k, [...(out.get(k) ?? []), it]);
    }
    return [...out.entries()].sort(([a], [b]) => a - b);
  }, [g, only]);

  return (
    <div>
      <PageHeader
        eyebrow={`${meta.label} · ${when(r.createdAt)}`}
        title={r.title}
        actions={<Back />}
      />

      <Card className="mb-6 overflow-hidden">
        <div className="flex flex-wrap items-center gap-6 p-6">
          <div>
            <SectionLabel>Band</SectionLabel>
            <p className="mt-1 text-5xl font-semibold tabular-nums">{formatBand(r.band)}</p>
          </div>
          <div className="h-14 w-px bg-line" />
          <div>
            <SectionLabel>Raw score</SectionLabel>
            <p className="mt-1 text-2xl font-semibold tabular-nums">
              {r.score}
              <span className="text-base text-muted"> / {r.maxScore}</span>
            </p>
          </div>
          {r.durationSeconds > 0 && (
            <div>
              <SectionLabel>Time</SectionLabel>
              <p className="mt-1 text-2xl font-semibold tabular-nums">
                {formatClock(r.durationSeconds)}
              </p>
            </div>
          )}
        </div>
        {g && (
          <div className="grid gap-6 border-t border-line p-6 md:grid-cols-2">
            <Breakdown
              title={r.module === "reading" ? "By passage" : "By part"}
              parts={g.sections ?? []}
            />
            <Breakdown title="By question type" parts={g.types ?? []} />
          </div>
        )}
      </Card>

      {!g ? (
        <Alert tone="info">The answers for this paper were not saved.</Alert>
      ) : (
        <>
          <div className="mb-3 flex items-center gap-3">
            <SectionLabel className="mr-auto">Answers</SectionLabel>
            <Segmented
              size="sm"
              value={only}
              onChange={setOnly}
              options={[
                { value: "wrong", label: `Mistakes · ${g.max - g.score}` },
                { value: "all", label: `All · ${g.max}` },
              ]}
            />
          </div>
          {bySection.length === 0 ? (
            <Card className="p-8 text-center text-sm text-muted">
              No mistakes on this paper.
            </Card>
          ) : (
            <div className="space-y-6">
              {bySection.map(([sec, items]) => (
                <Card key={sec} className="divide-y divide-line">
                  <p className="px-5 py-3 text-sm font-semibold">
                    {g.sections?.[sec - 1]?.label ?? "Questions"}
                  </p>
                  {items.map((it) => (
                    <ItemRow key={it.number} it={it} />
                  ))}
                </Card>
              ))}
            </div>
          )}
        </>
      )}
    </div>
  );
}

/** An answer key as the candidate would recognise it: "B — the café". */
function label(key: string, options?: Option[]) {
  const o = options?.find((x) => x.key.toLowerCase() === key.trim().toLowerCase());
  return o ? `${o.key} — ${o.text}` : key;
}

function ItemRow({ it }: { it: GradeItem }) {
  return (
    <div className="flex gap-4 px-5 py-3.5">
      <span
        className={cx(
          "grid size-7 shrink-0 place-items-center rounded-md text-[11px] font-semibold tabular-nums text-white",
          it.correct ? "bg-emerald-500" : "bg-red-500",
        )}
      >
        {it.number}
      </span>
      <div className="min-w-0 flex-1 space-y-1 text-sm">
        {it.prompt && <p className="font-medium">{it.prompt}</p>}
        <p>
          <span className="text-muted">You: </span>
          <span
            className={cx(
              it.correct
                ? "text-emerald-700 dark:text-emerald-400"
                : "text-red-600 line-through decoration-red-400/60 dark:text-red-400",
            )}
          >
            {it.given ? label(it.given, it.options) : "(blank)"}
          </span>
          {!it.correct && (
            <>
              <span className="text-muted"> · Answer: </span>
              <span className="font-medium text-emerald-700 dark:text-emerald-400">
                {it.answer.map((x) => label(x, it.options)).join(" / ")}
              </span>
            </>
          )}
        </p>
        {it.explanation && (
          <p className="text-xs leading-relaxed text-muted">{it.explanation}</p>
        )}
      </div>
    </div>
  );
}
