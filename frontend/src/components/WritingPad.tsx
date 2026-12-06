"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError, OFFLINE_MESSAGE } from "@/lib/api";
import { WRITING_CRITERIA } from "@/lib/bands";
import {
  TASK_SECONDS,
  type RandomEssay,
  type Report,
  type Task,
  type Visual,
} from "@/lib/types";
import { AssessmentPanel } from "./AssessmentPanel";
import { ChecklistPanel } from "./ChecklistPanel";
import { CriteriaRater, criteriaBand } from "./CriteriaRater";
import { FindingsPanel } from "./FindingsPanel";
import { Timer } from "./Timer";
import { TaskVisual } from "./writing/TaskVisual";
import {
  Alert,
  Button,
  Card,
  cx,
  formatBand,
  PageHeader,
  Segmented,
  SectionLabel,
} from "./ui";

/** How long to wait after the last keystroke before analysing. */
const DEBOUNCE_MS = 700;

const SPEC: Record<Task, { minutes: number; min: number; target: number }> = {
  task1: { minutes: 20, min: 150, target: 170 },
  task2: { minutes: 40, min: 250, target: 280 },
};

const TYPE_LABEL: Record<string, string> = {
  opinion: "Opinion (agree / disagree)",
  discussion: "Discussion (both views + opinion)",
  evaluation: "Advantages vs disadvantages",
  "problem-solution": "Problem & solution",
  "two-part": "Two-part question",
};

