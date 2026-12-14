# AGENTS.md — English Foundation App

> Single source of truth for humans and AI agents working on this project.
> Record every architecture decision, stack change, and progress update here.

## 1. Overview

- **Goal:** A web app for learning foundational English, aimed at absolute beginners (phase 1, before TOEIC prep).
- **Users:** Personal use (project owner). Google sign-in is included so the app can grow later.
- **Secondary goal:** Learn to build a full-stack web app the right way.
- **Platforms:** Web first (mobile-first, PWA); native mobile app (React Native) later.
- **Content:** Generated with AI or taken from openly licensed sources. Do NOT use copyrighted material (ETS, Hackers, etc.).

## 2. Features (phase 1)

### Module 1 — Vocabulary (flashcards)
- Word list: NGSL (CC BY-SA), learned in frequency-rank order.
- Each word: Vietnamese meaning, IPA (from Wiktionary), example sentence (AI-generated), pronunciation playback.
- Spaced repetition with FSRS. Default: 20 new words per day (`vocab.NewPerDay`; the day starts at midnight in the user's timezone), and new words stop while 20 cards are still unreviewed (state New), so skipped days don't pile up.

### Module 2 — Grammar
- Topics: parts of speech, tenses, passive voice, relative clauses, comparisons, etc.
- Each topic: short lesson (Markdown), examples, multiple-choice / fill-in-the-blank exercises.
- Every question includes an explanation of the answer (in Vietnamese).
- Graded on the server; answers and explanations are only sent after the user submits. Multiple choice: the exact option. Fill in the blank: trimmed, case-insensitive, `’` = `'`, plus alternatives listed in the content.
- Accuracy per topic: only the user's latest answer to each published question counts. Accuracy = questions whose latest answer is correct / questions answered at least once (a wrong answer fixed on a retry counts as right).
- UI: topic list with accuracy → lesson (Markdown, in Lora) → quiz, one question at a time (multiple-choice options shuffled on every run; fill = text input) → after each answer: correct/wrong, the correct answer, the explanation → summary.

### Module 3 — Dictation
- AI-generated sentences in 3 levels of increasing difficulty, read aloud via the Web Speech API (en-US).
- Replay as many times as needed; speed 0.75× or 1×.
- The user types what they hear; graded on the server. Letter case and punctuation are ignored: words are split at anything that is not a letter, digit or apostrophe (a hyphen separates words), `’ ‘ ʼ` = `'`, and quotes at a word's edges are dropped. Apostrophes inside a word count (`its` ≠ `it's`). Content writes numbers as words (seed rejects digits: speech reads `3` as "three").
- Next sentence: one the user has never typed correctly, from the chosen level or else the lowest level with one left; untried sentences first, then the one tried longest ago (a wrong answer comes back after the others).
- After submitting: correct/wrong, the sentence, and a word-level diff (jsdiff, same word rule as the server): wrong words struck in `error` with the right word in `success`, missing words in `success` in a dashed box, extra words struck in `error`.

### Shared
- Progress and mistakes are stored on the server (synced across web and mobile).
- "Report this question" button for AI content that may be wrong.
- Stats: words learned, accuracy per grammar topic.

### Later
- Dedicated IPA / pronunciation practice.
- Natural-sounding TTS (Google / Azure).
- Phase 2: TOEIC practice by Part.
- Native mobile app.
- Job queue (River, backed by Postgres): add only if the web app must generate content at runtime (e.g. a "generate more exercises" button, personalized lessons).
- Redis: add only for shared rate limiting across multiple servers, real-time leaderboards, or pub/sub. An in-memory cache in Go is enough for now.

## 3. Guiding principles

- **Always use the latest stable versions.** Before installing or writing code against a library, check its latest stable release and current API; never use deprecated APIs.
- **Simple first.** Do not add infrastructure (cache, queue, new services) without a real need.

## 4. UI and design

- **Style:** Inspired by Claude. Minimal, warm, lots of whitespace, comfortable to read. Cream background instead of pure white, thin borders, almost no shadows (dialogs/dropdowns only). Soft corners (`rounded-xl`). Subtle, short motion (150–200 ms). No gradients, nothing flashy.
- **Do not** use Claude/Anthropic logos, names, or marks; borrow only the color and layout feel.
- **Palette:** Core colors come from Anthropic's public brand palette (`#141413`, `#FAF9F5`, `#B0AEA5`, `#E8E6DC`, `#D97757`, `#6A9BCC`, `#788C5D`). The remaining values are tuned to match and may be adjusted once seen in the real UI.
- **Contrast:** `primary` is a darker clay than the brand `#D97757` (white on `#D97757` is only 3.1:1). White text on `#B85636` is 4.75:1, which passes WCAG AA for normal text, and so does hover `#9E4A30` (6.0:1). Use `primary` for fills (buttons, progress, selected state); not as a text color in dark mode (3.2:1 on `#262624`).
- `success` (light) is a darker olive than the brand `#788C5D` (3.5:1 on `background`, fails AA for "Correct"): `#5E7046` is 5.1:1 on `background`, 5.4:1 on `surface`, 4.7:1 on `muted`. Dark `#9BB07F` is ≥ 5.6:1 on every dark background. `error` passes AA on `background` and `surface` (4.6 / 4.8:1 light, 5.2 / 4.5:1 dark) but not on light `muted` (4.2:1) or on tinted fills, so colored text never sits on `bg-error/…` or `bg-success/…`.

| Token | Light | Dark | Used for |
|---|---|---|---|
| `background` | `#FAF9F5` | `#262624` | Page background |
| `surface` | `#FFFFFF` | `#30302E` | Cards, panels, inputs |
| `muted` | `#F0EEE6` | `#1F1E1D` | Sidebar, secondary backgrounds, subtle hover |
| `text` | `#141413` | `#FAF9F5` | Primary text |
| `text-muted` | `#73726C` | `#B0AEA5` | Secondary text |
| `border` | `#E8E6DC` | `#3E3E38` | Borders, dividers |
| `primary` | `#B85636` | `#B85636` | Primary buttons, progress, selected state |
| `primary-hover` | `#9E4A30` | `#9E4A30` | Primary hover/active |
| `info` | `#6A9BCC` | `#6A9BCC` | Links, hints, info |
| `success` | `#5E7046` | `#9BB07F` | Correct answer |
| `error` | `#BF4D43` | `#E07A70` | Wrong answer |

- Use the clay orange (`primary`) sparingly: primary buttons, progress bars, accents. Most of the UI is cream plus dark text.
- Define colors as CSS variables in the Tailwind v4 / shadcn theme, with light and dark mode. Never hard-code hex values in components.
- Implemented in `apps/web/src/index.css`. Tailwind classes use the token names (`bg-surface`, `text-error`, `hover:bg-primary-hover`, ...) except two, renamed to shadcn's convention: `text` → `foreground` and `text-muted` → `muted-foreground`. shadcn's other names (`card`, `secondary`, `accent`, `destructive`, `input`, `ring`) are aliases of these tokens. Dark mode follows the OS (`prefers-color-scheme`); there is no toggle yet.
- **Fonts:** sans-serif (Inter) for UI; serif (Lora) for long-form reading content (lessons, example sentences, passages), similar to how Claude renders responses. Verify both fonts include full Vietnamese glyph coverage when installing.
  - Self-hosted via `@fontsource-variable/inter` and `@fontsource-variable/lora` (no Google Fonts request). Checked with fontTools: Inter covers every Vietnamese letter, `₫` and IPA; Lora covers every Vietnamese letter but not `₫` and not most IPA symbols (`ɪ ʃ ʊ ː ˈ`, ...). **Always render IPA in `font-sans`.**

## 5. Tech stack

| Layer | Technology | Notes |
|---|---|---|
| Repo | Monorepo, pnpm workspaces | Go backend lives in the same repo |
| Backend | Go 1.27, `net/http` (ServeMux) | No Gin (learn the fundamentals first) |
| Logging | `log/slog` | JSON logs |
| API contract | OpenAPI 3 (`api/openapi.yaml`) | Source of truth for the API |
| Go codegen | `oapi-codegen` (std net/http, strict server) | Generates types + server interface |
| Request validation | `kin-openapi` middleware | Rejects requests that violate the schema before handlers |
| Config | Environment variables → struct | Fail fast if a required variable is missing |
| Hot reload | `air` | Development only |
| Database | PostgreSQL 19 (`postgres:19-alpine`) | JSONB where flexibility is needed |
| DB driver | `pgx/v5` | |
| Queries | `sqlc` | Write real SQL, generate Go code |
| Migrations | `goose` | |
| Auth | Google OAuth 2.0 / OIDC | `golang.org/x/oauth2` + `coreos/go-oidc` |
| Spaced repetition | FSRS-6 (`open-spaced-repetition/go-fsrs/v4`) | Runs on the backend; default parameters (90% retention, learning steps 1m/10m, relearning 10m, no fuzz) |
| Web frontend | React 19 + TypeScript 6.0 + Vite 8 | SPA, React Compiler enabled (Babel: `@rolldown/plugin-babel` + `reactCompilerPreset`) |
| Styling | Tailwind CSS v4 | Mobile-first, CSS-based config |
| UI components | shadcn/ui | Components copied into the codebase, built on Tailwind |
| Routing | TanStack Router | Type-safe, file-based routing via Vite plugin |
| Data fetching | TanStack Query | |
| Validation | Zod | Forms + router search params |
| API client | `openapi-typescript` + `openapi-fetch` | In `packages/api-client` |
| Dictation diff | `diff` (jsdiff) 9 | `diffArrays` over words, with the server's word rule as comparator |
| TTS | Web Speech API | Free, built into the browser |
| PWA | `vite-plugin-pwa` | |
| Mobile (later) | React Native (Expo) | Shares `packages/api-client` |
| Content generation | Go CLI `cmd/gencontent` calling the Claude API | Run manually on a local machine, writes JSON to `content/` |
| Content loading | Go CLI `cmd/seed` | Upserts JSON into the DB, idempotent |
| Local dev | Docker Compose | Postgres (+ backend) |
| Testing | `go test` + `testcontainers-go` (real Postgres), Vitest (jsdom + Testing Library) | Playwright: screenshots with the API mocked for now; real E2E later |
| Lint/format | `gofmt`, `golangci-lint` v2, ESLint, Prettier | ESLint: typescript-eslint, react-hooks (incl. React Compiler rules), react-refresh, TanStack Query/Router plugins. Prettier: Tailwind class sorting |
| Deploy | Web: Vercel / Cloudflare Pages · API: Fly.io / Render / Railway · DB: Neon / Supabase | Check free-tier terms at deploy time |

## 6. Repository layout

```
english-app/
├── AGENTS.md
├── api/openapi.yaml           # API contract
├── backend/
│   ├── cmd/
│   │   ├── api/main.go        # HTTP server
│   │   ├── gencontent/        # CLI: generate content with the Claude API
│   │   └── seed/              # CLI: load content/ into the DB
│   ├── internal/
│   │   ├── api/               # oapi-codegen output from api/openapi.yaml (do not edit api.gen.go)
│   │   ├── auth/              # OIDC, sessions, tokens, middleware
│   │   ├── vocab/             # flashcards + FSRS
│   │   ├── grammar/
│   │   ├── dictation/
│   │   ├── httpx/             # JSON/error helpers, shared middleware
│   │   ├── config/            # env vars → Config struct
│   │   ├── server/            # routes + middleware chain, /health
│   │   └── db/                # sqlc-generated code (do not edit by hand)
│   ├── db/migrations/         # goose
│   ├── db/queries/            # .sql files for sqlc
│   ├── oapi-codegen.yaml
│   └── sqlc.yaml
├── apps/
│   ├── web/                   # Vite + React (see "Web app layout" below)
│   └── mobile/                # (later) Expo
├── packages/
│   └── api-client/            # openapi-fetch client; src/schema.gen.ts generated by openapi-typescript (do not edit)
├── content/                   # content JSON (committed to git, reviewed via diffs)
├── docker-compose.yml
└── pnpm-workspace.yaml
```

Rule: organize by **feature** (vocab, grammar, ...), not by layer (handlers, models, ...).

Web app layout (`apps/web/src`):

```
main.tsx                 # QueryClient + router; on any 401, go to /sign-in
index.css                # Tailwind v4 theme: §4 tokens, fonts, dark mode, .markdown styles
routes/                  # TanStack Router file routes (routeTree.gen.ts is generated, do not edit)
│   ├── __root.tsx       # page shell (mobile-first column, max-w-md)
│   ├── index.tsx        # / → /vocab
│   ├── sign-in.tsx      # "Sign in with Google" → /api/v1/auth/google/login
│   ├── _authed.tsx      # layout: loads /me, redirects to /sign-in on 401; bottom tab bar
│   ├── _authed/vocab.tsx
│   ├── _authed/dictation.tsx
│   ├── _authed/account.tsx         # user + Sign out
│   ├── _authed/grammar/index.tsx   # topic list
│   └── _authed/grammar/$slug.tsx   # lesson + quiz
features/<feature>/      # screens, components, queries (queryOptions) + their tests
│   ├── auth/queries.ts
│   ├── account/         # AccountPage (who is signed in, Sign out)
│   ├── vocab/           # StudySession (queue, reviews, refill), Flashcard, queries
│   ├── grammar/         # TopicList, TopicPage (lesson → quiz), Quiz (questions, feedback, summary), queries
│   └── dictation/       # DictationSession (levels, play/speed, answer, feedback), DiffView + diff.ts (word diff), queries
components/              # TabBar (Vocabulary / Grammar / Dictation / Account), Markdown (react-markdown + GFM)
components/ui/           # shadcn/ui components, copied in and restyled to §4
lib/                     # api.ts (client instance, HttpError), speech.ts (Web Speech API, en-US, rate), utils.ts (cn)
test/                    # Vitest setup (fetch stub), fixtures, renderApp (whole app on a memory history)
```

Route files stay thin: they wire a URL to a feature component. Server state lives in TanStack Query (no global store); `queryOptions` sit next to the feature that owns them. The web app calls the API at its own origin (`/api/...`): Vite's dev server proxies `/api` to the Go API (`API_URL`, default `http://localhost:8080`), and the web host does the same in production (§7.5).

## 7. Architecture decisions

1. **SPA + separate API.** No Next.js/Astro: the backend is Go, and a clean split makes the client–server boundary explicit.
2. **API-first.** Change `api/openapi.yaml` first, then regenerate code for both Go and TypeScript. Never hand-write API types.
3. **Business logic lives on the backend.** Grading, FSRS scheduling, and progress are all server-side. Clients only render.
4. **SQL, not NoSQL.** The data is clearly relational.
5. **Two auth modes, one middleware:**
   - Web: Authorization Code flow; the backend creates a session stored in an `HttpOnly; Secure; SameSite=Lax` cookie.
   - Mobile (later): the app sends a Google ID token → backend verifies it → returns its own access + refresh tokens.
   - The middleware accepts both the session cookie and `Authorization: Bearer`.
   - Never store tokens in localStorage.
   - **Production: the web app and the API must be same-site.** The session cookie is `SameSite=Lax`, so the browser does not send it on `fetch` calls from a different site (e.g. `my-app.vercel.app` → `my-api.fly.dev`). Serve the API under the web host instead: proxy `/api/*` from the web host to the API (Vercel/Cloudflare rewrite), or use subdomains of one registrable domain (`app.example.com` + `api.example.com`). Proxying is preferred: same origin, so no CORS either. Then `APP_URL` and `GOOGLE_REDIRECT_URL` both use the web host.
6. **Content is generated offline, never inside the web app.** Run `gencontent` locally → JSON in `content/` → review/edit via git → `seed` upserts into the DB. The Claude API key never reaches the server. No queue needed.
7. **Content can be reported.** Learner clicks "report" → admin page lists reports → fix the JSON → rerun `seed`.

## 8. Database (draft)

- `users` — id, google_sub (unique), email, name, avatar_url, timezone (IANA, default `Asia/Ho_Chi_Minh`), created_at
- `sessions` — id, user_id, token_hash, expires_at, created_at
- `words` — id, lemma (unique, seed key), pos, ipa, meaning_vi, example_en, example_vi, ngsl_rank (unique), status (`published` / `hidden`)
- `cards` — id, user_id, word_id, due, stability, difficulty, scheduled_days, reps, lapses, state, remaining_steps, last_review, created_at (unique on user_id + word_id; mirrors go-fsrs v4 `Card`, which has no elapsed_days). A card is created when its word is first shown.
- `review_logs` — id, card_id, rating, state, reviewed_at
- `grammar_topics` — id, slug (unique, seed key), title, lesson_md, sort_order, status
- `questions` — id, key (unique, seed key, e.g. `present-simple-03`), topic_id, sort_order, kind (`mcq` / `fill`), prompt, options (JSONB array of strings, `[]` for fill), answer, alternatives (text[], fill only), explanation, status
- `dictation_items` — id, key (unique, seed key, e.g. `dictation-2-03`), text, level (1–3), sort_order (within the level), status
- `attempts` — id, user_id, item_type (`grammar_question` / `dictation_item`), item_id (no FK: depends on item_type), user_answer, is_correct, created_at
- `reports` — id, user_id, item_type, item_id, note, resolved, created_at

## 9. Conventions

- **API:** REST, `/api/v1` prefix, JSON, errors shaped as `{ "error": { "code": "...", "message": "..." } }`.
- **Every Go server must have:** graceful shutdown (handle SIGINT/SIGTERM), timeouts (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`), `context` propagated end to end, and middleware for panic recovery, request IDs, and logging.
- **Go errors:** wrap with `fmt.Errorf("...: %w", err)`; translate to HTTP errors only in the handler layer.
- **DB tests:** integration tests run against a real Postgres via testcontainers; do not mock the database.
- **Config:** environment variables (`DATABASE_URL`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL`, `APP_URL`, ...). Provide `.env.example`; never commit `.env`.
- **Generated code** (`internal/db`, OpenAPI output) is never edited by hand; change the source and rerun the generator.
- **Commits:** Conventional Commits (`feat:`, `fix:`, `chore:`, ...).
- **Language:** code, identifiers, docs, and commit messages in English.
- **Agent behavior:** follow the `karpathy-guidelines` skill (`.claude/skills/karpathy-guidelines/SKILL.md`) for all code changes — think before coding, simplicity first, surgical changes, goal-driven execution with verifiable success criteria.

## 10. Roadmap

- [x] **Step 1 — Foundation:** net/http server, `/health`, JSON helpers, logging middleware; Postgres in Docker; goose + sqlc; monorepo skeleton.
- [x] **Step 2 — Google sign-in:** OIDC, session cookie, `/api/v1/me`, auth-required middleware.
- [x] **Step 3a — Vocabulary backend:** words/cards/review_logs, `GET /api/v1/vocab/due`, `POST /api/v1/vocab/cards/{id}/review` (FSRS), sample words + minimal `cmd/seed` (vocab only).
- [x] **Step 3b — Flashcard UI.**
- [x] **Step 4a — Grammar backend:** topics, lessons, questions, attempts; list/topic/answer APIs; 3 sample topics.
- [x] **Step 4b — Grammar UI.**
- [x] **Step 5 — Dictation:** Web Speech API + jsdiff; persist results.
- [ ] **Step 6 — Content:** `gencontent` CLI (Claude API → JSON), `seed` CLI (JSON → DB, upsert), admin page for reports.
- [ ] **Step 7 — Deploy + PWA.**

## 11. Common commands

Prerequisites: Go 1.27+, Docker, pnpm. Install golangci-lint v2 as a binary
(see golangci-lint.run/docs/welcome/install), not via `go tool`; it must be built
with Go ≥ 1.27 (v2.16.0+), or it refuses to load this module.
`goose`, `sqlc` and `oapi-codegen` are pinned as Go tool dependencies in `backend/go.mod`; run them with `go tool`.

```sh
# One-time setup
cp .env.example .env

# Start Postgres
docker compose up -d --wait

# Load .env into the current shell (needed by goose and the API)
set -a && . ./.env && set +a

cd backend

# Migrations
go tool goose -dir db/migrations postgres "$DATABASE_URL" up
go tool goose -dir db/migrations postgres "$DATABASE_URL" status
go tool goose -dir db/migrations create <name> sql   # new migration

# Regenerate internal/db after changing db/migrations or db/queries
go tool sqlc generate

# Regenerate internal/api after changing api/openapi.yaml
go generate ./internal/api

# Load content/ (vocab + grammar) into the DB; safe to rerun
go run ./cmd/seed

# Run the API (http://localhost:8080/health)
# Needs GOOGLE_* and APP_URL in .env; sign in at http://localhost:8080/api/v1/auth/google/login
go run ./cmd/api

# Tests (Docker must be running: testcontainers starts a real Postgres)
go test ./...

# Lint / format
golangci-lint run ./...
golangci-lint fmt ./...
```

Web (from the repo root; Node ≥ 22.12):

```sh
pnpm install

# Regenerate packages/api-client/src/schema.gen.ts after changing api/openapi.yaml
pnpm --filter @english-app/api-client generate

# Dev server on http://localhost:5173 (proxies /api to the API on :8080)
pnpm --filter web dev

pnpm --filter web test          # Vitest
pnpm --filter web typecheck     # tsc -b
pnpm --filter web lint          # ESLint
pnpm --filter web format        # Prettier
pnpm --filter web build

# Screenshots at 390×844, light + dark, API mocked → apps/web/screenshots/ (git-ignored;
# PNGs are never committed to main: push them to the `screenshots` branch and link them in the PR)
pnpm --filter web exec playwright install chromium   # once
pnpm --filter web screenshots
```

## 12. Changelog

- 2026-12-14 — Initial stack and architecture decided.
- 2026-12-14 — Frontend: React Router → TanStack Router; Vite 8, React 19 + Compiler, Tailwind v4; added shadcn/ui and Zod. Kept pnpm (not Bun).
- 2026-12-14 — Backend: Go 1.26; added kin-openapi validation, testcontainers-go, air, golangci-lint v2; added server conventions (graceful shutdown, timeouts, middleware, error handling).
- 2026-12-14 — Content generated offline via CLIs (`gencontent`, `seed`); removed `scripts/`; no queue/Redis yet (moved to "Later"). Added the "latest stable versions" principle.
- 2026-12-14 — UI style: Claude-inspired (cream background, clay orange primary, sans UI + serif reading content), replacing the earlier AWS Console palette.
- 2026-12-14 — AGENTS.md translated to English.
- 2026-12-14 — Added `CLAUDE.md` (imports AGENTS.md) and the `karpathy-guidelines` skill (MIT, from multica-ai/andrej-karpathy-skills); all code changes must follow it.
- 2026-12-14 — Step 1 done: monorepo skeleton, Go API (`/health`, `httpx` helpers + request ID / recover / logging middleware, env config, graceful shutdown, timeouts), Docker Compose Postgres, goose migration for `users`, sqlc (`GetUserByGoogleSub`), testcontainers integration test, golangci-lint v2 config. Bumped Go 1.26 → 1.27 and Postgres → 19 (latest stable). Router + health check live in `internal/server`, config in `internal/config`. `api/openapi.yaml` and oapi-codegen deferred to Step 2 (first `/api/v1` route).
- 2026-12-13 — Step 2 done: Google sign-in. `api/openapi.yaml` (login, callback, logout, `/me`) → oapi-codegen v2.9.0 strict server in `internal/api` (embedded spec); kin-openapi v0.154.0 request validation via `oapi-codegen/nethttp-middleware`, errors mapped to the standard error shape. OIDC Authorization Code flow with state + nonce + PKCE (S256) via `coreos/go-oidc/v3` v3.22.0 + `golang.org/x/oauth2` v0.38.0; state/nonce/verifier live in a short-lived `oauth_flow` cookie scoped to the callback path. `sessions` table stores only the SHA-256 of a random session token; cookie is `HttpOnly; Secure; SameSite=Lax`, 30-day expiry; logout deletes the row. Users upserted by `google_sub`. `RequireAuth` (cookie today, Bearer when mobile arrives) is applied to every operation that declares `security` in the spec. Integration tests use a fake OIDC provider (no Google calls) + real Postgres. Dropped `SESSION_SECRET` (nothing to sign: tokens are random and stored hashed); added `GOOGLE_REDIRECT_URL`.
- 2026-12-13 — Step 3a done: vocabulary backend. Migration `00003_create_vocab` (`words`, `cards`, `review_logs`); `cards` follows go-fsrs v4.1.0 (FSRS-6): `remaining_steps` replaces `elapsed_days`. `GET /api/v1/vocab/due` first creates New cards for unseen words in NGSL order until the user has `NewPerDay` (20) cards created that UTC day, then returns due cards (max 200). `POST /api/v1/vocab/cards/{id}/review` (rating 1–4, validated by the spec) locks the card row, runs `fsrs.Next`, saves it and writes a review log; another user's card is a 404. `content/vocab/sample.json` holds 30 sample words (snake_case fields, see `vocab.SeedWord`); `cmd/seed` upserts every `content/vocab/*.json` by lemma (`ngsl_rank` unique is deferrable, so ranks can be swapped in one run). The handler takes a `now func() time.Time` so tests drive FSRS with a fake clock. oapi-codegen: `always-prefix-enum-values`. sqlc: nullable `timestamptz` → `*time.Time`. Documented the same-site requirement for web + API in production.
- 2026-12-13 — Step 3a follow-up: migration `00004_add_users_timezone` adds `users.timezone` (text, default `Asia/Ho_Chi_Minh`; no API sets it yet). `IntroduceNewCards` now computes "today" in SQL as `date_trunc('day', now, users.timezone)` (no `day_start` param), and introduces new cards only while the user has fewer than `NewPerDay` cards created today **and** fewer than `NewPerDay` cards still in state New, so a skipped day does not stack another 20 unreviewed cards. Tests: day boundary at local midnight (17:00 UTC), skipped day.
- 2026-12-14 — Step 3b done: flashcard web UI. `apps/web`: Vite 8.4 + React 19.3 (React Compiler via `@rolldown/plugin-babel` + `reactCompilerPreset`; the Rust compiler in plugin-react is still experimental), TanStack Router 1.171 (file routes, auto code splitting) + Query 5.108, Tailwind 4.3, shadcn/ui (button, progress, card copied from the registry and restyled to §4), Zod 4 (installed, not used yet; first use comes with grammar/dictation forms). **TypeScript 6.0, not 7:** 7.0 is the latest release, but typescript-eslint supports `<6.1` and openapi-typescript declares `^5` (it works with 6; allowed with a pnpm `:peer` override in `pnpm-workspace.yaml`). `packages/api-client`: openapi-typescript 7.13 + openapi-fetch 0.17, consumed as TS source (no build step). Screens: sign-in, and the study session. The session shows due cards one by one (tap to reveal meaning + examples in Lora, speak with the Web Speech API, rate Again/Hard/Good/Easy). Answers are posted in the background, and the card is hidden while its review is pending. When the queue empties, `/vocab/due` is refetched, so Learning cards come back. If none is due yet but one will be within an hour, the page waits and refetches on time. The Vite dev proxy sends `/api` to the API, and `.env.example`'s `GOOGLE_REDIRECT_URL` now goes through it (`:5173`), so the dev sign-in flow is same-origin like production. Vitest component tests; Playwright screenshots with the API mocked. No backend code changes.
- 2026-12-14 — Step 4a done: grammar backend. Migration `00005_create_grammar` (`grammar_topics`, `questions`, `attempts`); §8 extended with `questions.key` (stable seed key, so editing or reordering content keeps attempts attached), `questions.sort_order` and `questions.alternatives`. `content/grammar/<slug>.json`, one topic per file (Markdown lesson + questions, snake_case, see `grammar.SeedTopic`): parts of speech, present simple, past simple, 8 questions each (mcq + fill, Vietnamese explanations). `cmd/seed` now also upserts topics by slug and questions by key; it does not delete questions removed from a file (set `status = 'hidden'` for now). Endpoints: `GET /api/v1/grammar/topics` (with the user's question/attempt/correct counts and accuracy, null before the first attempt), `GET /api/v1/grammar/topics/{slug}` (lesson + questions; the query selects no answer columns), `POST /api/v1/grammar/questions/{id}/answer` (`answer` ≤ 200 chars; an mcq answer that is not one of the options is a 400; saves an attempt, returns `correct`, `correctAnswer`, `explanation`). Fill grading also treats `’` as `'` (phone keyboards type it). sqlc maps `questions.options` (jsonb) to `[]string`. Regenerated `packages/api-client/src/schema.gen.ts`. All Go dependencies were already at their latest stable versions; golangci-lint v2.16.0 built with Go 1.27.0.
- 2026-12-14 — Step 4b done: grammar web UI. Bottom tab bar on signed-in pages (Vocabulary / Grammar / Sign out → `POST /api/v1/auth/logout`, clear the query cache, go to `/sign-in`). `/grammar` lists topics with accuracy; `/grammar/$slug` renders the lesson Markdown in Lora (`react-markdown` 10.1 + `remark-gfm` 4.0, raw HTML not rendered; styles in `index.css` `.markdown`), then a quiz: one question at a time, mcq options shuffled on every run (Fisher–Yates, `lib/utils.ts`), fill via a text input (Enter submits); after Check it shows correct/wrong, the correct answer and the Markdown explanation; a summary at the end (Try again reshuffles). Accuracy now counts only the latest answer per question: API field `attemptCount` → `answeredCount` (questions answered at least once), `correctCount` = questions whose latest answer is correct (SQL `DISTINCT ON`). `primary` darkened to `#B85636` / hover `#9E4A30` so white button text passes WCAG AA (§4). Fixed the stale "UTC day" wording of `/vocab/due` in `api/openapi.yaml`. Screenshot PNGs removed from main and git-ignored (they live on the `screenshots` branch). Vitest: quiz flow, shuffle, error, 404, topic list, tab bar, sign-out. All other dependencies were already at their latest stable versions.
- 2026-12-14 — Step 5 done: dictation, backend + web. Migration `00006_create_dictation` (`dictation_items`; §8 extended with `key` and `sort_order`, like questions) and `attempts.item_type` now allows `dictation_item`. `content/dictation/sample.json`: 20 original sentences, levels 1–3 (7/7/6); `cmd/seed` upserts them by key (`dictation.SeedItem`; rejects digits, unknown fields, levels outside 1–3). `GET /api/v1/dictation/next?level=` (optional, 1–3) returns the next sentence never typed correctly (rules in §2; `item` null when none left) plus per-level `itemCount` / `correctCount`; the text is sent because the browser speaks it, and the UI never shows it before answering. `POST /api/v1/dictation/items/{id}/answer` (`answer` ≤ 500 chars) grades word by word (`dictation.Words`, §2), saves an attempt and returns `correct` + the sentence. Web: Dictation tab (level picker with progress, play with replay, 0.75×/1× speed, textarea where Enter checks, feedback with the sentence and a jsdiff word diff, Next). Sign out moved from the tab bar to a new Account page (tabs: Vocabulary / Grammar / Dictation / Account). `success` (light) darkened `#788C5D` → `#5E7046` so "Correct" text passes WCAG AA (§4). Added `diff` 9.0 (jsdiff, own types) and a shadcn-style `Textarea`; all other Go and npm dependencies were already at their latest stable versions (TypeScript stays on 6.0, see Step 3b). Tests: Go unit tests for `Words` and the seed file, integration tests for grading/normalization, next-sentence order, levels and rejects; Vitest for the diff (logic + view), the dictation flow and the account page.
