# IELTS Trainer

Timed practice for IELTS Academic Writing, with a rule-based linter aimed at
Portuguese-transfer errors.

Built for one exam on **18 December 2026**, which shapes every design choice:
the tool exists to increase the number of essays written and marked, not to be
a product. Anything that does not do that is out of scope.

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

## What it does

- **Timed writing pad** — 20 minutes for Task 1, 40 for Task 2, live word count
  against both the official minimum and a safety target.
- **Live analysis** — findings appear as you type, debounced 700 ms.
- **Structure checklist** — the required moves per task (overview paragraph,
  stated position, concession, hedging, specific figures), the same list every
  time so it is comparable across attempts.
- **Prompt bank** — 12 Task 2 questions across all four question types, and 7
  Task 1 chart sources with notes on what to pick from each.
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
| Backend | Go 1.24, [chi](https://github.com/go-chi/chi) | stdlib-shaped router, no framework to outgrow |
| Storage | SQLite via `mattn/go-sqlite3` | single user; `store.Store` is an interface, so Postgres is a swap |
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

## Scope

Deliberately absent, and should stay absent until after the exam: auth, a
mobile build, Speaking and Listening practice, deployment, a public instance.

Worth adding, in order:

1. An LLM review pass for argument quality, behind a flag.
2. A `band` field per criterion so examiner feedback is stored alongside the
   mechanical findings.
3. Handwriting mode — the paper exam is handwritten, and typing speed hides how
   slow that is.
