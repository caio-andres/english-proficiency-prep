"use client";

import type { GradeItem, Option, Question, QuestionGroup } from "@/lib/types";
import { cx } from "@/components/ui";

interface Props {
  group: QuestionGroup;
  answers: Record<string, string>;
  onAnswer: (n: number, value: string) => void;
  /** Present once the test is marked: switches every control to review. */
  review?: Map<number, GradeItem>;
}

const TFNG = ["TRUE", "FALSE", "NOT GIVEN"];
const YNNG = ["YES", "NO", "NOT GIVEN"];

export function QuestionGroupView({ group, answers, onAnswer, review }: Props) {
  const first = group.questions[0]?.number;
  const last = group.questions[group.questions.length - 1]?.number;
  const sharedOptions =
    group.type === "matching" &&
    group.options &&
    // A box listing "Paragraph A … F" adds nothing; the chips say it.
    !group.options.every((o) => o.text.startsWith("Paragraph"));

  return (
    <section className="space-y-4">
      <header>
        <h3 className="text-sm font-semibold">
          Questions {first}
          {last !== first && `–${last}`}
        </h3>
        <p className="mt-1 text-[13px] leading-relaxed text-muted">
          {group.instructions}
        </p>
      </header>

      {sharedOptions && (
        <div className="rounded-xl border border-line bg-surface-2/60 p-4">
          {group.title && (
            <p className="mb-2 text-xs font-semibold uppercase tracking-wide text-muted">
              {group.title}
            </p>
          )}
          <ul className="grid gap-1 text-[13px]">
            {group.options!.map((o) => (
              <li key={o.key} className="flex gap-3">
                <span className="w-7 shrink-0 font-semibold">{o.key}</span>
                <span>{o.text}</span>
              </li>
            ))}
          </ul>
        </div>
      )}

      {group.type === "completion" && group.title && (
        <p className="text-sm font-semibold">{group.title}</p>
      )}

      <ol className={cx(group.type === "completion" ? "space-y-2" : "space-y-3")}>
        {group.questions.map((q) => (
          <QuestionRow
            key={q.number}
            q={q}
            group={group}
            value={answers[q.number] ?? ""}
            onChange={(v) => onAnswer(q.number, v)}
            item={review?.get(q.number)}
          />
        ))}
      </ol>
    </section>
  );
}

function QuestionRow({
  q,
  group,
  value,
  onChange,
  item,
}: {
  q: Question;
  group: QuestionGroup;
  value: string;
  onChange: (v: string) => void;
  item?: GradeItem;
}) {
  const locked = item !== undefined;

  return (
    <li
      id={`q-${q.number}`}
      className={cx(
        "scroll-mt-40 rounded-xl border p-3.5 transition-colors",
        !item && "border-transparent bg-surface-2/50",
        item?.correct &&
          "border-emerald-300 bg-emerald-50/60 dark:border-emerald-800 dark:bg-emerald-950/20",
        item &&
          !item.correct &&
          "border-red-300 bg-red-50/60 dark:border-red-800 dark:bg-red-950/20",
      )}
    >
      <div className="flex gap-3">
        <span
          className={cx(
            "grid size-6 shrink-0 place-items-center rounded-md text-xs font-semibold tabular-nums",
            value ? "bg-ink text-canvas" : "bg-surface text-muted ring-1 ring-line",
          )}
        >
          {q.number}
        </span>

        <div className="min-w-0 flex-1 text-[14px] leading-relaxed">
          {group.type === "completion" ? (
            <Completion
              prompt={q.prompt}
              value={value}
              onChange={onChange}
              locked={locked}
              number={q.number}
            />
          ) : (
            <p className="mb-2.5">{q.prompt}</p>
          )}

          {group.type === "mcq" && q.options && (
            <Choices
              options={q.options}
              value={value}
              onChange={onChange}
              locked={locked}
              stacked
            />
          )}
          {(group.type === "tfng" || group.type === "ynng") && (
            <Choices
              options={(group.type === "tfng" ? TFNG : YNNG).map((k) => ({
                key: k,
                text: k,
              }))}
              value={value}
              onChange={onChange}
              locked={locked}
            />
          )}
          {group.type === "matching" && group.options && (
            <Choices
              options={group.options.map((o) => ({ key: o.key, text: o.key }))}
              value={value}
              onChange={onChange}
              locked={locked}
              compact
            />
          )}

          {item && <ReviewNote item={item} />}
        </div>
      </div>
    </li>
  );
}

function Completion({
  prompt,
  value,
  onChange,
  locked,
  number,
}: {
  prompt: string;
  value: string;
  onChange: (v: string) => void;
  locked: boolean;
  number: number;
}) {
  const [before, after] = prompt.includes("___")
    ? prompt.split("___", 2)
    : [prompt + " ", ""];
  return (
    <p className="leading-9">
      {before}
      <input
        value={value}
        onChange={(e) => onChange(e.target.value)}
        disabled={locked}
        aria-label={`Answer ${number}`}
        autoComplete="off"
        spellCheck={false}
        className="mx-1 inline-block h-8 w-44 max-w-full rounded-md border border-line bg-surface px-2 align-middle text-[14px] font-medium outline-none transition focus:border-accent focus:ring-2 focus:ring-accent/20 disabled:opacity-80"
      />
      {after}
    </p>
  );
}

function Choices({
  options,
  value,
  onChange,
  locked,
  stacked = false,
  compact = false,
}: {
  options: Option[];
  value: string;
  onChange: (v: string) => void;
  locked: boolean;
  stacked?: boolean;
  compact?: boolean;
}) {
  return (
    <div className={cx(stacked ? "grid gap-1.5" : "flex flex-wrap gap-1.5")}>
      {options.map((o) => {
        const on = value === o.key;
        return (
          <button
            key={o.key}
            type="button"
            disabled={locked}
            onClick={() => onChange(on ? "" : o.key)}
            aria-pressed={on}
            className={cx(
              "rounded-lg border text-left text-[13px] transition-colors disabled:cursor-default",
              compact ? "min-w-9 px-2.5 py-1 text-center font-semibold" : "px-3 py-1.5",
              on
                ? "border-accent bg-accent-soft font-medium text-ink"
                : "border-line bg-surface hover:border-muted/50",
            )}
          >
            {stacked ? (
              <span className="flex gap-2.5">
                <span className="font-semibold">{o.key}</span>
                <span>{o.text}</span>
              </span>
            ) : (
              o.text
            )}
          </button>
        );
      })}
    </div>
  );
}

function ReviewNote({ item }: { item: GradeItem }) {
  return (
    <div className="mt-3 space-y-1 border-t border-black/5 pt-2.5 text-[13px] dark:border-white/10">
      <p>
        {item.correct ? (
          <span className="font-medium text-emerald-700 dark:text-emerald-400">
            Correct
          </span>
        ) : (
          <>
            <span className="font-medium text-red-700 dark:text-red-400">
              {item.given ? `“${item.given}” is wrong` : "Not answered"}
            </span>
            <span className="text-muted"> · answer: </span>
            <span className="font-semibold">{item.answer.join(" / ")}</span>
          </>
        )}
      </p>
      {item.explanation && <p className="text-muted">{item.explanation}</p>}
    </div>
  );
}
