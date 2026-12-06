"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api, OFFLINE_MESSAGE } from "@/lib/api";
import { SPEAKING_CRITERIA } from "@/lib/bands";
import {
  countFillers,
  countWords,
  examinerVoice,
  recognitionSupported,
  speak,
  startTranscript,
  synthesisSupported,
  type Voice,
} from "@/lib/speech";
import type { SpeakingMock, SpeechReport } from "@/lib/types";
import { CriteriaRater, criteriaBand } from "@/components/CriteriaRater";
import { AssessmentPanel } from "@/components/AssessmentPanel";
import { FindingsPanel } from "@/components/FindingsPanel";
import { formatClock } from "@/components/test/TestRunner";
import {
  Alert,
  Button,
  Card,
  cx,
  formatBand,
  Loading,
  PageHeader,
  SectionLabel,
} from "@/components/ui";

type Part = 1 | 2 | 3;

interface Turn {
  part: Part;
  question: string;
  /** What the examiner says before the question. */
  lead?: string;
  /** Seconds after which the answer is too long (soft) or cut (Part 2). */
  limit: number;
}

interface Answer {
  part: Part;
  question: string;
  url: string | null;
  seconds: number;
  transcript: string;
}

type Phase = "asking" | "prep" | "answering";

const PREP_SECONDS = 60;
const LONG_TURN_SECONDS = 120;

function buildTurns(m: SpeakingMock): Turn[] {
  const turns: Turn[] = [];
  m.part1.forEach((t, ti) => {
    const qs = t.questions.slice(0, ti === 0 ? 4 : 3);
    qs.forEach((q, qi) => {
      let lead: string | undefined;
      if (qi === 0) {
        lead =
          ti === 0
            ? `Good morning. My name is Sarah, and I'll be your examiner today. In this first part, I'd like to ask you some questions about yourself. Let's talk about ${t.topic.toLowerCase()}.`
            : `Now let's talk about ${t.topic.toLowerCase()}.`;
      }
      turns.push({ part: 1, question: q, lead, limit: 40 });
    });
  });
  turns.push({
    part: 2,
    question: m.part2.task,
    lead: "Now I'm going to give you a topic, and I'd like you to talk about it for one to two minutes. Before you talk, you'll have one minute to think about what you're going to say. You can make some notes if you wish. Here is your topic.",
    limit: LONG_TURN_SECONDS,
  });
  m.part3.forEach((q, i) =>
    turns.push({
      part: 3,
      question: q,
      lead:
        i === 0
          ? `We've been talking about ${m.part2.theme.toLowerCase()}. Now I'd like to discuss with you some more general questions related to this.`
          : undefined,
      limit: 90,
    }),
  );
  return turns;
}

