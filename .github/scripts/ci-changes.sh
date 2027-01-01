#!/usr/bin/env bash
set -euo pipefail

emit_all_true() {
  cat <<'EOF'
go=true
go_sqlcipher=true
flutter=true
mcp_files=true
mcp_system=true
lint=true
EOF
}

classify_paths() {
  local saw_any=0
  local go=false
  local go_sqlcipher=false
  local flutter=false
  local mcp_files=false
  local mcp_system=false
  local lint=false
  local path

  while IFS= read -r path || [ -n "$path" ]; do
    [ -z "$path" ] && continue
    saw_any=1

    case "$path" in
      .github/workflows/ci.yml|.github/scripts/ci-changes.sh)
        go=true
        go_sqlcipher=true
        flutter=true
        mcp_files=true
        mcp_system=true
        lint=true
        ;;
    esac

    case "$path" in
      turing-backend/mcp-files/Dockerfile|turing-backend/mcp-system/Dockerfile|turing-backend/mcp-files/cmd/server/testdata/*|turing-backend/mcp-system/cmd/server/testdata/*)
        go=true
        ;;
      turing-backend/mcp-files/*|turing-backend/mcp-system/*|tools/docs/*)
        ;;
      turing-backend/*|gen/*|proto/*|tools/*|go.mod|go.sum|.dockerignore|.gitignore|data.backup-*|data.worktree-backup-*)
        go=true
        ;;
    esac

    case "$path" in
      turing-backend/orchestrator-go/*|turing-backend/internal/*|turing-backend/approvalpreview/*|turing-backend/mcpwire/*|tools/sqlcipher/*|gen/*|proto/*|go.mod|go.sum)
        go_sqlcipher=true
        ;;
    esac

    case "$path" in
      turing-client/*|proto/*)
        flutter=true
        ;;
    esac

    case "$path" in
      turing-backend/mcp-system/*)
        mcp_system=true
        ;;
      turing-backend/mcp-files/*|turing-backend/approvalpreview/*|turing-backend/mcpwire/*|turing-backend/orchestrator-go/*|turing-backend/internal/*|gen/*|proto/*|go.mod|go.sum)
        mcp_files=true
        ;;
    esac

    case "$path" in
      *.go|.golangci.yml|go.mod|go.sum|*/go.mod|*/go.sum|proto/*|gen/*)
        lint=true
        ;;
    esac
  done

  if [ "$saw_any" -eq 0 ]; then
    emit_all_true
    return 0
  fi

  printf 'go=%s\n' "$go"
  printf 'go_sqlcipher=%s\n' "$go_sqlcipher"
  printf 'flutter=%s\n' "$flutter"
  printf 'mcp_files=%s\n' "$mcp_files"
  printf 'mcp_system=%s\n' "$mcp_system"
  printf 'lint=%s\n' "$lint"
}

fetch_github_paths() {
  local event="${GITHUB_EVENT_NAME:-}"
  local repo="${GITHUB_REPOSITORY:-}"

  if [ -z "$repo" ]; then
    return 1
  fi

  case "$event" in
    pull_request)
      local pr_number="${PR_NUMBER:-}"
      [ -n "$pr_number" ] || return 1
      gh api --paginate --slurp "repos/$repo/pulls/$pr_number/files?per_page=100" |
        jq -er 'add | if length >= 3000 then error("truncated") else .[] | .filename, (.previous_filename // empty) end'
      ;;
    push)
      local before="${BEFORE_SHA:-}"
      local after="${GITHUB_SHA:-}"
      if [ -z "$before" ] || [ -z "$after" ] || [ "$before" = "0000000000000000000000000000000000000000" ]; then
        return 1
      fi
      gh api "repos/$repo/compare/${before}...${after}" |
        jq -er 'if ((.files | length) >= 300) or ((.files | length) == 0) then error("incomplete") else .files[] | .filename, (.previous_filename // empty) end'
      ;;
    *)
      return 1
      ;;
  esac
}

case "${1:-github}" in
  classify)
    classify_paths
    ;;
  github)
    if paths="$(fetch_github_paths)"; then
      classify_paths <<<"$paths"
    else
      echo "::warning::ci-changes.sh could not classify changed paths; running all gated CI jobs." >&2
      emit_all_true
    fi
    ;;
  *)
    echo "usage: $0 [classify|github]" >&2
    exit 2
    ;;
esac
