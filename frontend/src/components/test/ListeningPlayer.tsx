"use client";

import { useEffect, useRef, useState } from "react";
import type { Section } from "@/lib/types";
import {
  castVoices,
  loadVoices,
  speak,
  synthesisSupported,
} from "@/lib/speech";
import { Alert, Button, Card, cx, Segmented } from "@/components/ui";

type Status = "idle" | "playing" | "paused" | "done";
type Mode = "exam" | "practice";

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

/**
 * Plays the listening scripts through the browser's speech synthesis.
 *
 * Exam mode mirrors the real paper: one continuous recording, Part 1 to
 * Part 4, heard once, with the reading pauses built into the script.
 * Practice mode lets a single part be replayed and slowed down.
 */
export function ListeningPlayer({
  sections,
  part,
  onPart,
  locked,
}: {
  sections: Section[];
  /** The part currently shown, so practice mode plays what you see. */
  part: number;
  /** Follow the recording: switch the visible part as playback moves. */
  onPart: (i: number) => void;
  /** After submission nothing plays any more. */
  locked: boolean;
}) {
  const [mode, setMode] = useState<Mode>("exam");
  const [status, setStatus] = useState<Status>("idle");
  const [playing, setPlaying] = useState<{ part: number; line: number } | null>(
    null,
  );
  const [pauseLeft, setPauseLeft] = useState<number | null>(null);
  const [played, setPlayed] = useState<Set<number>>(new Set());
  const [rate, setRate] = useState("1");
  const [supported] = useState(synthesisSupported);

  const abort = useRef<AbortController | null>(null);
  const paused = useRef(false);
  const skip = useRef(false);
  const rateRef = useRef(1);

  useEffect(() => {
    rateRef.current = Number(rate);
  }, [rate]);

  // Stop speaking when leaving the page.
  useEffect(
    () => () => {
      abort.current?.abort();
      if (synthesisSupported()) speechSynthesis.cancel();
    },
    [],
  );

  useEffect(() => {
    if (locked) {
      abort.current?.abort();
      if (synthesisSupported()) speechSynthesis.cancel();
    }
  }, [locked]);

  async function waitWhilePaused(signal: AbortSignal) {
    while (paused.current && !signal.aborted) await sleep(200);
  }

  async function run(from: number, continuous: boolean) {
    abort.current?.abort();
    speechSynthesis.cancel();
    const ctl = new AbortController();
    abort.current = ctl;
    paused.current = false;
    setStatus("playing");

    const voices = await loadVoices();
    for (let p = from; p < sections.length; p++) {
      const sec = sections[p];
      const cast = castVoices(sec.speakers ?? [], voices);
      onPart(p);
      setPlayed((s) => new Set(s).add(p));

      const lines = sec.script ?? [];
      for (let i = 0; i < lines.length; i++) {
        if (ctl.signal.aborted) return;
        setPlaying({ part: p, line: i });
        await waitWhilePaused(ctl.signal);
        const l = lines[i];
        await speak(l.text, cast[l.speaker] ?? { voice: null, pitch: 1 }, rateRef.current, ctl.signal);

        if (l.pause) {
          skip.current = false;
          for (let t = l.pause; t > 0; t--) {
            if (ctl.signal.aborted || skip.current) break;
            setPauseLeft(t);
            await sleep(1000);
            await waitWhilePaused(ctl.signal);
          }
          setPauseLeft(null);
        }
      }
      if (!continuous) break;
    }
    if (!ctl.signal.aborted) {
      setStatus("done");
      setPlaying(null);
    }
  }

  function togglePause() {
    if (status === "playing") {
      paused.current = true;
      speechSynthesis.pause();
      setStatus("paused");
    } else if (status === "paused") {
      paused.current = false;
      speechSynthesis.resume();
      setStatus("playing");
    }
  }

  function stop() {
    abort.current?.abort();
    speechSynthesis.cancel();
    paused.current = false;
    setPauseLeft(null);
    setPlaying(null);
    setStatus("idle");
  }

  if (!supported) {
    return (
      <div className="mx-auto mb-8 max-w-3xl">
        <Alert>
          This browser has no speech synthesis, so the recordings cannot play.
          Use a recent Chrome, Edge or Safari.
        </Alert>
      </div>
    );
  }

  const active = status === "playing" || status === "paused";
  const examUsed = mode === "exam" && status !== "idle";
  const cur = playing ? sections[playing.part] : null;
  const progress =
    playing && cur?.script
      ? ((playing.line + 1) / cur.script.length) * 100
      : status === "done"
        ? 100
        : 0;

  return (
    <Card className="mx-auto mb-8 max-w-3xl p-5">
      <div className="flex flex-wrap items-center gap-3">
        <span
          className={cx(
            "grid size-10 place-items-center rounded-full",
            active ? "bg-listening text-white" : "bg-listening/10 text-listening",
          )}
        >
          {status === "playing" ? (
            <span className="flex h-4 items-end gap-0.5">
              {[0, 1, 2].map((i) => (
                <span
                  key={i}
                  className="w-1 animate-pulse rounded-full bg-current"
                  style={{ height: `${50 + i * 25}%`, animationDelay: `${i * 150}ms` }}
                />
              ))}
            </span>
          ) : (
            <svg viewBox="0 0 24 24" className="size-4" fill="currentColor" aria-hidden>
              <path d="M8 5v14l11-7z" />
            </svg>
          )}
        </span>

        <div className="min-w-0 flex-1">
          <p className="text-sm font-semibold">
            {status === "idle" && (mode === "exam" ? "Recording ready" : "Practice mode")}
            {active && cur && `${cur.title}${pauseLeft ? ` — reading time ${pauseLeft}s` : ""}`}
            {status === "paused" && " (paused)"}
            {status === "done" && "Recording finished"}
          </p>
          <p className="text-xs text-muted">
            {mode === "exam"
              ? "Heard once, Parts 1–4 without stopping — exactly like the test."
              : "Play any part, as often as you like."}
          </p>
        </div>

        {!active && !locked && (
          <Segmented
            size="sm"
            value={mode}
            onChange={(m) => {
              if (!examUsed) setMode(m);
            }}
            options={[
              { value: "exam", label: "Exam" },
              { value: "practice", label: "Practice" },
            ]}
          />
        )}
      </div>

      <div className="mt-4 h-1 overflow-hidden rounded-full bg-surface-2">
        <div
          className="h-full rounded-full bg-listening transition-[width] duration-500"
          style={{ width: `${progress}%` }}
        />
      </div>

      <div className="mt-4 flex flex-wrap items-center gap-2">
        {mode === "exam" && status === "idle" && !locked && (
          <Button variant="primary" onClick={() => void run(0, true)}>
            Start the recording
          </Button>
        )}
        {mode === "practice" && !active && !locked && (
          <>
            <Button variant="primary" onClick={() => void run(part, false)}>
              {played.has(part) ? "Replay" : "Play"} {sections[part].title}
            </Button>
            <label className="ml-2 flex items-center gap-2 text-xs text-muted">
              Speed
              <Segmented
                size="sm"
                value={rate}
                onChange={setRate}
                options={[
                  { value: "0.85", label: "0.85×" },
                  { value: "1", label: "1×" },
                  { value: "1.15", label: "1.15×" },
                ]}
              />
            </label>
          </>
        )}
        {active && (
          <>
            <Button onClick={togglePause}>
              {status === "paused" ? "Resume" : "Pause"}
            </Button>
            {pauseLeft !== null && (
              <Button variant="ghost" onClick={() => (skip.current = true)}>
                Skip reading time
              </Button>
            )}
            {mode === "practice" && (
              <Button variant="ghost" onClick={stop}>
                Stop
              </Button>
            )}
          </>
        )}
        {status === "done" && mode === "exam" && (
          <p className="text-sm text-muted">
            Check your answers, then submit. Transcripts appear after marking.
          </p>
        )}
      </div>
    </Card>
  );
}
