# IELTS Trainer

Full IELTS Academic practice — Listening, Reading, Writing and Speaking —
scored on the band scale, with a rule-based linter aimed at
Portuguese-transfer errors.

Built for one exam on **18 December 2026**, and structured so the same app can
take on IELTS General Training, TOEFL and others later: everything
exam-specific lives behind an exam id (`ielts-academic`).

## The four papers

| Paper | What you get | How it is scored |
| --- | --- | --- |
| **Listening** | Full test: 4 parts, 40 questions (form/note completion, multiple choice, matching). Audio is synthesised from scripts by the browser, with a voice per speaker and the reading pauses of the real recording. *Exam mode* plays Parts 1–4 once, without stopping; *practice mode* replays a part and changes speed. | Auto-marked → band via the published conversion table. Transcripts shown after marking. |
| **Reading** | Full test: 3 passages, 40 questions (TRUE/FALSE/NOT GIVEN, YES/NO/NOT GIVEN, matching headings, matching information/features, summary and note completion, multiple choice). Split view like the computer-delivered test; 60-minute countdown that submits at zero. | Auto-marked → band. Every question has an explanation pointing at the passage. |
| **Writing** | **Task 1** — line graphs, bar charts, pie charts, tables and process diagrams rendered in the app, with the official instructions. **Task 2** — opinion, discussion, advantages/disadvantages, problem/solution and two-part questions. | Live linter + structure checklist, then a self-assessment on the four official criteria (TA/TR, CC, LR, GRA). |
| **Speaking** | Mock interview: Part 1 (opening topic + two others), Part 2 cue card with 1 min preparation and a hard 2:00 cut-off, Part 3 discussion. The examiner speaks each question; answers are recorded and transcribed. | Playback, words per minute, filler count, grammar findings on the transcript, self-assessment on the four criteria (FC, LR, GRA, P). |

The dashboard shows the latest band per paper and, once all four have one, an
estimated overall band rounded the IELTS way (.25 and .75 round up).

### Adding material

Content is JSON embedded in the binary — no database seeding:

```
backend/internal/content/data/<exam>/
  listening/*.json      full tests (sections, script, question groups)
  reading/*.json        full tests (sections, paragraphs, question groups)
  speaking.json         Part 1 topics and Part 2 cue cards with Part 3 questions
  writing-task1.json    Task 1 visuals (line | bar | pie | table | process)
```

The loader validates every file at start-up (question numbering, answers
present and among the options, speakers declared), and `go test ./...` checks
each full test has exactly 40 questions.

## Why a linter and not a model

The analysis is 38 regex rules rather than an LLM call, for three reasons:

- **Every finding names a rule you can study.** "This is wrong" teaches nothing;
  `bare-verb-after-preposition` teaches the rule behind every future instance.
- **It is deterministic.** The same text always produces the same findings, so
  progress across attempts is comparable.
- **It is instant and free.** A model call on every keystroke is neither.

An LLM pass belongs on top of this later, for the judgements regexes cannot
make — argument quality, coherence, whether an example actually supports its
claim. The mechanical layer should stay mechanical.

## The writing pad

- **Timed writing pad** — 20 minutes for Task 1, 40 for Task 2, live word count
  against both the official minimum and a safety target.
- **Live analysis** — findings appear as you type, debounced 700 ms.
- **Structure checklist** — the required moves per task (overview paragraph,
  stated position, concession, hedging, specific figures), the same list every
  time so it is comparable across attempts.
- **Prompt bank** — 16 Task 2 questions across all five question types, 6
  built-in Task 1 visuals, and external chart sources for real data.
- **Speaking transcripts** — the same rules (families 1–8 only) run over
  what you said, since the transfer errors are the same in speech.
- **History and trends** — which error family you break most, which is the only
  number worth acting on week to week.

## Error families

The eight transfer-error categories the linter groups findings under, plus two
for register and task structure:

