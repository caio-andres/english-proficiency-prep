"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { ReactNode } from "react";
import { api, ApiError } from "@/lib/api";
import type { GradeItem, Section, SubmitResult, Test } from "@/lib/types";
import {
  Alert,
  Button,
  Card,
  cx,
  formatBand,
  MODULE_META,
  SectionLabel,
} from "@/components/ui";
import { Breakdown } from "./Breakdown";
import { QuestionGroupView } from "./QuestionGroup";

export function formatClock(total: number) {
  const sign = total < 0 ? "-" : "";
  const abs = Math.abs(total);
  const h = Math.floor(abs / 3600);
  const m = Math.floor((abs % 3600) / 60);
  const s = abs % 60;
  const mm = String(m).padStart(2, "0");
  const ss = String(s).padStart(2, "0");
  return h > 0 ? `${sign}${h}:${mm}:${ss}` : `${sign}${mm}:${ss}`;
}

interface Props {
  test: Test;
  section: number;
  onSection: (i: number) => void;
  /** Side-by-side source and questions (Reading) or stacked (Listening). */
  layout: "split" | "stacked";
  /** Countdown with auto-submit, as on the real paper. Omit to count up. */
  limitSeconds?: number;
  /** The passage, for split layouts. */
  renderSource?: (s: Section) => ReactNode;
  /** Rendered above the questions on every section (the audio player). */
  top?: ReactNode;
  /** Shown under each section once the test is marked (transcripts). */
  renderReviewExtra?: (s: Section) => ReactNode;
  onExit: () => void;
  onSubmitted?: () => void;
}

