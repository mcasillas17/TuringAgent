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

if [ "$rel_state" = "exists" ]; then
  echo "release tag ${RELEASE_TAG} already exists; refusing to overwrite an existing release" >&2
  exit 1
fi
if [ "$tag_state" = "exists" ]; then
  echo "git tag ${RELEASE_TAG} already exists; refusing to attach a release to an existing tag" >&2
  exit 1
fi

if [ "$mode" = "validate" ]; then
  exit 0
fi

: "${APP_VERSION:?APP_VERSION is required}"
DIST_DIR="${DIST_DIR:-dist}"
abis=(arm64-v8a armeabi-v7a x86_64)

release_assets=()
table_rows=""
for abi in "${abis[@]}"; do
  apk_name="turing-agent-android-${abi}.apk"
  sha_name="${apk_name}.sha256"
  apk_file="${DIST_DIR}/${apk_name}"
  sha_file="${DIST_DIR}/${sha_name}"

  test -s "$apk_file"
  test -s "$sha_file"

  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$DIST_DIR" && sha256sum -c "$sha_name")
  else
    (cd "$DIST_DIR" && shasum -a 256 -c "$sha_name")
  fi

  apk_sha256="$(awk '{ print $1; exit }' "$sha_file")"
  apk_size_bytes="$(wc -c < "$apk_file" | tr -d '[:space:]')"
  apk_size_mib="$(awk -v b="$apk_size_bytes" 'BEGIN { printf "%.1f", b / 1048576 }')"

  abi_note=""
  case "$abi" in
    arm64-v8a) abi_note="Recommended (Pixel & modern 64-bit ARM phones)" ;;
    armeabi-v7a) abi_note="Legacy 32-bit ARM devices" ;;
    x86_64) abi_note="x86_64 emulators / tablets" ;;
  esac

  table_rows+=$'\n'"| \`${apk_name}\` | ${abi_note} | ${apk_size_mib} MiB (${apk_size_bytes} bytes) | \`${apk_sha256}\` |"
  release_assets+=("$apk_file" "$sha_file")
done

short_sha="${GITHUB_SHA::7}"
release_title="Turing Agent Android Sideload APKs (${RELEASE_TAG} — v${APP_VERSION}, ${short_sha})"

notes_file="${DIST_DIR}/release-notes.md"
cat <<EOF > "$notes_file"
AOT-compiled release sideload builds of the Turing Agent Android client (\`dev.turingagent.app\`), split per CPU ABI.

> **Debug-signed sideload notice:** Built with \`flutter build apk --release --split-per-abi\` (AOT compiled, R8-minified, icon tree-shaken) and signed with an ephemeral per-runner Android debug keystore. Intended for testing and sideloading only — not Play Store distribution. Because consecutive CI builds use different debug signing keys, upgrading over a prior CI build requires uninstalling first (\`adb uninstall dev.turingagent.app\`), which removes local app data and paired device credentials.

- **App version:** \`${APP_VERSION}\`
- **Commit:** \`${GITHUB_SHA}\`

| APK | Target devices | Size | SHA-256 |
| --- | --- | --- | --- |${table_rows}

### Sideloading / verification

Check your device ABI with \`adb shell getprop ro.product.cpu.abilist\` (Pixel and modern Android phones use \`arm64-v8a\`):

\`\`\`bash
sha256sum -c turing-agent-android-arm64-v8a.apk.sha256
# First install:
adb install turing-agent-android-arm64-v8a.apk
# Updating over an earlier CI sideload APK (removes local app data & pairing):
adb uninstall dev.turingagent.app && adb install turing-agent-android-arm64-v8a.apk
\`\`\`
EOF

gh release create --repo "$GITHUB_REPOSITORY" "$RELEASE_TAG" \
  "${release_assets[@]}" \
  --target "$GITHUB_SHA" \
  --prerelease \
  --title "$release_title" \
  --notes-file "$notes_file"
