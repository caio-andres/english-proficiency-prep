"use client";

import { useEffect, useMemo, useState } from "react";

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
    return (
      <p className="rounded-lg border border-red-300 bg-red-50 p-3 text-sm text-red-900 dark:border-red-900 dark:bg-red-950/40 dark:text-red-200">
        Cannot reach the API — is the Go server running on :8080?
      </p>
    );
  }

  if (!rules) return <p className="text-sm text-neutral-500">Loading…</p>;

  return (
    <div className="space-y-6">
      <p className="max-w-2xl text-sm text-neutral-600 dark:text-neutral-400">
        {rules.length} rules, grouped by error family. Every finding in the
        writing pad points at one of these, so a repeated finding names the rule
        to drill rather than the sentence to patch.
      </p>

      {grouped.map((g) => (
        <section key={g.name}>
          <h2 className="mb-2 text-xs font-semibold uppercase tracking-wide text-neutral-500">
            {g.name}
            <span className="ml-2 font-mono normal-case opacity-60">
              {g.items.length}
            </span>
          </h2>
          <ul className="space-y-1.5">
            {g.items.map((r) => (
              <li
                key={r.name}
                className="rounded-lg border border-black/10 bg-white p-3 text-sm dark:border-white/15 dark:bg-neutral-900"
              >
                <div className="flex flex-wrap items-center gap-2">
                  <code className="font-mono text-xs text-neutral-500">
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
                      className="rounded bg-neutral-100 px-1.5 py-0.5 text-[10px] font-medium uppercase text-neutral-600 dark:bg-neutral-800 dark:text-neutral-400"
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