export function TestRunner({
  test,
  section,
  onSection,
  layout,
  limitSeconds,
  renderSource,
  top,
  renderReviewExtra,
  onExit,
  onSubmitted,
}: Props) {
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [elapsed, setElapsed] = useState(0);
  const [result, setResult] = useState<SubmitResult | null>(null);
  const [confirming, setConfirming] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const total = useMemo(
    () =>
      test.sections.reduce(
        (n, s) => n + s.groups.reduce((m, g) => m + g.questions.length, 0),
        0,
      ),
    [test],
  );
  const answered = Object.values(answers).filter((v) => v.trim()).length;

  const submit = useCallback(async () => {
    setSaving(true);
    setConfirming(false);
    setError(null);
    try {
      const r = await api.submitTest(test.id, answers, elapsed);
      setResult(r);
      onSubmitted?.();
      window.scrollTo({ top: 0, behavior: "smooth" });
    } catch (e) {
      setError(
        e instanceof ApiError
          ? `Could not submit: ${e.message}`
          : "Could not reach the API to mark the test. Your answers are still here — try again.",
      );
    } finally {
      setSaving(false);
    }
  }, [answers, elapsed, test.id, onSubmitted]);

  // Read the latest submit from the interval without restarting it.
  const submitRef = useRef(submit);
  useEffect(() => {
    submitRef.current = submit;
  }, [submit]);

  const autoSubmitted = useRef(false);
  useEffect(() => {
    if (result) return;
    const id = setInterval(() => {
      setElapsed((e) => {
        const next = e + 1;
        if (limitSeconds && next >= limitSeconds && !autoSubmitted.current) {
          autoSubmitted.current = true;
          // Out of the state updater: submitting sets state itself.
          setTimeout(() => void submitRef.current(), 0);
        }
        return next;
      });
    }, 1000);
    return () => clearInterval(id);
  }, [result, limitSeconds]);

  const review = useMemo(
    () =>
      result
        ? new Map<number, GradeItem>(result.grade.items.map((i) => [i.number, i]))
        : undefined,
    [result],
  );

  const jump = (n: number) => {
    const idx = test.sections.findIndex((s) =>
      s.groups.some((g) => g.questions.some((q) => q.number === n)),
    );
    if (idx >= 0) onSection(idx);
    setTimeout(() => {
      const el = document.getElementById(`q-${n}`);
      el?.scrollIntoView({ behavior: "smooth", block: "center" });
      el?.querySelector<HTMLElement>("input, button")?.focus({
        preventScroll: true,
      });
    }, 50);
  };

  const current = test.sections[section];
  const remaining = limitSeconds ? limitSeconds - elapsed : null;
  const meta = MODULE_META[test.module];

  const questions = (
    <div className="space-y-8">
      {current.groups.map((g, i) => (
        <QuestionGroupView
          key={i}
          group={g}
          answers={answers}
          onAnswer={(n, v) =>
            setAnswers((a) => ({ ...a, [String(n)]: v }))
          }
          review={review}
        />
      ))}
      {result && renderReviewExtra?.(current)}
    </div>
  );

  return (
    <div className="pb-28">
      {/* ── Test bar ─────────────────────────────────────────────────── */}
      <div className="sticky top-14 z-20 -mx-4 mb-6 border-b border-line bg-canvas/90 px-4 py-3 backdrop-blur-md sm:-mx-6 sm:px-6">
        <div className="flex flex-wrap items-center gap-3">
          <button
            onClick={onExit}
            className="text-sm text-muted hover:text-ink"
            aria-label="Back to tests"
          >
            ←
          </button>
          <div className="min-w-0">
            <p className={cx("text-[11px] font-semibold uppercase tracking-wide", meta.text)}>
              {meta.label}
            </p>
            <p className="truncate text-sm font-semibold">{test.title}</p>
          </div>

          <div className="mx-auto flex gap-1 overflow-x-auto">
            {test.sections.map((s, i) => {
              const nums = s.groups.flatMap((g) => g.questions.map((q) => q.number));
              const done = nums.filter((n) => answers[n]?.trim()).length;
              return (
                <button
                  key={s.title}
                  onClick={() => onSection(i)}
                  className={cx(
                    "rounded-lg px-3 py-1.5 text-sm transition-colors",
                    i === section
                      ? "bg-surface font-medium shadow-sm ring-1 ring-line"
                      : "text-muted hover:text-ink",
                  )}
                >
                  {s.title}
                  <span className="ml-1.5 text-[11px] tabular-nums text-muted">
                    {done}/{nums.length}
                  </span>
                </button>
              );
            })}
          </div>

          <div className="flex items-center gap-3">
            <span
              className={cx(
                "font-mono text-lg tabular-nums",
                remaining !== null && remaining <= 300 && !result
                  ? "text-red-600 dark:text-red-400"
                  : "text-ink",
              )}
              title={remaining !== null ? "Time remaining" : "Time elapsed"}
            >
              {formatClock(remaining ?? elapsed)}
            </span>
            {!result && (
              <Button
                variant="primary"
                size="sm"
                disabled={saving}
                onClick={() =>
                  answered < total ? setConfirming(true) : void submit()
                }
              >
                {saving ? "Marking…" : "Submit"}
              </Button>
            )}
          </div>
        </div>

        {confirming && (
          <div className="mt-3 flex flex-wrap items-center gap-3 rounded-xl border border-line bg-surface px-4 py-2.5 text-sm">
            <span>
              {total - answered} question{total - answered === 1 ? "" : "s"}{" "}
              unanswered. In the exam a blank scores zero — a guess might not.
            </span>
            <span className="ml-auto flex gap-2">
              <Button size="sm" variant="ghost" onClick={() => setConfirming(false)}>
                Keep going
              </Button>
              <Button size="sm" variant="primary" onClick={() => void submit()}>
                Submit anyway
              </Button>
            </span>
          </div>
        )}
      </div>

      {error && (
        <div className="mb-6">
          <Alert>{error}</Alert>
        </div>
      )}

      {result && (
        <ResultSummary
          result={result}
          test={test}
          elapsed={elapsed}
          onExit={onExit}
        />
      )}

      {top}

      {/* ── Section body ─────────────────────────────────────────────── */}
      {layout === "split" && renderSource ? (
        <div className="grid gap-6 lg:grid-cols-2">
          <Card className="scroll-thin p-6 lg:sticky lg:top-40 lg:max-h-[calc(100vh-12rem)] lg:overflow-y-auto sm:p-8">
            {renderSource(current)}
          </Card>
          <div>{questions}</div>
        </div>
      ) : (
        <div className="mx-auto max-w-3xl">
          {current.context && (
            <p className="mb-6 text-sm text-muted">{current.context}</p>
          )}
          {questions}
        </div>
      )}

      {/* ── Question navigator ───────────────────────────────────────── */}
      <nav className="fixed inset-x-0 bottom-0 z-20 border-t border-line bg-canvas/95 backdrop-blur-md">
        <div className="scroll-thin mx-auto flex max-w-7xl items-center gap-4 overflow-x-auto px-4 py-2.5 sm:px-6">
          {test.sections.map((s, si) => (
            <div key={s.title} className="flex shrink-0 items-center gap-1">
              <span className="mr-1 text-[11px] font-medium text-muted">
                {s.title.replace("Passage", "P").replace("Part", "Pt")}
              </span>
              {s.groups.flatMap((g) =>
                g.questions.map((q) => {
                  const item = review?.get(q.number);
                  const has = !!answers[q.number]?.trim();
                  return (
                    <button
                      key={q.number}
                      onClick={() => jump(q.number)}
                      className={cx(
                        "grid size-7 place-items-center rounded-md text-[11px] font-semibold tabular-nums transition-colors",
                        item
                          ? item.correct
                            ? "bg-emerald-500 text-white"
                            : "bg-red-500 text-white"
                          : has
                            ? "bg-ink text-canvas"
                            : "bg-surface text-muted ring-1 ring-line hover:text-ink",
                        si === section && !item && "ring-accent/40",
                      )}
                    >
                      {q.number}
                    </button>
                  );
                }),
              )}
            </div>
          ))}
        </div>
      </nav>
    </div>
  );
}

