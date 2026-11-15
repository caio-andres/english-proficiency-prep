"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "@/lib/api";
import {
  TASK_LABEL,
  TASK_SECONDS,
  type ChartSource,
  type RandomEssay,
  type Report,
  type Task,
} from "@/lib/types";
import { ChecklistPanel } from "./ChecklistPanel";
import { FindingsPanel } from "./FindingsPanel";
import { Timer } from "./Timer";

/** How long to wait after the last keystroke before analysing. */
const DEBOUNCE_MS = 700;

export function WritingPad() {
  const [task, setTask] = useState<Task>("task2");
  const [prompt, setPrompt] = useState("");
  const [sourceUrl, setSourceUrl] = useState("");
  const [structure, setStructure] = useState("");
  const [answer, setAnswer] = useState("");
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [savedId, setSavedId] = useState<number | null>(null);
  const [elapsed, setElapsed] = useState(0);

  // Track how long the attempt actually took, which is the number worth
  // watching in the final two weeks of practice.
  const startedAt = useRef<number | null>(null);

  useEffect(() => {
    if (answer.length > 0 && startedAt.current === null) {
      startedAt.current = Date.now();
    }
  }, [answer]);

  // Debounced analysis. Aborts in flight so a fast typist never sees a
  // stale report land after a newer one.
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
          setError(
            e instanceof ApiError
              ? `API: ${e.message}`
              : "Cannot reach the API — is the Go server running on :8080?",
          );
        });
    }, DEBOUNCE_MS);

    return () => {
      ctl.abort();
      clearTimeout(id);
    };
  }, [answer, task]);

  const loadPrompt = useCallback(async () => {
    setError(null);
    try {
      if (task === "task2") {
        const r: RandomEssay = await api.randomEssay();
        setPrompt(r.essay.question);
        setStructure(`${r.essay.type} — ${r.structure}`);
        setSourceUrl("");
      } else {
        const c: ChartSource = await api.randomChart();
        setPrompt(`${c.name} (${c.chartKind}). ${c.lookFor}`);
        setStructure("");
        setSourceUrl(c.url);
      }
    } catch {
      setError("Cannot reach the API — is the Go server running on :8080?");
    }
  }, [task]);

  const submit = useCallback(async () => {
    if (answer.trim() === "") return;
    setSaving(true);
    setError(null);
    try {
      const res = await api.submit({
        task,
        prompt,
        sourceUrl,
        answer,
        durationSeconds:
          startedAt.current !== null
            ? Math.round((Date.now() - startedAt.current) / 1000)
            : elapsed,
      });
      setSavedId(res.id);
      setReport(res.report);
    } catch (e: unknown) {
      setError(e instanceof ApiError ? `Could not save: ${e.message}` : "Could not save.");
    } finally {
      setSaving(false);
    }
  }, [answer, task, prompt, sourceUrl, elapsed]);

  const handleExpire = useCallback(
    () => setElapsed(TASK_SECONDS[task]),
    [task],
  );

  const reset = useCallback(() => {
    setAnswer("");
    setReport(null);
    setSavedId(null);
    setElapsed(0);
    startedAt.current = null;
  }, []);

  // Derived, not stored: an empty textarea has no report by definition.
  const shown = answer.trim() === "" ? null : report;

  const words = shown?.wordCount ?? 0;
  const min = shown?.minWords ?? (task === "task1" ? 150 : 250);
  const target = shown?.targetWords ?? (task === "task1" ? 170 : 280);

  return (
    <div className="grid gap-6 lg:grid-cols-[1fr_22rem]">
      {/* ── Writing column ───────────────────────────────────────────── */}
      <div className="space-y-4">
        <div className="flex flex-wrap items-center gap-2">
          {(["task1", "task2"] as Task[]).map((t) => (
            <button
              key={t}
              onClick={() => {
                setTask(t);
                reset();
                setPrompt("");
                setStructure("");
                setSourceUrl("");
              }}
              className={`rounded-md px-3 py-1.5 text-sm font-medium transition ${
                task === t
                  ? "bg-neutral-900 text-white dark:bg-neutral-100 dark:text-neutral-900"
                  : "border border-black/15 hover:bg-neutral-100 dark:border-white/20 dark:hover:bg-neutral-800"
              }`}
            >
              {TASK_LABEL[t]}
            </button>
          ))}
          <button
            onClick={loadPrompt}
            className="ml-auto rounded-md border border-black/15 px-3 py-1.5 text-sm transition hover:bg-neutral-100 dark:border-white/20 dark:hover:bg-neutral-800"
          >
            {task === "task2" ? "Random question" : "Random chart source"}
          </button>
        </div>

        <div className="rounded-lg border border-black/10 bg-white p-4 dark:border-white/15 dark:bg-neutral-900">
          <label
            htmlFor="prompt"
            className="text-xs font-semibold uppercase tracking-wide text-neutral-500"
          >
            Prompt
          </label>
          <textarea
            id="prompt"
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            rows={2}
            placeholder={
              task === "task2"
                ? "Paste the essay question, or hit Random question."
                : "Describe the chart you are working from, or hit Random chart source."
            }
            className="mt-2 w-full resize-y rounded-md border border-black/10 bg-transparent p-2 text-sm outline-none focus:border-neutral-400 dark:border-white/15"
          />
          {sourceUrl && (
            <a
              href={sourceUrl}
              target="_blank"
              rel="noreferrer"
              className="mt-2 inline-block text-xs text-sky-700 underline dark:text-sky-400"
            >
              Open the chart ↗
            </a>
          )}
          {structure && (
            <p className="mt-2 text-xs text-neutral-500">
              <span className="font-semibold uppercase">Type:</span> {structure}
            </p>
          )}
        </div>

        <div className="rounded-lg border border-black/10 bg-white dark:border-white/15 dark:bg-neutral-900">
          <textarea
            value={answer}
            onChange={(e) => setAnswer(e.target.value)}
            rows={20}
            spellCheck={false}
            placeholder={
              "Four paragraphs. Separate them with a blank line.\n\n" +
              (task === "task1"
                ? "1 Paraphrase the prompt\n2 Overview — no numbers\n3 Detail, group one\n4 Detail, group two"
                : "1 Paraphrase + your position\n2 First argument: claim, explanation, example\n3 Second argument\n4 Conclusion")
            }
            className="w-full resize-y rounded-t-lg bg-transparent p-4 font-serif text-[15px] leading-7 outline-none"
          />

          <div className="flex flex-wrap items-center gap-4 border-t border-black/10 px-4 py-2.5 text-xs dark:border-white/15">
            <span className="font-mono tabular-nums">
              <span
                className={
                  words < min
                    ? "text-red-600 dark:text-red-400"
                    : words < target
                      ? "text-amber-600 dark:text-amber-400"
                      : "text-emerald-600 dark:text-emerald-400"
                }
              >
                {words}
              </span>
              <span className="text-neutral-400"> / {min} min · {target} target</span>
            </span>

            {shown && (
              <span className="text-neutral-500">
                {shown.paragraphs} paragraph{shown.paragraphs === 1 ? "" : "s"}
              </span>
            )}

            {shown && (
              <span className="flex gap-2 font-medium">
                <span className="text-red-600 dark:text-red-400">
                  {shown.counts.errors} err
                </span>
                <span className="text-amber-600 dark:text-amber-400">
                  {shown.counts.warnings} warn
                </span>
                <span className="text-sky-600 dark:text-sky-400">
                  {shown.counts.hints} hint
                </span>
              </span>
            )}

            <div className="ml-auto flex gap-2">
              <button
                onClick={reset}
                className="rounded border border-black/15 px-2.5 py-1 transition hover:bg-neutral-100 dark:border-white/20 dark:hover:bg-neutral-800"
              >
                Clear
              </button>
              <button
                onClick={submit}
                disabled={saving || answer.trim() === ""}
                className="rounded bg-neutral-900 px-2.5 py-1 font-medium text-white transition hover:bg-neutral-700 disabled:opacity-40 dark:bg-neutral-100 dark:text-neutral-900 dark:hover:bg-neutral-300"
              >
                {saving ? "Saving…" : "Save attempt"}
              </button>
            </div>
          </div>
        </div>

        {error && (
          <p className="rounded-lg border border-red-300 bg-red-50 p-3 text-sm text-red-900 dark:border-red-900 dark:bg-red-950/40 dark:text-red-200">
            {error}
          </p>
        )}

        {savedId !== null && (
          <p className="rounded-lg border border-emerald-300 bg-emerald-50 p-3 text-sm text-emerald-900 dark:border-emerald-900 dark:bg-emerald-950/40 dark:text-emerald-200">
            Saved as attempt #{savedId}. It is now in your history and counts
            toward the weekly target.
          </p>
        )}
      </div>

      {/* ── Side column ──────────────────────────────────────────────── */}
      <aside className="space-y-4">
        <Timer
          key={task}
          seconds={TASK_SECONDS[task]}
          onExpire={handleExpire}
        />

        {shown && <ChecklistPanel checklist={shown.checklist} />}

        {shown && shown.findings.length > 0 && (
          <div>
            <h3 className="mb-2 text-xs font-semibold uppercase tracking-wide text-neutral-500">
              Findings
            </h3>
            <FindingsPanel findings={shown.findings} compact />
          </div>
        )}

        {shown && shown.findings.length === 0 && (
          <FindingsPanel findings={[]} />
        )}
      </aside>
    </div>
  );
}
