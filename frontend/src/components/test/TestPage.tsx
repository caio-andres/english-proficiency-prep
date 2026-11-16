"use client";

import { useCallback, useEffect, useState } from "react";
import type { ReactNode } from "react";
import { api, OFFLINE_MESSAGE } from "@/lib/api";
import type { ModuleId, Result, Test, TestSummary } from "@/lib/types";
import {
  Alert,
  Button,
  Card,
  cx,
  formatBand,
  Loading,
  MODULE_META,
  ModuleIcon,
  PageHeader,
  SectionLabel,
} from "@/components/ui";

/**
 * The shell shared by Listening and Reading: a list of tests with past
 * scores, and the selected test once started.
 */
export function TestPage({
  module,
  intro,
  tips,
  children,
}: {
  module: ModuleId;
  intro: ReactNode;
  tips: string[];
  children: (test: Test, exit: () => void, refresh: () => void) => ReactNode;
}) {
  const [tests, setTests] = useState<TestSummary[] | null>(null);
  const [history, setHistory] = useState<Result[]>([]);
  const [active, setActive] = useState<Test | null>(null);
  const [error, setError] = useState<string | null>(null);
  const meta = MODULE_META[module];

  const refresh = useCallback(() => {
    Promise.all([api.tests(module), api.results(module)])
      .then(([t, h]) => {
        setTests(t);
        setHistory(h);
      })
      .catch(() => setError(OFFLINE_MESSAGE));
  }, [module]);

  useEffect(refresh, [refresh]);

  const start = async (id: string) => {
    try {
      setActive(await api.test(id));
      window.scrollTo({ top: 0 });
    } catch {
      setError(OFFLINE_MESSAGE);
    }
  };

  if (active) {
    return (
      <>
        {children(
          active,
          () => {
            setActive(null);
            refresh();
          },
          refresh,
        )}
      </>
    );
  }

  return (
    <div>
      <PageHeader
        eyebrow={
          <span className={cx("inline-flex items-center gap-1.5", meta.text)}>
            <ModuleIcon module={module} className="size-4" />
            IELTS Academic
          </span>
        }
        title={meta.label}
      >
        {intro}
      </PageHeader>

      {error && <Alert>{error}</Alert>}
      {!tests && !error && <Loading />}

      {tests && (
        <div className="grid gap-6 lg:grid-cols-[1fr_20rem]">
          <div className="space-y-3">
            {tests.map((t) => {
              const past = history.filter((h) => h.refId === t.id);
              const best = past.reduce<number | undefined>(
                (b, h) => (h.band !== undefined && (b === undefined || h.band > b) ? h.band : b),
                undefined,
              );
              return (
                <Card key={t.id} className="flex flex-wrap items-center gap-5 p-5">
                  <div className="min-w-0 flex-1">
                    <p className="font-semibold">{t.title}</p>
                    <p className="mt-0.5 text-sm text-muted">
                      {t.minutes} minutes · {t.questions} questions ·{" "}
                      {t.sections.join(", ")}
                    </p>
                  </div>
                  {past.length > 0 && (
                    <div className="text-right">
                      <p className="text-lg font-semibold tabular-nums">
                        {formatBand(best)}
                      </p>
                      <p className="text-[11px] text-muted">
                        best of {past.length}
                      </p>
                    </div>
                  )}
                  <Button variant="primary" onClick={() => void start(t.id)}>
                    {past.length > 0 ? "Retake" : "Start test"}
                  </Button>
                </Card>
              );
            })}

            {history.length > 0 && (
              <div className="pt-6">
                <SectionLabel className="mb-3">Recent attempts</SectionLabel>
                <Card className="divide-y divide-line">
                  {history.slice(0, 6).map((h) => (
                    <div key={h.id} className="flex items-center gap-4 px-5 py-3 text-sm">
                      <span className="w-20 shrink-0 font-mono text-xs text-muted">
                        {new Date(h.createdAt).toLocaleDateString("en-GB", {
                          day: "2-digit",
                          month: "short",
                        })}
                      </span>
                      <span className="flex-1 truncate">{h.title}</span>
                      <span className="tabular-nums text-muted">
                        {h.score}/{h.maxScore}
                      </span>
                      <span className="w-10 text-right font-semibold tabular-nums">
                        {formatBand(h.band)}
                      </span>
                    </div>
                  ))}
                </Card>
              </div>
            )}
          </div>

          <Card className="h-fit p-5">
            <SectionLabel>Before you start</SectionLabel>
            <ul className="mt-3 space-y-2.5 text-sm leading-relaxed">
              {tips.map((t) => (
                <li key={t} className="flex gap-2.5">
                  <span className={cx("mt-2 size-1.5 shrink-0 rounded-full", meta.bg)} />
                  <span className="text-muted">{t}</span>
                </li>
              ))}
            </ul>
          </Card>
        </div>
      )}
    </div>
  );
}
