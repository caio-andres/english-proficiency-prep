"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { TASK_LABEL, type Attempt, type Stats } from "@/lib/types";

export default function HistoryPage() {
  const [attempts, setAttempts] = useState<Attempt[] | null>(null);
  const [stats, setStats] = useState<Stats | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([api.attempts(), api.stats()])
      .then(([a, s]) => {
        setAttempts(a);
        setStats(s);
      })
      .catch(() =>
        setError("Cannot reach the API — is the Go server running on :8080?"),
      );
  }, []);

  if (error) {
    return (
      <p className="rounded-lg border border-red-300 bg-red-50 p-3 text-sm text-red-900 dark:border-red-900 dark:bg-red-950/40 dark:text-red-200">
        {error}
      </p>
    );
  }

  if (!attempts || !stats) {
    return <p className="text-sm text-neutral-500">Loading…</p>;
  }

  return (
    <div className="space-y-6">
      <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <Stat label="Attempts" value={String(stats.totalAttempts)} />
        <Stat
          label="This week"
          value={String(stats.attemptsLastSevenDays)}
          detail="target: 2–4"
        />
        <Stat
          label="Avg errors"
          value={stats.avgErrorsPerAttempt.toFixed(1)}
          detail="per attempt"
        />
        <Stat
          label="Avg words"
          value={String(Math.round(stats.avgWordCount))}
        />
      </section>

      {stats.worstCategories.length > 0 && (
        <section className="rounded-lg border border-black/10 bg-white p-4 dark:border-white/15 dark:bg-neutral-900">
          <h2 className="text-xs font-semibold uppercase tracking-wide text-neutral-500">
            Rules you break most
          </h2>
          <ul className="mt-3 space-y-2">
            {stats.worstCategories.map((c) => {
              const max = stats.worstCategories[0].count || 1;
              return (
                <li key={c.category} className="flex items-center gap-3 text-sm">
                  <span className="w-44 shrink-0 truncate">{c.name}</span>
                  <span className="h-2 flex-1 overflow-hidden rounded-full bg-neutral-200 dark:bg-neutral-800">
                    <span
                      className="block h-full rounded-full bg-red-500"
                      style={{ width: `${(c.count / max) * 100}%` }}
                    />
                  </span>
                  <span className="w-8 text-right font-mono tabular-nums text-neutral-500">
                    {c.count}
                  </span>
                </li>
              );
            })}
          </ul>
          <p className="mt-3 text-xs text-neutral-500">
            The top row is the rule worth drilling this week. Everything below it
            can wait.
          </p>
        </section>
      )}

      <section>
        <h2 className="mb-2 text-xs font-semibold uppercase tracking-wide text-neutral-500">
          Attempts
        </h2>
        {attempts.length === 0 ? (
          <p className="text-sm text-neutral-500">
            Nothing yet. Write one and save it.
          </p>
        ) : (
          <div className="overflow-x-auto rounded-lg border border-black/10 bg-white dark:border-white/15 dark:bg-neutral-900">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-black/10 text-xs uppercase tracking-wide text-neutral-500 dark:border-white/15">
                <tr>
                  <Th>Date</Th>
                  <Th>Task</Th>
                  <Th>Prompt</Th>
                  <Th className="text-right">Words</Th>
                  <Th className="text-right">Time</Th>
                  <Th className="text-right">Errors</Th>
                  <Th className="text-right">Band</Th>
                </tr>
              </thead>
              <tbody>
                {attempts.map((a) => (
                  <tr
                    key={a.id}
                    className="border-b border-black/5 last:border-0 dark:border-white/10"
                  >
                    <Td className="whitespace-nowrap font-mono text-xs">
                      {new Date(a.createdAt).toLocaleDateString("en-GB", {
                        day: "2-digit",
                        month: "short",
                      })}
                    </Td>
                    <Td className="whitespace-nowrap text-xs">
                      {a.task === "task1" ? "T1" : "T2"}
                    </Td>
                    <Td className="max-w-xs truncate text-neutral-600 dark:text-neutral-400">
                      {a.prompt || <span className="italic opacity-60">—</span>}
                    </Td>
                    <Td className="text-right font-mono tabular-nums">
                      {a.wordCount}
                    </Td>
                    <Td className="text-right font-mono tabular-nums text-neutral-500">
                      {a.durationSeconds > 0
                        ? `${Math.round(a.durationSeconds / 60)}m`
                        : "—"}
                    </Td>
                    <Td
                      className={`text-right font-mono tabular-nums ${
                        a.errors === 0
                          ? "text-emerald-600 dark:text-emerald-400"
                          : "text-red-600 dark:text-red-400"
                      }`}
                    >
                      {a.errors}
                    </Td>
                    <Td className="text-right font-mono tabular-nums">
                      {a.teacherBand ?? a.selfBand ?? "—"}
                    </Td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <p className="mt-2 text-xs text-neutral-500">
          {stats.task1Attempts} × {TASK_LABEL.task1} · {stats.task2Attempts} ×{" "}
          {TASK_LABEL.task2}
        </p>
      </section>
    </div>
  );
}

function Stat({
  label,
  value,
  detail,
}: {
  label: string;
  value: string;
  detail?: string;
}) {
  return (
    <div className="rounded-lg border border-black/10 bg-white p-4 dark:border-white/15 dark:bg-neutral-900">
      <p className="text-xs font-semibold uppercase tracking-wide text-neutral-500">
        {label}
      </p>
      <p className="mt-1 font-mono text-2xl tabular-nums">{value}</p>
      {detail && <p className="text-xs text-neutral-500">{detail}</p>}
    </div>
  );
}

function Th({
  children,
  className = "",
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return <th className={`px-3 py-2 font-semibold ${className}`}>{children}</th>;
}

function Td({
  children,
  className = "",
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return <td className={`px-3 py-2 ${className}`}>{children}</td>;
}
