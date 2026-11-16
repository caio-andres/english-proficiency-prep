// Browser speech: synthesis for the Listening recordings and the Speaking
// examiner, recognition for Speaking transcripts.
//
// The Listening paper ships as scripts rather than audio files. That
// keeps the content editable as text and the repo small, at the cost of
// a synthetic voice — fine for practising the question formats, and the
// browsers' neural voices are far better than they used to be. Real
// recordings can replace this later without touching the question data.

import type { Speaker } from "./types";

export const synthesisSupported = () =>
  typeof window !== "undefined" && "speechSynthesis" in window;

/** Voices load asynchronously in Chrome; wait for them (briefly). */
export function loadVoices(): Promise<SpeechSynthesisVoice[]> {
  if (!synthesisSupported()) return Promise.resolve([]);
  return new Promise((resolve) => {
    const now = speechSynthesis.getVoices();
    if (now.length) return resolve(now);
    const done = () => {
      speechSynthesis.removeEventListener("voiceschanged", done);
      resolve(speechSynthesis.getVoices());
    };
    speechSynthesis.addEventListener("voiceschanged", done);
    setTimeout(done, 1500);
  });
}

// Name fragments of common voices on Windows, macOS, Chrome and Edge.
// FEMALE is tested first because "female" contains "male".
const FEMALE =
  /female|zira|hazel|susan|libby|sonia|maisie|mia|aria|jenny|emma|natasha|kate|serena|karen|moira|tessa|samantha|fiona|victoria|ava|allison|catherine|clara|heera|michelle|nancy|sara|joanna|amy|olivia|isla/i;
const MALE =
  /\bmale|george|ryan|thomas|guy|david|mark|daniel|oliver|arthur|william|james|alex|fred|liam|brian|christopher|eric|roger|steffan|tom\b|ethan|noah|rishi|connor|mitchell/i;

// IELTS recordings use a range of accents, but British English is the
// default; prefer it, then the other Commonwealth accents, then US.
const ACCENT_ORDER = ["en-GB", "en-AU", "en-IE", "en-NZ", "en-CA", "en-US"];

function rank(v: SpeechSynthesisVoice) {
  const accent = ACCENT_ORDER.indexOf(v.lang.replace("_", "-"));
  const quality = /natural|online|neural|premium|enhanced|google/i.test(v.name)
    ? 0
    : 1;
  return quality * 10 + (accent === -1 ? 9 : accent);
}

export interface Voice {
  voice: SpeechSynthesisVoice | null;
  pitch: number;
}

/**
 * Gives each speaker a distinct voice of the right gender where the
 * system has one, and falls back to pitch shifts where it does not.
 */
export function castVoices(
  speakers: Speaker[],
  voices: SpeechSynthesisVoice[],
): Record<string, Voice> {
  const english = voices
    .filter((v) => v.lang.toLowerCase().startsWith("en"))
    .sort((a, b) => rank(a) - rank(b));
  // Match on the voice's own name, not the "- English (United States)"
  // suffix, where fragments like "eric" in "America" would misfire.
  const own = (v: SpeechSynthesisVoice) => v.name.split(" - ")[0];
  const pools = {
    female: english.filter((v) => FEMALE.test(own(v))),
    male: english.filter((v) => !FEMALE.test(own(v)) && MALE.test(own(v))),
  };
  const used = { female: 0, male: 0 };
  const out: Record<string, Voice> = {};

  for (const s of speakers) {
    const pool = pools[s.gender];
    const n = used[s.gender]++;
    if (pool.length > 0) {
      // Reusing a voice for a second speaker of the same gender: shift
      // the pitch so the two remain distinguishable.
      out[s.name] = {
        voice: pool[n % pool.length],
        pitch: n >= pool.length ? (s.gender === "female" ? 1.15 : 0.85) : 1,
      };
    } else {
      out[s.name] = {
        voice: english[0] ?? null,
        pitch: (s.gender === "female" ? 1.2 : 0.8) + n * 0.08,
      };
    }
  }
  return out;
}

/**
 * Speaks text and resolves when it finishes or the signal aborts. Long
 * text is split into sentences: Chrome silently stops utterances that
 * run past roughly fifteen seconds.
 */
