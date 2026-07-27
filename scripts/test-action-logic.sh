#!/usr/bin/env bash
# Local simulation of the agent-manifest composite action's shell logic.
# Requires: go, node, and a super repository checkout at $SUPER_REPO.
set -euo pipefail

export RUNNER_TEMP="${RUNNER_TEMP:-/tmp/action-sim}"
export GITHUB_ENV="$RUNNER_TEMP/github-env"
export GITHUB_OUTPUT="$RUNNER_TEMP/github-output"
export GITHUB_STEP_SUMMARY="$RUNNER_TEMP/github-summary"
rm -rf "$RUNNER_TEMP"
mkdir -p "$RUNNER_TEMP"
touch "$GITHUB_ENV" "$GITHUB_OUTPUT" "$GITHUB_STEP_SUMMARY"

# --- "Resolve super CLI" (build mode)
BIN="$RUNNER_TEMP/super-cli"
mkdir -p "$BIN"
(cd "${SUPER_REPO:-/root/super-test}" && CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$BIN/super" ./cmd/super)
chmod +x "$BIN/super"
"$BIN/super" version
echo "SUPER_BIN=$BIN/super" >> "$GITHUB_ENV"

# --- "Produce SUPER document"
PROJECT="$RUNNER_TEMP/project"
mkdir -p "$PROJECT"
printf 'module example.com/demo\n\ngo 1.25\n\nrequire github.com/fsnotify/fsnotify v1.9.0\n' > "$PROJECT/go.mod"
WORK="$RUNNER_TEMP/super-manifest"
mkdir -p "$WORK"
export SUPER_BIN="$BIN/super" WORK="$WORK"
"$SUPER_BIN" export golang --root "$PROJECT" --output "$WORK/system.super"

# --- "Validate, diagram, diff, and summarize"
DOC="$WORK/system.super"
"$SUPER_BIN" validate --advisory "$DOC"
"$SUPER_BIN" diagram --detail auto --output "$WORK/architecture.mmd" --report-json "$DOC" > "$WORK/diagram-report.json"
inspect=$("$SUPER_BIN" inspect --json "$DOC")
digest=$(printf '%s' "$inspect" | node -e 'process.stdin.once("data", d => console.log(JSON.parse(d).digest))')
findings=$(printf '%s' "$inspect" | node -e 'process.stdin.once("data", d => console.log(JSON.parse(d).findings))')
echo "digest=$digest" >> "$GITHUB_OUTPUT"
echo "findings=$findings" >> "$GITHUB_OUTPUT"
echo "report-file=$WORK" >> "$GITHUB_OUTPUT"

cp "$DOC" "$PROJECT/manifest.super"
"$SUPER_BIN" diff --json "$PROJECT/manifest.super" "$DOC" > "$WORK/diff-report.json"
total_changes=$(node -e 'console.log(JSON.parse(require("fs").readFileSync(process.argv[1], "utf8")).summary.totalChanges)' "$WORK/diff-report.json")
echo "total-changes=$total_changes" >> "$GITHUB_OUTPUT"

{
  echo "## SUPER agent manifest"
  echo
  echo "- digest: \`$digest\`"
  echo "- findings: **$findings**"
  echo "- changes vs manifest.super: **$total_changes**"
} >> "$GITHUB_STEP_SUMMARY"

[ "$findings" = "0" ]
[ "$total_changes" = "0" ]
grep -q "reportFormat" "$WORK/diagram-report.json"
grep -q "super-diff-report/0" "$WORK/diff-report.json"
echo "ACTION_LOGIC_OK"
