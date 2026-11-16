"use client";

import { useEffect, useState } from "react";
import { api, OFFLINE_MESSAGE } from "@/lib/api";
import type { ModuleSummary, Overview } from "@/lib/types";
import {
  Alert,
  ButtonLink,
  Card,
  cx,
  formatBand,
  Loading,
  MODULE_META,
  ModuleIcon,
  SectionLabel,
} from "@/components/ui";

export default function Dashboard() {
  const [data, setData] = useState<Overview | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api
      .overview()
      .then(setData)
      .catch(() => setError(OFFLINE_MESSAGE));
  }, []);

  if (error) return <Alert>{error}</Alert>;
  if (!data) return <Loading />;

  const byModule = new Map(data.modules.map((m) => [m.module, m]));
  const withBand = data.modules.filter((m) => m.latestBand !== undefined);

  return (
    <div className="space-y-10">
      {/* ── Hero ─────────────────────────────────────────────────────── */}
      <section className="grid gap-4 lg:grid-cols-[1.4fr_1fr]">
        <div className="flex flex-col justify-center">
          <p className="text-sm font-medium text-muted">{data.exam.name}</p>
          <h1 className="mt-1 text-3xl font-semibold tracking-tight sm:text-4xl">
            Practise all four papers, the way they are set.
          </h1>
          <p className="mt-3 max-w-xl text-[15px] leading-relaxed text-muted">
            Timed Listening and Reading tests marked on the official band
            conversion, Writing with live feedback on both tasks, and a
            recorded Speaking interview.
          </p>
        </div>

        <Card className="flex items-center gap-6 p-6">
          <div className="grid size-24 shrink-0 place-items-center rounded-full border-[6px] border-accent-soft">
            <span className="text-3xl font-semibold tabular-nums">
              {formatBand(data.overall)}
            </span>
          </div>
          <div>
            <SectionLabel>Estimated overall band</SectionLabel>
            <p className="mt-2 text-sm leading-relaxed text-muted">
              {data.overall !== undefined
                ? "Average of your latest band in each paper, rounded the IELTS way (.25 and .75 round up)."
                : `Complete each paper once to unlock an estimate — ${withBand.length} of 4 so far.`}
            </p>
          </div>
        </Card>
      </section>

      {/* ── Modules ──────────────────────────────────────────────────── */}
      <section>
        <SectionLabel className="mb-3">Papers</SectionLabel>
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {data.exam.modules.map((m) => (
            <ModuleCard
              key={m.id}
              id={m.id}
              name={m.name}
              minutes={m.minutes}
              questions={m.questions}
              summary={m.summary}
              parts={m.parts}
              stats={byModule.get(m.id)}
            />
          ))}
        </div>
      </section>

      {/* ── Roadmap ──────────────────────────────────────────────────── */}
      <section className="flex flex-wrap items-center gap-2 text-xs text-muted">
        <span>Coming later:</span>
        {["IELTS General Training", "TOEFL iBT", "Cambridge C1/C2"].map((e) => (
          <span
            key={e}
            className="rounded-full border border-dashed border-line px-2.5 py-1"
          >
            {e}
          </span>
        ))}
      </section>
    </div>
  );
}

function ModuleCard({
  id,
  name,
  minutes,
  questions,
  summary,
  parts,
  stats,
}: {
  id: ModuleSummary["module"];
  name: string;
  minutes: number;
  questions?: number;
  summary: string;
  parts: { name: string; detail: string }[];
  stats?: ModuleSummary;
}) {
  const meta = MODULE_META[id];
  return (
    <Card className="group flex flex-col p-5 transition-shadow hover:shadow-md">
      <div className="flex items-start justify-between">
        <span
          className={cx(
            "grid size-10 place-items-center rounded-xl",
            meta.soft,
            meta.text,
          )}
        >
          <ModuleIcon module={id} />
        </span>
        <div className="text-right">
          <p className="text-2xl font-semibold tabular-nums">
            {formatBand(stats?.latestBand)}
          </p>
          <p className="text-[11px] text-muted">
            {stats?.sessions
              ? `best ${formatBand(stats.bestBand)} · ${stats.sessions} done`
              : "not attempted"}
          </p>
        </div>
      </div>

      <h3 className="mt-4 text-lg font-semibold">{name}</h3>
      <p className="text-xs font-medium text-muted">
        {minutes} min{questions ? ` · ${questions} questions` : ""} ·{" "}
        {parts.length} parts
      </p>
      <p className="mt-2 text-sm leading-relaxed text-muted">{summary}</p>

      <ol className="mt-4 space-y-1.5 border-t border-line pt-4 text-[13px]">
        {parts.map((p) => (
          <li key={p.name} className="flex gap-2">
            <span className="w-16 shrink-0 font-medium">{p.name}</span>
            <span className="text-muted">{p.detail}</span>
          </li>
        ))}
      </ol>

      <div className="mt-auto pt-5">
        <ButtonLink href={meta.href} variant="primary" className="w-full">
          Start {name.toLowerCase()}
        </ButtonLink>
      </div>
    </Card>
  );
}
