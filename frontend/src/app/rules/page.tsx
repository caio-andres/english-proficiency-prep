"use client";

import { useEffect, useMemo, useState } from "react";
import { Alert, Loading, PageHeader, SectionLabel } from "@/components/ui";
import { OFFLINE_MESSAGE } from "@/lib/api";

interface RuleInfo {
  name: string;
  category: number;
  categoryName: string;
  severity: string;
  tasks?: string[];
  message: string;
}

const BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export default function RulesPage() {
  const [rules, setRules] = useState<RuleInfo[] | null>(null);
  const [error, setError] = useState(false);

  useEffect(() => {
    fetch(`${BASE}/api/rules`)
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(r.statusText))))
      .then(setRules)
      .catch(() => setError(true));
  }, []);

  const grouped = useMemo(() => {
    if (!rules) return [];
    const byCat = new Map<string, RuleInfo[]>();
    for (const r of rules) {
      const key = `${r.category}|${r.categoryName}`;
      byCat.set(key, [...(byCat.get(key) ?? []), r]);
    }
    return [...byCat.entries()]
      .sort((a, b) => Number(a[0].split("|")[0]) - Number(b[0].split("|")[0]))
      .map(([key, items]) => ({ name: key.split("|")[1], items }));
  }, [rules]);

  if (error) {
    return <Alert>{OFFLINE_MESSAGE}</Alert>;
  }

  if (!rules) return <Loading />;

  return (
    <div className="space-y-8">
      <PageHeader eyebrow="Writing & Speaking feedback" title="Rules">
        {rules.length} rules, grouped by error family. Every finding in the
        writing pad points at one of these, so a repeated finding names the rule
        to drill rather than the sentence to patch.
      </PageHeader>

      {grouped.map((g) => (
        <section key={g.name}>
          <SectionLabel className="mb-3">
            {g.name}
            <span className="ml-2 font-mono normal-case opacity-60">
              {g.items.length}
            </span>
          </SectionLabel>
          <ul className="space-y-1.5">
            {g.items.map((r) => (
              <li
                key={r.name}
                className="rounded-xl border border-line bg-surface p-4 text-sm"
              >
                <div className="flex flex-wrap items-center gap-2">
                  <code className="font-mono text-xs text-muted">
                    {r.name}
                  </code>
                  <span
                    className={`rounded px-1.5 py-0.5 text-[10px] font-semibold uppercase ${
                      r.severity === "error"
                        ? "bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-300"
                        : r.severity === "warning"
                          ? "bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300"
                          : "bg-sky-100 text-sky-800 dark:bg-sky-950 dark:text-sky-300"
                    }`}
                  >
                    {r.severity}
                  </span>
                  {r.tasks?.map((t) => (
                    <span
                      key={t}
                      className="rounded bg-surface-2 px-1.5 py-0.5 text-[10px] font-medium uppercase text-muted"
                    >
                      {t}
                    </span>
                  ))}
                </div>
                <p className="mt-1.5">{r.message}</p>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
