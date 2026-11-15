import type {
  Attempt,
  ChartSource,
  Essay,
  EssayType,
  RandomEssay,
  Report,
  Stats,
  Task,
} from "./types";

const BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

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

export const api = {
  /** Analyse without saving — called while the user types. */
  analyse: (task: Task, answer: string) =>
    request<Report>("/api/analyse", {
      method: "POST",
      body: JSON.stringify({ task, answer }),
    }),

  submit: (body: {
    task: Task;
    prompt: string;
    sourceUrl?: string;
    answer: string;
    durationSeconds: number;
    notes?: string;
  }) =>
    request<{ id: number; report: Report }>("/api/attempts/", {
      method: "POST",
      body: JSON.stringify({
        sourceUrl: "",
        notes: "",
        ...body,
      }),
    }),

  attempts: (task?: Task, limit = 50) => {
    const q = new URLSearchParams({ limit: String(limit) });
    if (task) q.set("task", task);
    return request<Attempt[]>(`/api/attempts/?${q}`);
  },

  attempt: (id: number) => request<Attempt>(`/api/attempts/${id}`),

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

  charts: () => request<ChartSource[]>("/api/prompts/charts"),

  randomChart: () => request<ChartSource>("/api/prompts/charts/random"),
};

export { ApiError };
