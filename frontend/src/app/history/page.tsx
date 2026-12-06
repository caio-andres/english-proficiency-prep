"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { api, OFFLINE_MESSAGE } from "@/lib/api";
import type { Attempt, ModuleId, Result, Stats } from "@/lib/types";
import {
  Alert,
  Card,
  cx,
  formatBand,
  Loading,
  MODULE_META,
  ModuleIcon,
  PageHeader,
  Segmented,
  SectionLabel,
} from "@/components/ui";

interface Row {
  key: string;
  module: ModuleId;
  date: Date;
  title: string;
  detail: string;
  band?: number;
  seconds: number;
  href: string;
  marking: boolean;
}

const MODULES: ModuleId[] = ["listening", "reading", "writing", "speaking"];

function toRows(results: Result[], attempts: Attempt[]): Row[] {
  const rows: Row[] = results.map((r) => ({
    key: `r${r.id}`,
    module: r.module,
    date: new Date(r.createdAt),
    title: r.title,
    detail:
      r.score !== undefined && r.maxScore !== undefined
        ? `${r.score}/${r.maxScore} correct`
        : r.autoBand !== undefined
          ? "examiner-marked"
          : r.band !== undefined
            ? "self-assessed"
            : "not marked",
    band: r.autoBand ?? r.band,
    seconds: r.durationSeconds,
    href: `/history/result/${r.id}`,
    marking: r.assessStatus === "pending",
  }));
  for (const a of attempts) {
    rows.push({
      key: `a${a.id}`,
      module: "writing",
      date: new Date(a.createdAt),
      title: `${a.task === "task1" ? "Task 1" : "Task 2"} — ${a.prompt || "untitled"}`,
      detail: `${a.wordCount} words · ${a.errors} error${a.errors === 1 ? "" : "s"}`,
      band: a.teacherBand ?? a.autoBand ?? a.selfBand,
      seconds: a.durationSeconds,
      href: `/history/attempt/${a.id}`,
      marking: a.assessStatus === "pending",
    });
  }
  return rows.sort((x, y) => y.date.getTime() - x.date.getTime());
}

