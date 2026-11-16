"use client";

import { useEffect, useRef, useState } from "react";
import { cx } from "./ui";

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
 * A compact countdown. It resets by remounting: the parent passes a
 * `key` that changes with the task, which keeps reset logic out of an
 * effect.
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
    <div className="flex items-center gap-2.5">
      <div className="relative">
        <span
          className={cx(
            "font-mono text-lg font-medium tabular-nums",
            over
              ? "text-red-600 dark:text-red-400"
              : urgent
                ? "text-amber-600 dark:text-amber-400"
                : "text-ink",
          )}
          title={over ? "Over time — in the exam you would stop here" : "Time remaining"}
        >
          {format(remaining)}
        </span>
        <span className="absolute inset-x-0 -bottom-1 h-0.5 overflow-hidden rounded-full bg-line">
          <span
            className={cx(
              "block h-full transition-[width] duration-1000 ease-linear",
              over ? "bg-red-500" : urgent ? "bg-amber-500" : "bg-accent",
            )}
            style={{ width: `${pct}%` }}
          />
        </span>
      </div>
      <button
        onClick={() => setRunning((v) => !v)}
        className="rounded-md px-2 py-1 text-xs font-medium text-muted hover:bg-surface-2 hover:text-ink"
      >
        {running ? "Pause" : remaining === seconds ? "Start" : "Resume"}
      </button>
      {remaining !== seconds && (
        <button
          onClick={() => {
            setRemaining(seconds);
            setRunning(false);
            expired.current = false;
          }}
          className="rounded-md px-2 py-1 text-xs text-muted hover:bg-surface-2 hover:text-ink"
        >
          Reset
        </button>
      )}
    </div>
  );
}
