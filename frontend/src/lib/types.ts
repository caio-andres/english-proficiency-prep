// Mirrors the Go types in backend/internal/lint and backend/internal/store.
// Kept hand-written rather than generated: the surface is small, and a
// mismatch shows up immediately in the editor.

export type Task = "task1" | "task2";

export type Severity = "error" | "warning" | "hint";

export interface Finding {
  rule: string;
  category: number;
  categoryName: string;
  severity: Severity;
  match?: string;
  line?: number;
  col?: number;
  message: string;
  suggestion?: string;
}

export interface Check {
  id: string;
  label: string;
  passed: boolean;
  detail?: string;
}

export interface Counts {
  errors: number;
  warnings: number;
  hints: number;
}

export interface Report {
  task: Task;
  wordCount: number;
  minWords: number;
  targetWords: number;
  paragraphs: number;
  findings: Finding[];
  counts: Counts;
  checklist: Check[];
}

export type EssayType =
  | "opinion"
  | "discussion"
  | "evaluation"
  | "problem-solution";

export interface Essay {
  id: string;
  question: string;
  type: EssayType;
  topic: string;
  guidance?: string;
}

export interface RandomEssay {
  essay: Essay;
  structure: string;
}

export interface ChartSource {
  id: string;
  name: string;
  url: string;
  lookFor: string;
  chartKind: string;
}

export interface Attempt {
  id: number;
  task: Task;
  prompt: string;
  sourceUrl?: string;
  answer: string;
  wordCount: number;
  durationSeconds: number;
  errors: number;
  warnings: number;
  report?: Report;
  selfBand?: number;
  teacherBand?: number;
  notes?: string;
  createdAt: string;
}

export interface CategoryCount {
  category: number;
  name: string;
  count: number;
}

export interface Stats {
  totalAttempts: number;
  task1Attempts: number;
  task2Attempts: number;
  avgErrorsPerAttempt: number;
  avgWordCount: number;
  attemptsLastSevenDays: number;
  worstCategories: CategoryCount[];
}

/** Official time allowance per task, in seconds. */
export const TASK_SECONDS: Record<Task, number> = {
  task1: 20 * 60,
  task2: 40 * 60,
};

export const TASK_LABEL: Record<Task, string> = {
  task1: "Task 1 — chart report",
  task2: "Task 2 — essay",
};