function ResultSummary({
  result,
  test,
  elapsed,
  onExit,
}: {
  result: SubmitResult;
  test: Test;
  elapsed: number;
  onExit: () => void;
}) {
  const correct = new Set(
    result.grade.items.filter((i) => i.correct).map((i) => i.number),
  );
  return (
    <Card className="mb-8 overflow-hidden">
      <div className="flex flex-wrap items-center gap-6 p-6">
        <div>
          <SectionLabel>Estimated band</SectionLabel>
          <p className="mt-1 text-5xl font-semibold tabular-nums">
            {formatBand(result.band)}
          </p>
        </div>
        <div className="h-14 w-px bg-line" />
        <div>
          <SectionLabel>Raw score</SectionLabel>
          <p className="mt-1 text-2xl font-semibold tabular-nums">
            {result.grade.score}
            <span className="text-base text-muted"> / {result.grade.max}</span>
          </p>
        </div>
        <div>
          <SectionLabel>Time</SectionLabel>
          <p className="mt-1 text-2xl font-semibold tabular-nums">
            {formatClock(elapsed)}
          </p>
        </div>
        <div className="ml-auto flex gap-2">
          <Button onClick={onExit}>Back to tests</Button>
        </div>
      </div>
      <div className="grid border-t border-line sm:grid-cols-4">
        {test.sections.map((s) => {
          const nums = s.groups.flatMap((g) => g.questions.map((q) => q.number));
          const ok = nums.filter((n) => correct.has(n)).length;
          return (
            <div key={s.title} className="border-line px-6 py-3 sm:border-r last:border-r-0">
              <p className="text-xs text-muted">{s.title}</p>
              <p className="font-semibold tabular-nums">
                {ok}/{nums.length}
              </p>
            </div>
          );
        })}
      </div>
      {result.grade.types && result.grade.types.length > 1 && (
        <Breakdown
          title="By question type — where the marks go"
          parts={result.grade.types}
          className="border-t border-line px-6 py-4"
        />
      )}
      <p className="border-t border-line bg-surface-2/50 px-6 py-3 text-xs text-muted">
        Saved to Progress, where you can review it later. Band from the
        published IELTS conversion table. Wrong answers are
        highlighted below with the correct answer and where it comes from.
      </p>
    </Card>
  );
}