export function WritingPad() {
  const [task, setTask] = useState<Task>("task1");
  const [visual, setVisual] = useState<Visual | null>(null);
  const [essay, setEssay] = useState<RandomEssay | null>(null);
  const [custom, setCustom] = useState<string | null>(null);
  const [answer, setAnswer] = useState("");
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [savedId, setSavedId] = useState<number | null>(null);
  const [panel, setPanel] = useState<"findings" | "structure">("findings");
  const [reveal, setReveal] = useState(false);
  const [scores, setScores] = useState<Record<string, number>>({});
  const [bandSaved, setBandSaved] = useState(false);

  // How long the attempt actually took — the number worth watching in
  // the final weeks.
  const startedAt = useRef<number | null>(null);

  // ── Prompts ──────────────────────────────────────────────────────────
  const fetchPrompt = useCallback(async (t: Task, not?: string) => {
    try {
      if (t === "task1") {
        const v = await api.randomVisual(not);
        setVisual(v);
      } else {
        const e = await api.randomEssay();
        setEssay(e);
      }
      setCustom(null);
      setError(null);
    } catch {
      setError(OFFLINE_MESSAGE);
    }
  }, []);

  // First prompt for each task. Written out rather than calling
  // fetchPrompt so every state update stays inside a promise callback.
  useEffect(() => {
    let live = true;
    const load: Promise<void> =
      task === "task1"
        ? api.randomVisual().then((v) => {
            if (live) setVisual(v);
          })
        : api.randomEssay().then((e) => {
            if (live) setEssay(e);
          });
    load
      .then(() => {
        if (!live) return;
        setCustom(null);
        setError(null);
      })
      .catch(() => {
        if (live) setError(OFFLINE_MESSAGE);
      });
    return () => {
      live = false;
    };
  }, [task]);

  // ── Live analysis ────────────────────────────────────────────────────
  // Aborts in flight so a fast typist never sees a stale report land.
  useEffect(() => {
    if (answer.trim() === "") return;
    const ctl = new AbortController();
    const id = setTimeout(() => {
      api
        .analyse(task, answer)
        .then((r) => {
          if (!ctl.signal.aborted) {
            setReport(r);
            setError(null);
          }
        })
        .catch((e: unknown) => {
          if (ctl.signal.aborted) return;
          setError(e instanceof ApiError ? `API: ${e.message}` : OFFLINE_MESSAGE);
        });
    }, DEBOUNCE_MS);
    return () => {
      ctl.abort();
      clearTimeout(id);
    };
  }, [answer, task]);

  const promptText =
    custom ??
    (task === "task1" ? (visual?.prompt ?? "") : (essay?.essay.question ?? ""));

  const resetAttempt = () => {
    setAnswer("");
    setReport(null);
    setSavedId(null);
    setReveal(false);
    setScores({});
    setBandSaved(false);
    startedAt.current = null;
  };

  const submit = async () => {
    if (answer.trim() === "") return;
    setSaving(true);
    setError(null);
    try {
      const res = await api.submit({
        task,
        prompt: promptText,
        // Lets the examiner see the chart data or the question type.
        refId:
          custom !== null
            ? ""
            : task === "task1"
              ? (visual?.id ?? "")
              : (essay?.essay.id ?? ""),
        answer,
        durationSeconds:
          startedAt.current !== null
            ? Math.round((Date.now() - startedAt.current) / 1000)
            : 0,
      });
      setSavedId(res.id);
      setReport(res.report);
      setReveal(true);
    } catch (e: unknown) {
      setError(e instanceof ApiError ? `Could not save: ${e.message}` : "Could not save.");
    } finally {
      setSaving(false);
    }
  };

  const criteria = WRITING_CRITERIA[task];
  const selfBand = criteriaBand(criteria, scores);

  const saveBand = async () => {
    if (savedId === null || selfBand === undefined) return;
    try {
      await api.setBands(savedId, {
        selfBand,
        notes: criteria.map((c) => `${c.short} ${scores[c.id]}`).join(" · "),
      });
      setBandSaved(true);
    } catch {
      setError("Could not save the band.");
    }
  };

  // Derived, not stored: an empty textarea has no report by definition.
  const shown = answer.trim() === "" ? null : report;
  const spec = SPEC[task];
  const words = shown?.wordCount ?? 0;
  const passed = shown?.checklist.filter((c) => c.passed).length ?? 0;

  return (
    <div>
      <PageHeader
        eyebrow="IELTS Academic · Writing · 60 minutes in total"
        title="Writing"
        actions={
          <Segmented
            value={task}
            onChange={(t) => {
              setTask(t);
              resetAttempt();
            }}
            options={[
              { value: "task1", label: "Task 1 · Report" },
              { value: "task2", label: "Task 2 · Essay" },
            ]}
          />
        }
      >
        {task === "task1"
          ? "Describe a graph, table, chart or process in at least 150 words. Report what the data shows — no opinions, no causes."
          : "Write an argumentative essay of at least 250 words. It carries twice the weight of Task 1."}
      </PageHeader>

      {error && (
        <div className="mb-6">
          <Alert>{error}</Alert>
        </div>
      )}

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
        {/* ── Prompt ─────────────────────────────────────────────────── */}
        <div className="lg:sticky lg:top-20 lg:self-start">
          <Card className="p-5 sm:p-6">
            <div className="mb-4 flex flex-wrap items-center gap-2">
              <SectionLabel className="mr-auto">
                Writing {task === "task1" ? "Task 1" : "Task 2"}
              </SectionLabel>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => {
                  void fetchPrompt(task, visual?.id);
                  resetAttempt();
                }}
              >
                New prompt
              </Button>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => setCustom(custom === null ? "" : null)}
              >
                {custom === null ? "Use my own" : "Use the bank"}
              </Button>
            </div>

            <div className="space-y-3 text-[15px] leading-relaxed">
              <p className="text-sm text-muted">
                You should spend about {spec.minutes} minutes on this task.
              </p>

              {custom !== null ? (
                <textarea
                  value={custom}
                  onChange={(e) => setCustom(e.target.value)}
                  rows={4}
                  placeholder={
                    task === "task1"
                      ? "Paste the Task 1 instructions for the chart you are working from."
                      : "Paste the essay question."
                  }
                  className="w-full resize-y rounded-lg border border-line bg-surface-2/50 p-3 text-sm outline-none focus:border-accent"
                />
              ) : task === "task1" ? (
                visual && (
                  <>
                    <p className="font-medium">{visual.prompt}</p>
                    <p>
                      Summarise the information by selecting and reporting the
                      main features, and make comparisons where relevant.
                    </p>
                  </>
                )
              ) : (
                essay && (
                  <>
                    <p>Write about the following topic:</p>
                    <blockquote className="rounded-lg bg-surface-2 px-4 py-3 font-serif text-[16px] font-medium leading-relaxed">
                      {essay.essay.question}
                    </blockquote>
                    <p>
                      Give reasons for your answer and include any relevant
                      examples from your own knowledge or experience.
                    </p>
                  </>
                )
              )}

              <p className="font-medium">Write at least {spec.min} words.</p>
            </div>

            {task === "task1" && custom === null && visual && (
              <div className="mt-5">
                <TaskVisual v={visual} />
              </div>
            )}

            {custom === null && (
              <details
                className="mt-5 rounded-xl border border-line p-4"
                open={reveal}
                onToggle={(e) => setReveal((e.target as HTMLDetailsElement).open)}
              >
                <summary className="cursor-pointer text-sm font-medium">
                  {task === "task1"
                    ? "What an examiner expects to see"
                    : "Question type and structure"}
                </summary>
                <div className="mt-3 space-y-2 text-sm leading-relaxed text-muted">
                  {task === "task1" &&
                    visual?.keyFeatures.map((k) => (
                      <p key={k} className="flex gap-2">
                        <span className="text-writing">•</span>
                        {k}
                      </p>
                    ))}
                  {task === "task2" && essay && (
                    <>
                      <p>
                        <span className="font-semibold text-ink">
                          {TYPE_LABEL[essay.essay.type] ?? essay.essay.type}
                        </span>{" "}
                        · {essay.essay.topic}
                      </p>
                      <p>{essay.structure}</p>
                      {essay.essay.guidance && <p>{essay.essay.guidance}</p>}
                    </>
                  )}
                </div>
              </details>
            )}
          </Card>
        </div>

        {/* ── Answer ─────────────────────────────────────────────────── */}
        <div className="space-y-6">
          <Card className="overflow-hidden">
            <div className="flex items-center gap-3 border-b border-line px-4 py-2.5">
              <Timer key={task} seconds={TASK_SECONDS[task]} />
              <span className="ml-auto font-mono text-sm tabular-nums">
                <span
                  className={cx(
                    "font-semibold",
                    words < spec.min
                      ? "text-red-600 dark:text-red-400"
                      : words < spec.target
                        ? "text-amber-600 dark:text-amber-400"
                        : "text-emerald-600 dark:text-emerald-400",
                  )}
                >
                  {words}
                </span>
                <span className="text-muted"> / {spec.min} words</span>
              </span>
            </div>

            <textarea
              value={answer}
              onChange={(e) => {
                if (startedAt.current === null) startedAt.current = Date.now();
                setAnswer(e.target.value);
              }}
              rows={22}
              spellCheck={false}
              placeholder={
                "Separate paragraphs with a blank line.\n\n" +
                (task === "task1"
                  ? "1  Paraphrase the prompt\n2  Overview — the main trends, no numbers\n3  Details, first group\n4  Details, second group"
                  : "1  Paraphrase the question + your position\n2  First main idea: claim, explanation, example\n3  Second main idea\n4  Conclusion")
              }
              className="block w-full resize-y bg-transparent px-5 py-4 font-serif text-[16px] leading-8 outline-none placeholder:font-sans placeholder:text-sm placeholder:leading-7 placeholder:text-muted/70"
            />

            <div className="flex flex-wrap items-center gap-3 border-t border-line px-4 py-2.5 text-xs">
              {shown ? (
                <span className="flex gap-3 font-medium">
                  <span className="text-red-600 dark:text-red-400">
                    {shown.counts.errors} errors
                  </span>
                  <span className="text-amber-600 dark:text-amber-400">
                    {shown.counts.warnings} warnings
                  </span>
                  <span className="text-muted">
                    {shown.paragraphs} paragraph{shown.paragraphs === 1 ? "" : "s"}
                  </span>
                </span>
              ) : (
                <span className="text-muted">Feedback appears as you type.</span>
              )}
              <div className="ml-auto flex gap-2">
                <Button size="sm" variant="ghost" onClick={resetAttempt}>
                  Clear
                </Button>
                <Button
                  size="sm"
                  variant="primary"
                  onClick={() => void submit()}
                  disabled={saving || answer.trim() === "" || savedId !== null}
                >
                  {savedId !== null ? "Saved" : saving ? "Saving…" : "Finish & save"}
                </Button>
              </div>
            </div>
          </Card>

          {savedId !== null && (
            <AssessmentPanel key={savedId} subject="attempt" id={savedId} />
          )}

          {savedId !== null && (
            <Card className="p-5">
              <div className="mb-4 flex items-baseline justify-between">
                <SectionLabel>Your own marking (optional — compare with the examiner)</SectionLabel>
                {bandSaved && (
                  <span className="text-xs font-medium text-emerald-600 dark:text-emerald-400">
                    Band {formatBand(selfBand)} saved
                  </span>
                )}
              </div>
              <CriteriaRater
                criteria={criteria}
                values={scores}
                onChange={(id, b) => {
                  setScores((s) => ({ ...s, [id]: b }));
                  setBandSaved(false);
                }}
              />
              <div className="mt-4 flex justify-end">
                <Button
                  variant="primary"
                  size="sm"
                  disabled={selfBand === undefined || bandSaved}
                  onClick={() => void saveBand()}
                >
                  Save band
                </Button>
              </div>
            </Card>
          )}

          {shown && (
            <Card className="p-5">
              <div className="mb-4 flex items-center justify-between">
                <Segmented
                  size="sm"
                  value={panel}
                  onChange={setPanel}
                  options={[
                    {
                      value: "findings",
                      label: `Language · ${shown.findings.filter((f) => f.severity !== "hint").length}`,
                    },
                    {
                      value: "structure",
                      label: `Structure · ${passed}/${shown.checklist.length}`,
                    },
                  ]}
                />
              </div>
              {panel === "findings" ? (
                <FindingsPanel findings={shown.findings} compact />
              ) : (
                <ChecklistPanel checklist={shown.checklist} />
              )}
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}
