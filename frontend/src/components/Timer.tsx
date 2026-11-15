"use client";

import { useEffect, useRef, useState } from "react";

interface TimerProps {
  /** Total allowance in seconds. */
  seconds: number;
  /** Fired once, when the allowance runs out. */
  onExpire?: () => void;
}

function format(total: number): string {
  const sign = total < 0 ? "-" : "";
  const abs = Math.abs(total);
  const m = Math.floor(abs / 60);
  const s = abs % 60;
  return `${sign}${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

/**
 * The clock resets by remounting: the parent passes a `key` that changes
 * when the task changes. That keeps all reset logic out of an effect,
 * which is both the React-recommended shape and one fewer render pass.
 */
export function Timer({ seconds, onExpire }: TimerProps) {
  const [remaining, setRemaining] = useState(seconds);
  const [running, setRunning] = useState(false);
  const expired = useRef(false);
  const onExpireRef = useRef(onExpire);

  // Keep the latest callback without making it an interval dependency.
  useEffect(() => {
    onExpireRef.current = onExpire;
  }, [onExpire]);

  useEffect(() => {
    if (!running) return;
    const id = setInterval(() => {
      setRemaining((r) => {
        const next = r - 1;
        // Fire on the tick that crosses zero rather than from an effect
        // watching the value, so it cannot fire twice.
        if (next <= 0 && !expired.current) {
          expired.current = true;
          onExpireRef.current?.();
        }
        return next;
      });
    }, 1000);
    return () => clearInterval(id);
  }, [running]);

  const pct = Math.max(0, Math.min(100, (remaining / seconds) * 100));
  const urgent = remaining <= 120;
  const over = remaining < 0;

  return (
    <div className="rounded-lg border border-black/10 bg-white p-4 dark:border-white/15 dark:bg-neutral-900">
      <div className="flex items-baseline justify-between">
        <span className="text-xs font-medium uppercase tracking-wide text-neutral-500">
          Time remaining
        </span>
        <span
          className={`font-mono text-3xl tabular-nums ${
            over
              ? "text-red-600 dark:text-red-400"
              : urgent
                ? "text-amber-600 dark:text-amber-400"
                : "text-neutral-900 dark:text-neutral-100"
          }`}
        >
          {format(remaining)}
        </span>
      </div>

      <div className="mt-3 h-1.5 w-full overflow-hidden rounded-full bg-neutral-200 dark:bg-neutral-800">
        <div
          className={`h-full transition-[width] duration-1000 ease-linear ${
            over ? "bg-red-500" : urgent ? "bg-amber-500" : "bg-emerald-500"
          }`}
          style={{ width: `${pct}%` }}
        />
      </div>

      <div className="mt-3 flex gap-2">
        <button
          onClick={() => setRunning((v) => !v)}
          className="flex-1 rounded-md bg-neutral-900 px-3 py-1.5 text-sm font-medium text-white transition hover:bg-neutral-700 dark:bg-neutral-100 dark:text-neutral-900 dark:hover:bg-neutral-300"
        >
          {running ? "Pause" : remaining === seconds ? "Start" : "Resume"}
        </button>
        <button
          onClick={() => {
            setRemaining(seconds);
            setRunning(false);
            expired.current = false;
          }}
          className="rounded-md border border-black/15 px-3 py-1.5 text-sm transition hover:bg-neutral-100 dark:border-white/20 dark:hover:bg-neutral-800"
        >
          Reset
        </button>
      </div>

      {over && (
        <p className="mt-3 text-xs text-red-600 dark:text-red-400">
          Time is up. In the exam you would stop here — note how much you still
          had left to write.
        </p>
      )}
    </div>
  );
}