| # | Family | Example caught |
| --- | --- | --- |
| 1 | Uncountable nouns | *two homeworks* → homework |
| 2 | Gerund after preposition | *without lose* → without losing |
| 3 | Missing subject | *Is important to practise* → It is important |
| 4 | Prepositions | *pass in an exam* → pass the exam |
| 5 | Articles | *to Netherlands* → to the Netherlands |
| 6 | Noun vs verb | *will choice* → will choose |
| 7 | Relative clauses | *the university that I will study* → where I will study |
| 8 | Tense agreement | *the advantages is* → the advantages are |
| 9 | Academic register | contractions, *plastic money*, memorised filler |
| 10 | Task structure | word count, Task 1 causal claims, double connectors |

## Stack

| Layer | Choice | Why |
| --- | --- | --- |
| Backend | Go 1.26, [chi](https://github.com/go-chi/chi) | stdlib-shaped router, no framework to outgrow |
| Storage | SQLite via `modernc.org/sqlite` (pure Go, no CGO) | single user; `store.Store` is an interface, so Postgres is a swap |
| Frontend | Next.js 16 (App Router), React 19, Tailwind 4 | fast to build, and the market most likely to matter later |

`store.Store` being an interface is the one piece of architecture worth having
up front — it is what makes "scale this later" a change in one package rather
than a rewrite.

## Running it

Two processes. The backend serves `:8080`, the frontend `:3000`.

```bash
# backend
cd backend
go run ./cmd/server            # or: make run

# frontend, in another shell
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

Then open <http://localhost:3000>.

Environment:

| Variable | Default | What it does |
| --- | --- | --- |
| `ADDR` | `:8080` | backend listen address |
| `DB_PATH` | `ielts.db` | SQLite file |
| `CORS_ORIGIN` | `http://localhost:3000` | allowed browser origin |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | where the frontend looks for the API |

## Tests

```bash
cd backend && go test ./...
```

Every case in `internal/lint/lint_test.go` is a sentence that was actually
written or spoken, so a regression is a regression against the errors that
matter. `TestNoFalsePositives` guards the other direction: a linter that cries
wolf gets ignored, and then it is worse than nothing.

## API

| Method | Path | Purpose |
| --- | --- | --- |
| `POST` | `/api/analyse` | analyse without saving (called while typing) |
| `POST` | `/api/attempts/` | save an attempt with its report |
| `GET` | `/api/attempts/` | list attempts (`?task=`, `?limit=`) |
| `GET` | `/api/attempts/{id}` | one attempt in full |
| `PATCH` | `/api/attempts/{id}/bands` | record a self or teacher band |
| `GET` | `/api/stats` | totals and worst error families |
| `GET` | `/api/prompts/essays` | Task 2 bank (`?type=`) |
| `GET` | `/api/prompts/essays/random` | one question plus its required structure |
| `GET` | `/api/prompts/charts` | Task 1 chart sources |
| `GET` | `/api/rules` | the rule catalogue, for the reference page |
| `GET` | `/api/exams` | supported exams, their papers and timings |
| `GET` | `/api/exams/{exam}/overview` | latest/best band per paper and overall estimate |
| `GET` | `/api/exams/{exam}/tests?module=` | Listening/Reading tests |
| `GET` | `/api/tests/{id}` | a test without answers |
| `POST` | `/api/tests/{id}/submit` | mark, convert to band, save |
| `GET` | `/api/exams/{exam}/results?module=` | Listening/Reading/Speaking history |
| `GET` | `/api/exams/{exam}/speaking/mock` | a random full interview |
| `POST` | `/api/exams/{exam}/speaking/results` | save a speaking self-assessment |
| `POST` | `/api/analyse-speech` | grammar findings on a transcript |
| `GET` | `/api/exams/{exam}/visuals/random` | a Task 1 visual (`?not=` skips one) |

## Scope

Deliberately absent: auth, a mobile build, deployment, a public instance.

Worth adding, in order:

1. More Listening and Reading tests (one full test each today) — a JSON file each.
2. Recorded audio for Listening, replacing synthesis per section.
3. An LLM review pass for Writing argument quality and Speaking transcripts,
   behind a flag.
4. A second exam: IELTS General Training first (same Listening and Speaking,
   different Reading and Writing Task 1), then TOEFL iBT.
5. Handwriting mode — the paper exam is handwritten, and typing speed hides how
   slow that is.
