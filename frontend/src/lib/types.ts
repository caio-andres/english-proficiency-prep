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
  | "problem-solution"
  | "two-part";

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
  exam: string;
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
  /** Bank prompt answered: a Task 1 visual or Task 2 question id. */
  refId?: string;
  autoBand?: number;
  assessStatus?: AssessStatus;
  assessment?: AssessmentRecord;
}

// ── Automatic assessment ───────────────────────────────────────────────

export type AssessStatus = "" | "pending" | "done" | "failed";

export interface AssessedCriterion {
  id: string;
  name: string;
  band: number;
  comment: string;
}

export interface Correction {
  original: string;
  corrected: string;
  explanation: string;
}

/** What the examiner (Claude CLI) or the offline heuristic returns. */
export interface Assessment {
  engine: "claude" | "heuristic";
  model?: string;
  band: number;
  criteria: AssessedCriterion[];
  summary: string;
  strengths?: string[];
  improvements?: string[];
  corrections?: Correction[];
  notes?: string[];
}

/** The stored row: status plus the assessment once done. */
export interface AssessmentRecord {
  subject: "attempt" | "result";
  subjectId: number;
  status: Exclude<AssessStatus, "">;
  engine?: string;
  band?: number;
  report?: Assessment;
  error?: string;
  updatedAt: string;
}

export interface GraderInfo {
  engine: "claude" | "heuristic";
  model?: string;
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

// ── Exams ──────────────────────────────────────────────────────────────

export type ModuleId = "listening" | "reading" | "writing" | "speaking";

export interface ExamPart {
  name: string;
  detail: string;
}

export interface ExamModule {
  id: ModuleId;
  name: string;
  minutes: number;
  questions?: number;
  summary: string;
  parts: ExamPart[];
}

export interface Exam {
  id: string;
  name: string;
  scale: string;
  maxScore: number;
  modules: ExamModule[];
}

export interface ModuleSummary {
  module: ModuleId;
  sessions: number;
  latestBand?: number;
  bestBand?: number;
  lastAt?: string;
}

export interface Overview {
  exam: Exam;
  modules: ModuleSummary[];
  overall?: number;
}

// ── Listening and Reading tests ────────────────────────────────────────

export type GroupType = "mcq" | "tfng" | "ynng" | "matching" | "completion";

export interface Option {
  key: string;
  text: string;
}

export interface Question {
  number: number;
  prompt: string;
  options?: Option[];
}

export interface QuestionGroup {
  type: GroupType;
  instructions: string;
  title?: string;
  options?: Option[];
  questions: Question[];
}

export interface Speaker {
  name: string;
  gender: "female" | "male";
}

export interface ScriptLine {
  speaker: string;
  text: string;
  pause?: number;
}

export interface Section {
  title: string;
  context?: string;
  heading?: string;
  paragraphs?: { label?: string; text: string }[];
  speakers?: Speaker[];
  script?: ScriptLine[];
  groups: QuestionGroup[];
}

export interface Test {
  id: string;
  exam: string;
  module: ModuleId;
  title: string;
  minutes: number;
  sections: Section[];
}

export interface TestSummary {
  id: string;
  exam: string;
  module: ModuleId;
  title: string;
  minutes: number;
  questions: number;
  sections: string[];
}

export interface GradeItem {
  number: number;
  given: string;
  correct: boolean;
  answer: string[];
  explanation?: string;
  /** 1-based section (Part / Passage) the question belongs to. */
  section?: number;
  type?: GroupType;
  prompt?: string;
  options?: Option[];
}

/** Score on one slice of a paper: a section or a question type. */
export interface PartScore {
  key: string;
  label: string;
  score: number;
  max: number;
}

export interface Grade {
  score: number;
  max: number;
  items: GradeItem[];
  sections?: PartScore[];
  types?: PartScore[];
}

export interface SubmitResult {
  id: number;
  band: number;
  grade: Grade;
}

export interface Result {
  id: number;
  exam: string;
  module: ModuleId;
  refId?: string;
  title: string;
  score?: number;
  maxScore?: number;
  band?: number;
  durationSeconds: number;
  createdAt: string;
  /** Listening/Reading: a Grade. Speaking: the saved interview. */
  detail?: Grade | SpeakingDetail;
  autoBand?: number;
  assessStatus?: AssessStatus;
  assessment?: AssessmentRecord;
}

export interface SpeakingDetail {
  cardId: string;
  title: string;
  durationSeconds: number;
  criteria: SpeakingCriteria;
  answers: { part: number; question: string; transcript: string; seconds: number }[];
  notes: string;
}

// ── Speaking ───────────────────────────────────────────────────────────

export interface SpeakingTopic {
  topic: string;
  opening?: boolean;
  questions: string[];
}

export interface CueCard {
  id: string;
  task: string;
  bullets: string[];
  explain: string;
  theme: string;
  part3: string[];
}

export interface SpeakingMock {
  part1: SpeakingTopic[];
  part2: CueCard;
  part3: string[];
}

export interface SpeakingCriteria {
  fluency: number;
  lexical: number;
  grammar: number;
  pronunciation: number;
}

export interface SpeechReport {
  wordCount: number;
  findings: Finding[];
}

// ── Writing Task 1 visuals ─────────────────────────────────────────────

export interface Visual {
  id: string;
  kind: "line" | "bar" | "pie" | "table" | "process";
  title: string;
  prompt: string;
  unit?: string;
  yLabel?: string;
  categories?: string[];
  series?: { name: string; values: number[] }[];
  pies?: { label: string; slices: { name: string; value: number }[] }[];
  table?: { columns: string[]; rows: string[][] };
  steps?: { label: string; detail?: string }[];
  keyFeatures: string[];
}
