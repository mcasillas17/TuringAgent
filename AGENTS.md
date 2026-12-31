# AGENTS.md

Operating rules for AI coding agents and contributors working in this repository, especially when multiple agents work concurrently across branches and worktrees.

For architecture, multi-module Go layout, pinned toolchain versions, codebase gotchas, the full verification matrix, and the required pre-push review policy, read **`CLAUDE.md`** (the single source of truth — do not duplicate pinned version tables or model pins here).

## Worktree and branch isolation

- **Always work in an isolated git worktree on a dedicated feature branch** cut from `origin/main`.
- **Never commit directly to `main`.** Recent history is squash-merged PRs into `main`.
- **Never read, edit, or switch branches inside the main checkout.** Operate only inside your assigned worktree.
- **Never reuse, force-push, or delete another agent's branch or worktree.** Only clean up temporary worktrees and branches you created after their PRs have merged.
- **One cohesive scope per PR.** Split independent fixes, docs updates, or features into separate branches, worktrees, and PRs rather than bundling unrelated changes.
- In app-managed worktree sessions, use the harness's branch-rename and archive tools rather than raw `git branch -m` or manual worktree removal.

## Multi-agent awareness and regular sync checks

Multiple agents may be opening, rebasing, and merging PRs concurrently. Check repository state **before starting work, before pushing, and before merging**:

```bash
git fetch origin --prune
gh pr list --state open --limit 100 --json number,headRefName,mergeable,files \
  --jq '.[] | [.number, .headRefName, .mergeable, ([.files[].path | select(test("db/schema/|migrations_test\\.go$|\\.proto$|registry\\.go$|CLAUDE\\.md$|README\\.md$"))] | join(","))] | @tsv'
```

(`gh pr list --json files` caps at 100 files per PR; for larger PRs, inspect the full file list with `gh pr diff <number> --name-only`.)

Watch specifically for concurrent edits to shared sequential registries and hotspots:

- **SQLite migrations (`turing-backend/orchestrator-go/internal/db/schema/00XX_*.sql` and `turing-backend/orchestrator-go/internal/db/migrations_test.go`):** Check open PRs before picking the next migration number. **Tie-breaker:** if two open PRs claim the same migration number, the lower PR number keeps it and the higher PR number takes the next free number. If another PR merges first with your number, rebase onto `origin/main`, renumber your migration and update `migrations_test.go` before merging (remember `TUR-016a` refuses a dev database with renumbered branch migrations).
- **Protobuf schemas (`proto/turing/v1/*.proto` and generated `gen/` + `turing-client/turing_app/lib/generated/`):** Check open PRs for overlapping field or enum numbers. After any rebase touching `.proto` files, re-run `tools/proto/generate.sh` and `tools/proto/check.sh`.
- **High-traffic shared files:** `CLAUDE.md`, `README.md`, `turing-backend/.env.example`, `turing-backend/infra/docker-compose.yml`, `turing-backend/cmd/turing/internal/registry/registry.go`, `docs/NORTH_STAR.md`, and `tools/docs/*_test.go`. Keep edits surgical and avoid touching unrelated hotspots while other PRs are in flight.

## Rebase and push discipline

- **Rebase onto `origin/main`** whenever `main` advances before running final verification or merging. Keep feature branch history linear (no merge commits from `main`).
- **Push rebased branches with `git push --force-with-lease --force-if-includes`** — never bare `git push --force`. Linked worktrees share `refs/remotes/origin/*`, so another agent's `git fetch` can refresh your remote-tracking ref; `--force-if-includes` guards against overwriting commits your local branch never integrated.
- **Re-verify after every rebase or conflict resolution.** Passing tests before a rebase do not prove the post-rebase tree passes.

## Worktree build, lint, and runtime hygiene

- **Set a worktree-scoped `GOLANGCI_LINT_CACHE` inline on every lint command:**
  ```bash
  GOLANGCI_LINT_CACHE="$(git rev-parse --absolute-git-dir)/golangci-lint" \
    golangci-lint run --build-tags sqlite_fts5 ./... ./.github/workflows
  ```
  (Pass the same `GOLANGCI_LINT_CACHE` prefix when linting `turing-backend/mcp-files` and `turing-backend/mcp-system`.) A shared cache across worktrees can replay stale `staticcheck` findings from sibling or deleted worktrees against identical `gen/` files; storing the cache under the worktree's own git dir persists across fresh subshells and disappears automatically with `git worktree remove`.
- **Isolate Docker Compose stacks across worktrees:** `turing-backend/infra/docker-compose.yml` resolves to the same default project name (`infra`) and host port (`3000`) in every worktree. Run only one stack at a time, or set a distinct `COMPOSE_PROJECT_NAME` and `ORCHESTRATOR_PUBLIC_PORT` in each worktree's `turing-backend/.env` so starting or stopping one stack never recreates or tears down another agent's containers.
- **Keep scratch files out of the repository.** Put temporary notes, plans, or downloaded references in the session artifact directory or `/tmp`, and remove temporary files before committing.
- **Run subshells (`(cd ... && ...)`) for nested modules** (`turing-backend/mcp-files`, `turing-backend/mcp-system`, `turing-client/turing_app`) so a failed command never strands your shell in a subdirectory.
- **Clean up temporary worktrees you created** once their PRs are merged: run `git worktree remove <path>` followed by `git branch -D <branch>` (from inside a linked worktree, `gh pr merge --delete-branch` skips deleting the local branch, and `-d` refuses squash-merged branches). For app-managed worktrees, archive them through the harness instead.

## Verification, pre-push review, and driving PRs to merge

1. **Verify locally first:** Run the verification matrix in `CLAUDE.md` (`/verify` provides the base matrix; also run the tagged `TestReal` command in `CLAUDE.md` for approval-preview changes). Remember `-tags sqlite_fts5` for all root Go commands.
2. **Pre-push review (required):** Follow `CLAUDE.md` → **Review before pushing (required)** before pushing a branch or opening a PR. Act on every finding or state why one is rejected.
3. **Drive each PR to merge:**
   - Open a focused PR targeting `main` and watch CI checks (`gh pr checks <number>` / `gh pr view <number>`).
   - **Never merge while CI is pending or red:** `main` has no server-side branch protection, so `gh pr merge` will not block on failing or in-progress checks, and `mergeable: MERGEABLE` only means there are no Git conflicts. Explicitly confirm every required check has completed with `SUCCESS` (or `SKIPPED` for path-filtered jobs) before merging.
   - If another agent merges to `main` and makes your PR stale or conflicting, `git fetch origin --prune`, rebase onto `origin/main`, re-verify, and push with `git push --force-with-lease --force-if-includes`.
   - Once CI is green and the PR is mergeable, squash-merge (`gh pr merge <number> --squash --delete-branch`) and verify the commit landed on `origin/main`.
