import type {
  Attempt,
  ChartSource,
  Essay,
  EssayType,
  GraderInfo,
  ModuleId,
  Overview,
  RandomEssay,
  Report,
  Result,
  SpeakingCriteria,
  SpeakingMock,
  SpeechReport,
  Stats,
  SubmitResult,
  Task,
  Test,
  TestSummary,
  Visual,
} from "./types";

const BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

/**
 * The exam every screen currently works against. Everything below takes
 * it as a parameter, so supporting a second exam is a selector in the
 * header rather than a change to each call.
 */
export const EXAM = "ielts-academic";

export const OFFLINE_MESSAGE =
  "Cannot reach the API — is the Go server running on :8080?";

class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    ...init,
    headers: { "Content-Type": "application/json", ...init?.headers },
  });

  if (!res.ok) {
    let detail = res.statusText;
    try {
      const body = (await res.json()) as { error?: string };
      if (body.error) detail = body.error;
    } catch {
      // non-JSON error body; the status text will do
    }
    throw new ApiError(detail, res.status);
  }

  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

const post = (body: unknown): RequestInit => ({
  method: "POST",
  body: JSON.stringify(body),
});

export const api = {
  // ── Exams ────────────────────────────────────────────────────────────
  overview: (exam = EXAM) => request<Overview>(`/api/exams/${exam}/overview`),

  tests: (module: ModuleId, exam = EXAM) =>
    request<TestSummary[]>(`/api/exams/${exam}/tests?module=${module}`),

  test: (id: string) => request<Test>(`/api/tests/${id}`),

  submitTest: (
    id: string,
    answers: Record<string, string>,
    durationSeconds: number,
  ) =>
    request<SubmitResult>(
      `/api/tests/${id}/submit`,
      post({ answers, durationSeconds }),
    ),

  result: (id: number) => request<Result>(`/api/results/${id}`),

  /** Mark a saved Speaking interview again (Listening/Reading use the key). */
  assessResult: (id: number) =>
    request<{ id: number }>(`/api/results/${id}/assess`, post({})),

  results: (module?: ModuleId, exam = EXAM, limit = 100) => {
    const q = new URLSearchParams({ limit: String(limit) });
    if (module) q.set("module", module);
    return request<Result[]>(`/api/exams/${exam}/results?${q}`);
  },

  // ── Speaking ─────────────────────────────────────────────────────────
  speakingMock: (exam = EXAM) =>
    request<SpeakingMock>(`/api/exams/${exam}/speaking/mock`),

  saveSpeaking: (
    body: {
      cardId: string;
      title: string;
      durationSeconds: number;
      criteria: SpeakingCriteria;
      answers: {
        part: number;
        question: string;
        transcript: string;
        seconds: number;
      }[];
      notes: string;
    },
    exam = EXAM,
  ) =>
    request<{ id: number; band?: number }>(
      `/api/exams/${exam}/speaking/results`,
      post(body),
    ),

  analyseSpeech: (text: string) =>
    request<SpeechReport>("/api/analyse-speech", post({ text })),

  // ── Writing ──────────────────────────────────────────────────────────
  /** Analyse without saving — called while the user types. */
  analyse: (task: Task, answer: string) =>
    request<Report>("/api/analyse", post({ task, answer })),

  submit: (body: {
    task: Task;
    prompt: string;
    refId?: string;
    sourceUrl?: string;
    answer: string;
    durationSeconds: number;
    notes?: string;
  }) =>
    request<{ id: number; report: Report }>(
      "/api/attempts/",
      post({ exam: EXAM, sourceUrl: "", refId: "", notes: "", ...body }),
    ),

  attempts: (task?: Task, limit = 50) => {
    const q = new URLSearchParams({ limit: String(limit) });
    if (task) q.set("task", task);
    return request<Attempt[]>(`/api/attempts/?${q}`);
  },

  attempt: (id: number) => request<Attempt>(`/api/attempts/${id}`),

  /** Mark a saved Writing attempt again. */
  assessAttempt: (id: number) =>
    request<{ id: number }>(`/api/attempts/${id}/assess`, post({})),

  /** Which engine marks Writing and Speaking. */
  grader: () => request<GraderInfo>("/api/grader"),

  setBands: (
    id: number,
    body: { selfBand?: number; teacherBand?: number; notes?: string },
  ) =>
    request<void>(`/api/attempts/${id}/bands`, {
      method: "PATCH",
      body: JSON.stringify({
        selfBand: null,
        teacherBand: null,
        notes: "",
        ...body,
      }),
    }),

  stats: () => request<Stats>("/api/stats"),

  essays: (type?: EssayType) =>
    request<Essay[]>(`/api/prompts/essays${type ? `?type=${type}` : ""}`),

  randomEssay: (type?: EssayType) =>
    request<RandomEssay>(
      `/api/prompts/essays/random${type ? `?type=${type}` : ""}`,
    ),

  visuals: (exam = EXAM) => request<Visual[]>(`/api/exams/${exam}/visuals`),

  randomVisual: (not?: string, exam = EXAM) =>
    request<Visual>(
      `/api/exams/${exam}/visuals/random${not ? `?not=${not}` : ""}`,
    ),

  charts: () => request<ChartSource[]>("/api/prompts/charts"),
};

export { ApiError };