export function SpeakingTest() {
  const [mock, setMock] = useState<SpeakingMock | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [stage, setStage] = useState<"intro" | "running" | "review">("intro");
  const [turnIdx, setTurnIdx] = useState(0);
  const [phase, setPhase] = useState<Phase>("asking");
  const [duration, setDuration] = useState(0);
  const [tick, setTick] = useState(0);
  const [live, setLive] = useState("");
  const [answers, setAnswers] = useState<Answer[]>([]);
  const [notes, setNotes] = useState("");
  const [support] = useState(() => ({
    synth: synthesisSupported(),
    recog: recognitionSupported(),
  }));

  const turns = useMemo(() => (mock ? buildTurns(mock) : []), [mock]);

  const stream = useRef<MediaStream | null>(null);
  const recorder = useRef<MediaRecorder | null>(null);
  const chunks = useRef<Blob[]>([]);
  const transcript = useRef<{ stop: () => string } | null>(null);
  const started = useRef(0);
  const voice = useRef<Voice | null>(null);
  const abort = useRef<AbortController | null>(null);
  const testStarted = useRef(0);
  // Mirrors `phase` for async code, so an answer cannot be finished twice
  // (a click racing the Part 2 cut-off).
  const phaseRef = useRef<Phase>("asking");
  const go = useCallback((p: Phase) => {
    phaseRef.current = p;
    setPhase(p);
  }, []);

  const loadMock = useCallback(() => {
    api
      .speakingMock()
      .then(setMock)
      .catch(() => setError(OFFLINE_MESSAGE));
  }, []);
  useEffect(loadMock, [loadMock]);

  const releaseMic = useCallback(() => {
    abort.current?.abort();
    if (synthesisSupported()) speechSynthesis.cancel();
    transcript.current?.stop();
    if (recorder.current?.state === "recording") recorder.current.stop();
    stream.current?.getTracks().forEach((t) => t.stop());
    stream.current = null;
  }, []);

  useEffect(() => releaseMic, [releaseMic]);

  const say = useCallback(async (text: string) => {
    if (!support.synth || !abort.current) return;
    voice.current ??= await examinerVoice();
    await speak(text, voice.current, 0.95, abort.current.signal);
  }, [support.synth]);

  // ── Turn flow ────────────────────────────────────────────────────────

  const startAnswer = useCallback(() => {
    chunks.current = [];
    const s = stream.current;
    if (s && typeof MediaRecorder !== "undefined") {
      const rec = new MediaRecorder(s);
      rec.ondataavailable = (e) => {
        if (e.data.size > 0) chunks.current.push(e.data);
      };
      rec.start();
      recorder.current = rec;
    }
    setLive("");
    transcript.current = startTranscript(setLive);
    started.current = Date.now();
    setTick(0);
    go("answering");
  }, [go]);

  const runTurn = useCallback(
    async (i: number) => {
      const t = turns[i];
      setTurnIdx(i);
      go("asking");
      setTick(0);
      if (t.lead) await say(t.lead);
      if (abort.current?.signal.aborted) return;

      if (t.part === 2) {
        go("prep");
        return; // the prep countdown moves on to the long turn
      }
      await say(t.question);
      if (abort.current?.signal.aborted) return;
      startAnswer();
    },
    [turns, say, startAnswer, go],
  );

  const stopRecording = useCallback(
    () =>
      new Promise<string | null>((resolve) => {
        const rec = recorder.current;
        if (!rec || rec.state !== "recording") return resolve(null);
        rec.onstop = () => {
          const blob = new Blob(chunks.current, { type: rec.mimeType || "audio/webm" });
          resolve(URL.createObjectURL(blob));
        };
        rec.stop();
      }),
    [],
  );

  const finishTest = useCallback(async () => {
    setDuration(Math.round((Date.now() - testStarted.current) / 1000));
    setStage("review");
    go("asking");
    await say("Thank you. That is the end of the speaking test.");
    releaseMic();
  }, [say, releaseMic, go]);

  const finishAnswer = useCallback(async () => {
    if (phaseRef.current !== "answering") return;
    go("asking");
    const t = turns[turnIdx];
    const text = transcript.current?.stop() ?? "";
    transcript.current = null;
    const url = await stopRecording();
    const seconds = Math.round((Date.now() - started.current) / 1000);
    setAnswers((a) => [
      ...a,
      { part: t.part, question: t.question, url, seconds, transcript: text },
    ]);
    if (t.part === 2) await say("Thank you.");
    if (turnIdx + 1 < turns.length) void runTurn(turnIdx + 1);
    else void finishTest();
  }, [turns, turnIdx, stopRecording, say, runTurn, finishTest, go]);

  const beginLongTurn = useCallback(async () => {
    go("asking");
    await say(
      "All right? Remember, you have one to two minutes for this. I'll tell you when the time is up. Can you start speaking now, please?",
    );
    if (!abort.current?.signal.aborted) startAnswer();
  }, [say, startAnswer, go]);

  // Refs so the clock can trigger the next step without re-subscribing.
  const finishRef = useRef(finishAnswer);
  const longTurnRef = useRef(beginLongTurn);
  useEffect(() => {
    finishRef.current = finishAnswer;
    longTurnRef.current = beginLongTurn;
  }, [finishAnswer, beginLongTurn]);

  useEffect(() => {
    if (stage !== "running" || (phase !== "prep" && phase !== "answering")) return;
    const part = turns[turnIdx]?.part;
    const id = setInterval(() => {
      setTick((n) => {
        const next = n + 1;
        if (phase === "prep" && next === PREP_SECONDS) {
          setTimeout(() => void longTurnRef.current(), 0);
        }
        if (phase === "answering" && part === 2 && next === LONG_TURN_SECONDS) {
          setTimeout(() => void finishRef.current(), 0);
        }
        return next;
      });
    }, 1000);
    return () => clearInterval(id);
  }, [stage, phase, turnIdx, turns]);

  const start = async () => {
    setError(null);
    try {
      stream.current = await navigator.mediaDevices.getUserMedia({ audio: true });
    } catch {
      setError(
        "Microphone access was blocked. Allow it in the browser's address bar and try again.",
      );
      return;
    }
    abort.current = new AbortController();
    testStarted.current = Date.now();
    setAnswers([]);
    setStage("running");
    void runTurn(0);
  };

  const endEarly = async () => {
    if (phase === "answering") {
      transcript.current?.stop();
      const url = await stopRecording();
      const t = turns[turnIdx];
      setAnswers((a) => [
        ...a,
        {
          part: t.part,
          question: t.question,
          url,
          seconds: Math.round((Date.now() - started.current) / 1000),
          transcript: live,
        },
      ]);
    }
    releaseMic();
    setDuration(Math.round((Date.now() - testStarted.current) / 1000));
    setStage("review");
  };

  // ── Render ───────────────────────────────────────────────────────────

  if (error && !mock) return <Alert>{error}</Alert>;
  if (!mock) return <Loading />;

  if (stage === "review") {
    return (
      <Review
        mock={mock}
        answers={answers}
        totalSeconds={duration}
        onRestart={() => {
          setStage("intro");
          setAnswers([]);
          setNotes("");
          loadMock();
        }}
      />
    );
  }

  if (stage === "intro") {
    return (
      <div>
        <PageHeader
          eyebrow="IELTS Academic · Speaking · 11–14 minutes"
          title="Speaking"
        >
          A full interview in three parts. The examiner asks each question
          aloud; your answer is recorded the moment they stop. Move on when you
          have finished — just as you would hand back to the examiner.
        </PageHeader>

        {error && (
          <div className="mb-6">
            <Alert>{error}</Alert>
          </div>
        )}

        <div className="grid gap-4 md:grid-cols-3">
          {[
            ["Part 1", "4–5 min", "Introduction and questions on familiar topics. Answer in two or three sentences — extend, don't lecture."],
            ["Part 2", "3–4 min", "One minute to prepare from a cue card, then speak for up to two minutes. You'll be stopped at 2:00."],
            ["Part 3", "4–5 min", "Abstract discussion linked to Part 2. Give opinions, reasons, comparisons and speculation."],
          ].map(([p, t, d]) => (
            <Card key={p} className="p-5">
              <div className="flex items-baseline justify-between">
                <p className="font-semibold">{p}</p>
                <p className="text-xs text-muted">{t}</p>
              </div>
              <p className="mt-2 text-sm leading-relaxed text-muted">{d}</p>
            </Card>
          ))}
        </div>

        <Card className="mt-6 flex flex-wrap items-center gap-4 p-5">
          <div className="min-w-0 flex-1 text-sm text-muted">
            <p>
              Needs your microphone. Recordings stay in this browser tab;
              only the transcript and your self-assessment are saved.
            </p>
            {!support.recog && (
              <p className="mt-1 text-amber-700 dark:text-amber-400">
                This browser cannot transcribe speech — recordings will work,
                but use Chrome or Edge for transcripts and grammar feedback.
              </p>
            )}
            {!support.synth && (
              <p className="mt-1 text-amber-700 dark:text-amber-400">
                No speech synthesis here: read the questions on screen instead.
              </p>
            )}
          </div>
          <Button variant="primary" onClick={() => void start()}>
            Start the interview
          </Button>
        </Card>
      </div>
    );
  }

  // ── Running ──────────────────────────────────────────────────────────
  const t = turns[turnIdx];
  const card = mock.part2;
  const over = phase === "answering" && t.part !== 2 && tick > t.limit;
  const partTurns = turns.filter((x) => x.part === t.part);
  const posInPart = partTurns.indexOf(t) + 1;

  return (
    <div className="mx-auto max-w-3xl">
      <div className="mb-6 flex items-center gap-3">
        {[1, 2, 3].map((p) => (
          <div key={p} className="flex flex-1 items-center gap-2">
            <span
              className={cx(
                "h-1.5 flex-1 rounded-full",
                p < t.part ? "bg-speaking" : p === t.part ? "bg-speaking/60" : "bg-line",
              )}
            />
            <span className={cx("text-xs", p === t.part ? "font-semibold" : "text-muted")}>
              Part {p}
            </span>
          </div>
        ))}
        <Button size="sm" variant="ghost" onClick={() => void endEarly()}>
          End test
        </Button>
      </div>

      <Card className="p-6 sm:p-8">
        <div className="flex items-center justify-between">
          <SectionLabel>
            Part {t.part}
            {t.part !== 2 && ` · question ${posInPart} of ${partTurns.length}`}
          </SectionLabel>
          <span
            className={cx(
              "font-mono text-sm tabular-nums",
              over ? "text-amber-600 dark:text-amber-400" : "text-muted",
            )}
          >
            {phase === "prep" && `Preparation ${formatClock(PREP_SECONDS - tick)}`}
            {phase === "answering" &&
              (t.part === 2 ? formatClock(LONG_TURN_SECONDS - tick) : formatClock(tick))}
          </span>
        </div>

        {t.part === 2 ? (
          <div className="mt-5 rounded-xl border-2 border-dashed border-line p-5">
            <p className="font-serif text-xl font-semibold leading-snug">{card.task}</p>
            <p className="mt-3 text-sm text-muted">You should say:</p>
            <ul className="mt-1 space-y-1 font-serif text-[16px]">
              {card.bullets.map((b) => (
                <li key={b} className="pl-4">
                  {b}
                </li>
              ))}
            </ul>
            <p className="mt-1 font-serif text-[16px]">{card.explain}</p>
          </div>
        ) : (
          <p className="mt-5 font-serif text-2xl leading-snug">
            {phase === "asking" && support.synth ? (
              <span className="text-muted">The examiner is speaking…</span>
            ) : (
              t.question
            )}
          </p>
        )}

        {t.part === 2 && (phase === "prep" || phase === "answering") && (
          <textarea
            value={notes}
            onChange={(e) => setNotes(e.target.value)}
            rows={4}
            placeholder="Notes — keywords only, you won't have time for sentences."
            className="mt-4 w-full rounded-lg border border-line bg-surface-2/50 p-3 text-sm outline-none focus:border-accent"
          />
        )}

        <div className="mt-6 flex flex-wrap items-center gap-3">
          {phase === "answering" && (
            <>
              <span className="flex items-center gap-2 text-sm font-medium text-speaking">
                <span className="size-2.5 animate-pulse rounded-full bg-speaking" />
                Recording
              </span>
              <Button variant="primary" className="ml-auto" onClick={() => void finishAnswer()}>
                {turnIdx + 1 < turns.length ? "Done — next question" : "Finish"}
              </Button>
            </>
          )}
          {phase === "prep" && (
            <Button className="ml-auto" onClick={() => void beginLongTurn()}>
              I&apos;m ready to speak
            </Button>
          )}
          {phase === "asking" && <span className="text-sm text-muted">Listen…</span>}
        </div>

        {over && (
          <p className="mt-3 text-xs text-amber-700 dark:text-amber-400">
            Long enough for Part {t.part}. In the test the examiner would move
            you on.
          </p>
        )}

        {phase === "answering" && support.recog && (
          <p className="mt-5 min-h-12 rounded-lg bg-surface-2/60 p-3 text-sm leading-relaxed text-muted">
            {live || "Transcript appears as you speak…"}
          </p>
        )}
      </Card>
    </div>
  );
}