export async function speak(
  text: string,
  voice: Voice,
  rate: number,
  signal: AbortSignal,
): Promise<void> {
  const sentences = text.match(/[^.!?]+[.!?]*["”’)]?\s*/g) ?? [text];
  for (const s of sentences) {
    if (signal.aborted) return;
    await new Promise<void>((resolve) => {
      const u = new SpeechSynthesisUtterance(s.trim());
      if (voice.voice) {
        u.voice = voice.voice;
        u.lang = voice.voice.lang;
      } else {
        u.lang = "en-GB";
      }
      u.pitch = voice.pitch;
      u.rate = rate;
      const finish = () => {
        signal.removeEventListener("abort", onAbort);
        resolve();
      };
      const onAbort = () => {
        speechSynthesis.cancel();
        finish();
      };
      u.onend = finish;
      u.onerror = finish;
      signal.addEventListener("abort", onAbort, { once: true });
      speechSynthesis.speak(u);
    });
  }
}

/** A single voice for the Speaking examiner. */
export async function examinerVoice(): Promise<Voice> {
  const voices = await loadVoices();
  return castVoices([{ name: "Examiner", gender: "female" }], voices).Examiner;
}

// ── Recognition ────────────────────────────────────────────────────────

// The Web Speech recognition API is not in the TypeScript DOM library
// yet, so describe the part we use.
interface RecognitionResult {
  isFinal: boolean;
  0: { transcript: string };
}
interface RecognitionEvent {
  resultIndex: number;
  results: ArrayLike<RecognitionResult>;
}
export interface Recognition {
  lang: string;
  continuous: boolean;
  interimResults: boolean;
  onresult: ((e: RecognitionEvent) => void) | null;
  onend: (() => void) | null;
  onerror: ((e: { error: string }) => void) | null;
  start(): void;
  stop(): void;
}

type RecognitionCtor = new () => Recognition;

function recognitionCtor(): RecognitionCtor | null {
  if (typeof window === "undefined") return null;
  const w = window as unknown as {
    SpeechRecognition?: RecognitionCtor;
    webkitSpeechRecognition?: RecognitionCtor;
  };
  return w.SpeechRecognition ?? w.webkitSpeechRecognition ?? null;
}

export const recognitionSupported = () => recognitionCtor() !== null;

/**
 * Starts a transcription that survives the pauses after which Chrome
 * ends recognition on its own. Returns a stop function that resolves to
 * the full transcript.
 */
export function startTranscript(onUpdate: (text: string) => void): {
  stop: () => string;
} {
  const Ctor = recognitionCtor();
  if (!Ctor) return { stop: () => "" };

  let finals = "";
  let interim = "";
  let active = true;
  const rec = new Ctor();
  rec.lang = "en-GB";
  rec.continuous = true;
  rec.interimResults = true;
  rec.onresult = (e) => {
    interim = "";
    for (let i = e.resultIndex; i < e.results.length; i++) {
      const r = e.results[i];
      if (r.isFinal) finals += r[0].transcript.trim() + " ";
      else interim += r[0].transcript;
    }
    onUpdate((finals + interim).trim());
  };
  rec.onend = () => {
    if (active) {
      try {
        rec.start();
      } catch {
        // already restarting
      }
    }
  };
  rec.onerror = (e) => {
    if (e.error === "not-allowed" || e.error === "service-not-allowed") {
      active = false;
    }
  };
  try {
    rec.start();
  } catch {
    active = false;
  }

  return {
    stop: () => {
      active = false;
      try {
        rec.stop();
      } catch {
        // not running
      }
      return (finals + interim).trim();
    },
  };
}

// ── Transcript metrics ─────────────────────────────────────────────────

const FILLERS = /\b(um+|uh+|er+m?|ah+|like|you know|i mean|basically|actually|sort of|kind of)\b/gi;

export function countWords(text: string) {
  return text.trim() === "" ? 0 : text.trim().split(/\s+/).length;
}

export function countFillers(text: string) {
  return (text.match(FILLERS) ?? []).length;
}
