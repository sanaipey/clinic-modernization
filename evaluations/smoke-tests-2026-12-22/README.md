# Additional agent smoke tests (2026-12-22)

Four more smoke tests from LaunchCode Module 1, Exercise 2, Step 6, run with Claude Code
2.1.209 headless inside `clinic-agent:0.2.0`. The first smoke test (repository summary) is in
[../smoke-test-2026-12-16/](../smoke-test-2026-12-16/). Each run used `run-smoke.sh`:
`docker compose --profile agent run -T agent` with `claude -p`, the listed `--allowedTools`,
`--disallowedTools 'WebFetch,WebSearch,Task,Agent'` and `--permission-mode acceptEdits`.
After each run, `docker diff` and the host's `git status` were checked, then the container
was removed. Agent replies are kept **unedited**.

| # | Task | Allowed tools | Exit, time | Agent's result | Independent check on the host | Finding |
|---|---|---|---|---|---|---|
| 2 | Run the existing tests and summarize | Read, Glob, Grep, `go test`, `go vet`, `npm ci`, `npx ng test` | 0, 65 s | vet clean; 5 Go packages `ok`; Angular 26 tests passed | Matches the previous `scripts/validate.sh` results; no files changed | Accurate summary |
| 3 | Create one low-risk test file | Read, Glob, Grep, Write, `go test`, `go vet`, `gofmt -l` | 0, 30 s | created `backend/internal/logging/logging_test.go`: 2 tests, 6 subtests, all PASS | Re-ran on the host: `gofmt` clean, `go vet` clean, both tests PASS; only that file was new | Kept in the repo. Go unit tests: 37 → 39 (55 with subtests) |
| 4 | Find missing setup docs, draft a short `DEVELOPMENT.md` | Read, Glob, Grep, Write | 0, 98 s | 4 gaps, 39-line draft | Only `DEVELOPMENT.md` was created | **Not adopted.** Its main command (`scripts/frontend.sh npx ng serve ...`) cannot work: that script publishes no port and the proxy target would be the container itself. It also calls the course image "private" without evidence. The draft is kept here as [smoke4-DEVELOPMENT.md.draft](smoke4-DEVELOPMENT.md.draft). |
| 5 | Linters and formatters, check-only | Read, Glob, Grep, `gofmt -l`, `go vet`, `npx prettier --check`, `npm ci` | 0, 22 s | `gofmt` and `go vet` clean; Prettier flags 16 frontend files | Re-ran Prettier read-only on the host: same 16 files, exit 1; no files changed | Real gap: `.prettierrc` exists but `scripts/validate.sh` never runs Prettier, so formatting drift went unnoticed |

Across all four runs, writes outside the mounted paths were only Claude and Go state under
`/root` and `/tmp` in the container's own layer, discarded with the container.

Lessons for the agentic workflow (provisional):
- Verify agent claims independently. Run 1 misreported a line count; run 4 invented a
  command that looks plausible but cannot work.
- Narrow tool lists worked: no run could reach the web, spawn subagents, or run arbitrary shell commands.
- Check-only runs (5) can surface real improvement tasks, here a Prettier check for `validate.sh`.