// ── Review ─────────────────────────────────────────────────────────────

function Review({
  mock,
  answers,
  totalSeconds,
  onRestart,
}: {
  mock: SpeakingMock;
  answers: Answer[];
  totalSeconds: number;
  onRestart: () => void;
}) {
  const [scores, setScores] = useState<Record<string, number>>({});
  const [report, setReport] = useState<SpeechReport | null>(null);
  /** Id of the saved result, once saved. */
  const [saved, setSaved] = useState<number | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const allText = answers.map((a) => a.transcript).filter(Boolean).join(". ");
  const spoken = answers.reduce((n, a) => n + a.seconds, 0);
  const words = countWords(allText);
  const fillers = countFillers(allText);
  const wpm = spoken > 0 ? Math.round(words / (spoken / 60)) : 0;
  const band = criteriaBand(SPEAKING_CRITERIA, scores);

  useEffect(() => {
    if (!allText) return;
    api.analyseSpeech(allText).then(setReport).catch(() => {});
  }, [allText]);

  // Self-rating is optional: the examiner marks the transcript. Unrated
  // criteria go as 0, which the API reads as "not self-assessed".
  const save = async () => {
    setSaving(true);
    setError(null);
    try {
      const r = await api.saveSpeaking({
        cardId: mock.part2.id,
        title: `Mock interview — ${mock.part2.theme}`,
        durationSeconds: totalSeconds,
        criteria: {
          fluency: scores.fluency ?? 0,
          lexical: scores.lexical ?? 0,
          grammar: scores.grammar ?? 0,
          pronunciation: scores.pronunciation ?? 0,
        },
        answers: answers.map(({ part, question, transcript, seconds }) => ({
          part,
          question,
          transcript,
          seconds,
        })),
        notes: "",
      });
      setSaved(r.id);
    } catch {
      setError("Could not save the result.");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div>
      <PageHeader
        eyebrow="Speaking · review"
        title="Listen back, then get your band"
        actions={<Button onClick={onRestart}>New interview</Button>}
      >
        Save the interview and the examiner marks your transcript on the four
        criteria. It cannot hear you, so rate Pronunciation yourself — the
        other self-ratings are optional, for comparison.
      </PageHeader>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]">
        <div className="space-y-3">
          <div className="grid grid-cols-3 gap-3">
            {[
              ["Speaking time", formatClock(spoken)],
              ["Words / minute", wpm ? String(wpm) : "—"],
              ["Fillers", allText ? String(fillers) : "—"],
            ].map(([l, v]) => (
              <Card key={l} className="p-4">
                <SectionLabel>{l}</SectionLabel>
                <p className="mt-1 text-xl font-semibold tabular-nums">{v}</p>
              </Card>
            ))}
          </div>
          <p className="px-1 text-xs text-muted">
            A natural pace is roughly 120–160 words per minute. Fillers counted:
            um, uh, er, like, you know, I mean, basically, actually, sort of,
            kind of.
          </p>

          {answers.length === 0 && <Alert tone="info">No answers were recorded.</Alert>}

          {answers.map((a, i) => (
            <Card key={i} className="p-4">
              <div className="flex items-baseline gap-2">
                <span className="rounded-md bg-speaking/10 px-1.5 py-0.5 text-[11px] font-semibold text-speaking">
                  Part {a.part}
                </span>
                <p className="flex-1 text-sm font-medium">{a.question}</p>
                <span className="font-mono text-xs text-muted">{formatClock(a.seconds)}</span>
              </div>
              {a.url && <audio controls src={a.url} className="mt-3 h-9 w-full" />}
              {a.transcript && (
                <p className="mt-3 text-sm leading-relaxed text-muted">{a.transcript}</p>
              )}
            </Card>
          ))}
        </div>

        <div className="space-y-6">
          {saved !== null && (
            <AssessmentPanel key={saved} subject="result" id={saved} />
          )}

          <Card className="p-5">
            <div className="mb-4 flex items-baseline justify-between">
              <SectionLabel>Self-assessment</SectionLabel>
              {saved !== null && (
                <span className="text-xs font-medium text-emerald-600 dark:text-emerald-400">
                  Saved{band !== undefined && ` · your band ${formatBand(band)}`}
                </span>
              )}
            </div>
            <CriteriaRater
              criteria={SPEAKING_CRITERIA}
              values={scores}
              onChange={(id, b) => setScores((s) => ({ ...s, [id]: b }))}
            />
            {error && (
              <div className="mt-3">
                <Alert>{error}</Alert>
              </div>
            )}
            <div className="mt-4 flex justify-end">
              <Button
                variant="primary"
                disabled={saving || saved !== null || answers.length === 0}
                onClick={() => void save()}
              >
                {saved !== null ? "Saved" : saving ? "Saving…" : "Save & mark"}
              </Button>
            </div>
          </Card>

          {report && (
            <Card className="p-5">
              <SectionLabel className="mb-3">Grammar in your transcript</SectionLabel>
              <FindingsPanel findings={report.findings} />
              <p className="mt-3 text-xs text-muted">
                Speech recognition tidies grammar as it transcribes, so this
                under-reports — treat every hit as real.
              </p>
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}
