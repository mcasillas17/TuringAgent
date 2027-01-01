#!/usr/bin/env bash
set -euo pipefail

mode="publish"
if [ "${1:-}" = "--validate-only" ]; then
  mode="validate"
  shift
fi
if [ "$#" -ne 0 ]; then
  echo "usage: $0 [--validate-only]" >&2
  exit 2
fi

: "${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is required}"
: "${GITHUB_REF:?GITHUB_REF is required}"
: "${GITHUB_SHA:?GITHUB_SHA is required}"
: "${RELEASE_TAG:?RELEASE_TAG is required}"

if [[ ! "$RELEASE_TAG" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]] || \
   [[ "$RELEASE_TAG" == *".."* ]] || \
   [[ "$RELEASE_TAG" == *.lock ]] || \
   [[ "$RELEASE_TAG" == *. ]]; then
  echo "invalid release_tag: must be a safe git tag name" >&2
  exit 1
fi

if [ "$GITHUB_REF" != "refs/heads/main" ]; then
  echo "refusing to publish release ${RELEASE_TAG} from non-main ref ${GITHUB_REF}" >&2
  exit 1
fi

api_resource_state() {
  local endpoint="$1"
  local label="$2"
  local out rc=0
  out="$(gh api -i "$endpoint" 2>&1)" || rc=$?
  if [ "$rc" -eq 0 ]; then
    echo "exists"
    return 0
  fi
  if printf '%s\n' "$out" | grep -Eq '(^HTTP/[0-9.]+ 404\b|HTTP 404)'; then
    echo "missing"
    return 0
  fi
  echo "failed to inspect ${label}: ${out}" >&2
  return 1
}

rel_state="$(api_resource_state "repos/${GITHUB_REPOSITORY}/releases/tags/${RELEASE_TAG}" "release ${RELEASE_TAG}")"
tag_state="$(api_resource_state "repos/${GITHUB_REPOSITORY}/git/ref/tags/${RELEASE_TAG}" "tag ref ${RELEASE_TAG}")"

if [ "$RELEASE_TAG" != "android-debug-latest" ]; then
  if [ "$rel_state" = "exists" ]; then
    echo "release tag ${RELEASE_TAG} already exists; refusing to overwrite a non-rolling release" >&2
    exit 1
  fi
  if [ "$tag_state" = "exists" ]; then
    echo "git tag ${RELEASE_TAG} already exists; refusing to attach a non-rolling release to an existing tag" >&2
    exit 1
  fi
fi

if [ "$mode" = "validate" ]; then
  exit 0
fi

: "${APP_VERSION:?APP_VERSION is required}"
DIST_DIR="${DIST_DIR:-dist}"
apk_file="${DIST_DIR}/turing-agent-android-debug.apk"
sha_file="${DIST_DIR}/turing-agent-android-debug.apk.sha256"

test -s "$apk_file"
test -s "$sha_file"

if command -v sha256sum >/dev/null 2>&1; then
  (cd "$DIST_DIR" && sha256sum -c turing-agent-android-debug.apk.sha256)
else
  (cd "$DIST_DIR" && shasum -a 256 -c turing-agent-android-debug.apk.sha256)
fi

short_sha="${GITHUB_SHA::7}"
apk_sha256="$(awk '{ print $1; exit }' "$sha_file")"
apk_size_bytes="$(wc -c < "$apk_file" | tr -d '[:space:]')"
apk_size_mib="$(awk -v b="$apk_size_bytes" 'BEGIN { printf "%.1f", b / 1048576 }')"

if [ "$RELEASE_TAG" = "android-debug-latest" ]; then
  release_title="Turing Agent Android Debug APK (latest — v${APP_VERSION}, ${short_sha})"
else
  release_title="Turing Agent Android Debug APK (${RELEASE_TAG} — v${APP_VERSION})"
fi

notes_file="${DIST_DIR}/release-notes.md"
cat <<EOF > "$notes_file"
Debug build of the Turing Agent Android client (\`dev.turingagent.app\`).

> **Debug APK notice:** Built with \`flutter build apk --debug\` and signed with an ephemeral per-runner Android debug keystore. Intended for testing and sideloading only — not Play Store distribution. Because consecutive CI builds use different debug signing keys, upgrading over a prior CI debug build requires uninstalling first (\`adb uninstall dev.turingagent.app\`), which removes local app data and paired device credentials.

- **App version:** \`${APP_VERSION}\`
- **Commit:** \`${GITHUB_SHA}\`
- **APK size:** ${apk_size_mib} MiB (${apk_size_bytes} bytes)
- **SHA-256:** \`${apk_sha256}\`

### Sideloading / verification

\`\`\`bash
sha256sum -c turing-agent-android-debug.apk.sha256
# First install:
adb install turing-agent-android-debug.apk
# Updating over an earlier CI debug APK (removes local app data & pairing):
adb uninstall dev.turingagent.app && adb install turing-agent-android-debug.apk
\`\`\`
EOF

if [ "$rel_state" = "exists" ]; then
  gh api -X PATCH "repos/${GITHUB_REPOSITORY}/git/refs/tags/${RELEASE_TAG}" \
    -f sha="$GITHUB_SHA" \
    -F force=true >/dev/null
  gh release upload --repo "$GITHUB_REPOSITORY" "$RELEASE_TAG" \
    "$apk_file" \
    "$sha_file" \
    --clobber
  gh release edit --repo "$GITHUB_REPOSITORY" "$RELEASE_TAG" \
    --prerelease \
    --title "$release_title" \
    --notes-file "$notes_file"
else
  if [ "$tag_state" = "exists" ]; then
    gh api -X PATCH "repos/${GITHUB_REPOSITORY}/git/refs/tags/${RELEASE_TAG}" \
      -f sha="$GITHUB_SHA" \
      -F force=true >/dev/null
  fi
  gh release create --repo "$GITHUB_REPOSITORY" "$RELEASE_TAG" \
    "$apk_file" \
    "$sha_file" \
    --target "$GITHUB_SHA" \
    --prerelease \
    --title "$release_title" \
    --notes-file "$notes_file"
fi