export default function ProgressPage() {
  const [rows, setRows] = useState<Row[] | null>(null);
  const [stats, setStats] = useState<Stats | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [filter, setFilter] = useState<"all" | ModuleId>("all");

  useEffect(() => {
    Promise.all([api.results(), api.attempts(undefined, 200), api.stats()])
      .then(([r, a, s]) => {
        setRows(toRows(r, a));
        setStats(s);
      })
      .catch(() => setError(OFFLINE_MESSAGE));
  }, []);

  const visible = useMemo(
    () => (rows ?? []).filter((r) => filter === "all" || r.module === filter),
    [rows, filter],
  );

  if (error) return <Alert>{error}</Alert>;
  if (!rows || !stats) return <Loading />;

  return (
    <div>
      <PageHeader title="Progress">
        Every session across the four papers, saved with its answers — open one
        to review it. The trend matters more than any single score: look for
        the paper that is not moving.
      </PageHeader>

      <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {MODULES.map((m) => {
          const mine = rows.filter((r) => r.module === m);
          const bands = mine
            .filter((r) => r.band !== undefined)
            .map((r) => r.band!)
            .reverse()
            .slice(-12);
          const meta = MODULE_META[m];
          return (
            <button
              key={m}
              onClick={() => setFilter(filter === m ? "all" : m)}
              className="text-left"
            >
              <Card
                className={cx(
                  "p-4 transition-shadow hover:shadow-md",
                  filter === m && "ring-2 ring-accent/40",
                )}
              >
                <div className="flex items-center gap-2">
                  <ModuleIcon module={m} className={cx("size-4", meta.text)} />
                  <span className="text-sm font-medium">{meta.label}</span>
                  <span className="ml-auto text-xs text-muted">{mine.length}</span>
                </div>
                <div className="mt-3 flex items-end justify-between gap-3">
                  <p className="text-2xl font-semibold tabular-nums">
                    {formatBand(bands[bands.length - 1])}
                  </p>
                  <Sparkline values={bands} className={meta.text} />
                </div>
              </Card>
            </button>
          );
        })}
      </section>

      {(filter === "all" || filter === "writing") &&
        stats.worstCategories.length > 0 && (
          <Card className="mt-6 p-5">
            <SectionLabel>Writing — error families you break most</SectionLabel>
            <ul className="mt-4 space-y-2.5">
              {stats.worstCategories.map((c) => {
                const max = stats.worstCategories[0].count || 1;
                return (
                  <li key={c.category} className="flex items-center gap-3 text-sm">
                    <span className="w-44 shrink-0 truncate">{c.name}</span>
                    <span className="h-1.5 flex-1 overflow-hidden rounded-full bg-surface-2">
                      <span
                        className="block h-full rounded-full bg-writing"
                        style={{ width: `${(c.count / max) * 100}%` }}
                      />
                    </span>
                    <span className="w-8 text-right font-mono text-xs tabular-nums text-muted">
                      {c.count}
                    </span>
                  </li>
                );
              })}
            </ul>
            <p className="mt-3 text-xs text-muted">
              The top row is the rule worth drilling this week.
            </p>
          </Card>
        )}

      <section className="mt-8">
        <div className="mb-3 flex flex-wrap items-center gap-3">
          <SectionLabel className="mr-auto">Sessions</SectionLabel>
          <Segmented
            size="sm"
            value={filter}
            onChange={setFilter}
            options={[
              { value: "all", label: "All" },
              ...MODULES.map((m) => ({ value: m, label: MODULE_META[m].label })),
            ]}
          />
        </div>

        {visible.length === 0 ? (
          <Card className="p-8 text-center text-sm text-muted">
            Nothing here yet. Finish a session and it will appear.
          </Card>
        ) : (
          <Card className="divide-y divide-line">
            {visible.map((r) => {
              const meta = MODULE_META[r.module];
              return (
                <Link
                  key={r.key}
                  href={r.href}
                  className="flex items-center gap-4 px-5 py-3.5 transition-colors first:rounded-t-2xl last:rounded-b-2xl hover:bg-surface-2/60"
                >
                  <span
                    className={cx(
                      "grid size-8 shrink-0 place-items-center rounded-lg",
                      meta.soft,
                      meta.text,
                    )}
                  >
                    <ModuleIcon module={r.module} className="size-4" />
                  </span>
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium">{r.title}</p>
                    <p className="text-xs text-muted">
                      {r.date.toLocaleDateString("en-GB", {
                        day: "2-digit",
                        month: "short",
                      })}{" "}
                      · {r.detail}
                      {r.seconds > 0 && ` · ${Math.round(r.seconds / 60)} min`}
                    </p>
                  </div>
                  {r.marking ? (
                    <span className="text-xs text-muted">marking…</span>
                  ) : (
                    <span className="w-12 text-right text-lg font-semibold tabular-nums">
                      {formatBand(r.band)}
                    </span>
                  )}
                </Link>
              );
            })}
          </Card>
        )}
      </section>
    </div>
  );
}

function Sparkline({ values, className }: { values: number[]; className?: string }) {
  if (values.length < 2) return <span className="text-[11px] text-muted">—</span>;
  const w = 88;
  const h = 28;
  const min = Math.min(...values, 4);
  const max = Math.max(...values, 7);
  const pts = values
    .map((v, i) => {
      const x = (i / (values.length - 1)) * w;
      const y = h - ((v - min) / (max - min || 1)) * h;
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(" ");
  return (
    <svg width={w} height={h} className={className} aria-hidden>
      <polyline points={pts} fill="none" stroke="currentColor" strokeWidth={2} strokeLinejoin="round" />
    </svg>
  );
}
