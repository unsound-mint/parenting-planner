# Agent guide

Read this before any work in this repo. It is loaded in every session, so keep it short.

## Context

Hackathon project for Business Cup 2.0 (Zimran). Deadline 12:00, Nov 15 2026. Rules and scoring: `docs/requirements.md`. What we build and what we do not: `docs/product.md`. Evidence and guideline sources: `docs/research.md`. The demo script in `docs/demo-script.md` is the acceptance test for the MVP.

Before starting an issue, read `docs/product.md`. If the issue conflicts with it, say so instead of building it.

## Roles and ownership

| Person | Role | Owns |
| --- | --- | --- |
| Denis | frontend | `web/` |
| Sofia | backend | `api/` (except `openapi.yaml`), `deploy/` |
| Dayana | product | `docs/product.md`, `docs/demo-script.md`, rule wording in `api/internal/rules/`, GitHub issues |
| Denis | contract | `api/openapi.yaml`, generated code and 501 stubs (the [API] issues); Sofia is notified, not a blocker |

Touching another owner's area is fine for small changes; mention it in the PR so they see it.

## Rules that judges check

- The live site must work with no sign-up or login. Visitors pick a demo family and get their own seeded copy (httpOnly cookie `pp_session`). Do not add auth.
- Core value must be real: plans, rule results, check-ins, diary sharing and bookings are computed from database state, never hardcoded UI.
- Health guidance: every rule carries a source and a checked date, shown on the public `/sources` page, never on cards; the AI never diagnoses; crisis and urgent-symptom paths are fixed screens, never generated text. Diaries are private to their author unless shared per entry.
- The repo is public. Never commit secrets, `.env*`, `private/` or real personal data. Demo data is synthetic.

## Code conventions

Architecture and commands: `docs/architecture.md`. Before changing `api/`, read `api/AGENTS.md`: it fixes naming, errors, access, audit and tests, and lists the files to copy. Before building or restyling a screen in `web/`, read `docs/design.md` (direction, tokens, motion, libraries). The essentials:

- `api/openapi.yaml` is the only contract between web and api. To add or change an endpoint, edit it first, run `make gen`, then implement both sides. Never edit `*.gen.go` or `*.gen.ts`; CI fails if generated code is stale.
- The web app never touches the database and never hand-writes API types; it uses the generated client (`web/src/lib/api/`).
- While an endpoint still returns 501, design against typed preview mocks in `web/src/lib/mock/fixtures/` (one file per feature, registered in `web/src/lib/mock/index.ts`). They apply only to 501 answers, are on in development and off in production unless `NEXT_PUBLIC_PREVIEW_MOCKS=1`. Never put demo data in components.
- Every family-scoped query filters by the session's family id. Reads of sensitive records (labs, diary, mood, session notes) go through the visibility rules in `api/internal/access`; the SQL filter must mirror the Go function and say so in a comment.
- Schema changes are new goose migrations in `api/internal/store/migrations/`; never edit an applied one. Migrations run on API start.
- Health logic lives in `api/internal/rules` as pure functions with tests. Each rule cites a source you actually opened and its checked date.
- Next.js has Cache Components on: anything that calls the API renders inside `<Suspense>`; never `"use cache"` per-family data.
- Before a PR: `make check`.

## Heavy work runs on fedora.local

Builds, tests, dev servers and screenshots (`make check`, `go test`, `tsc`, `eslint`, `pnpm build`, `next dev`, Playwright) go through `scripts/pp-remote <worktree> <command>` first. Only when fedora.local is busy, switched off or unreachable do they run on the laptop, at the lowest priority (`nice -n 19 ionice -c3`), one heavy run at a time. The script copies the worktree to `~/pp-runner/<name>/` on fedora.local and runs the command there inside the capped cgroup the happyend repo installs (`infra/fedora-local/`, `scripts/fedora-host-setup --check`). It refuses to run if the cap is missing, and nothing may bypass it (no second ssh key, no `systemd-run` outside `happyend-heavy.slice`). `scripts/pp-remote --check` tests the host; `PP_REMOTE_FORWARD="3000 8091"` forwards dev-server ports for screenshots. The host needs Go, Node and pnpm under `~/pp-runner/bin` or `~/.local/bin`; as of 2026-12-18 they are not installed there. CI also runs on fedora.local (self-hosted runners, label `laptop`).

## Git workflow

- `main` deploys to production on every push. Keep it working.
- One issue, one short-lived branch (`<issue-number>-short-name`), one PR that says `Closes #N`. Merge as soon as CI is green; review is optional during the hackathon except for schema or deploy changes.
- Small PRs merged often beat a big one at 3 am.
- `gh pr merge --auto` merges at once: `main` has no required status checks, so it does not wait for CI. Wait with `gh pr checks N --watch` (or verify locally) before merging. A deploy that fails with "Connection reset by peer" on ssh from the self-hosted runner is a flake: a later deploy run carries all commits, so rerun it instead of debugging.
- Contract changes: only [API] PRs touch `api/openapi.yaml`, generated code and 501 stubs. Open the PR as soon as the contract changes (CODEOWNERS notifies Sofia) and merge it when CI is green, before the [BE] and [FE] work that builds on it.
- Before starting an issue, check `gh pr list` and `git ls-remote --heads origin` for the other person's work on it.
- No AI attribution in commits, PRs or code comments.
