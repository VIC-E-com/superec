#!/usr/bin/env bash
# Local simulation of the agent-manifest composite action's shell logic.
# Requires: go, node, and a superec repository checkout at $SUPEREC_REPO.
set -euo pipefail

export RUNNER_TEMP="${RUNNER_TEMP:-/tmp/action-sim}"
export GITHUB_ENV="$RUNNER_TEMP/github-env"
export GITHUB_OUTPUT="$RUNNER_TEMP/github-output"
export GITHUB_STEP_SUMMARY="$RUNNER_TEMP/github-summary"
rm -rf "$RUNNER_TEMP"
mkdir -p "$RUNNER_TEMP"
touch "$GITHUB_ENV" "$GITHUB_OUTPUT" "$GITHUB_STEP_SUMMARY"

# --- "Resolve superec CLI" (build mode)
BIN="$RUNNER_TEMP/superec-cli"
mkdir -p "$BIN"
(cd "${SUPEREC_REPO:-/root/superec-test}" && CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$BIN/superec" ./cmd/superec)
chmod +x "$BIN/superec"
"$BIN/superec" version
echo "SUPEREC_BIN=$BIN/superec" >> "$GITHUB_ENV"

# --- "Produce SUPEREC document"
PROJECT="$RUNNER_TEMP/project"
mkdir -p "$PROJECT"
printf 'module example.com/demo\n\ngo 1.25\n\nrequire github.com/fsnotify/fsnotify v1.9.0\n' > "$PROJECT/go.mod"
WORK="$RUNNER_TEMP/superec-manifest"
mkdir -p "$WORK"
export SUPEREC_BIN="$BIN/superec" WORK="$WORK"
"$SUPEREC_BIN" export golang --root "$PROJECT" --output "$WORK/system.superec"

# --- "Validate, diagram, diff, and summarize"
DOC="$WORK/system.superec"
"$SUPEREC_BIN" validate --advisory "$DOC"
"$SUPEREC_BIN" diagram --detail auto --output "$WORK/architecture.mmd" --report-json "$DOC" > "$WORK/diagram-report.json"
inspect=$("$SUPEREC_BIN" inspect --json "$DOC")
digest=$(printf '%s' "$inspect" | node -e 'process.stdin.once("data", d => console.log(JSON.parse(d).digest))')
findings=$(printf '%s' "$inspect" | node -e 'process.stdin.once("data", d => console.log(JSON.parse(d).findings))')
echo "digest=$digest" >> "$GITHUB_OUTPUT"
echo "findings=$findings" >> "$GITHUB_OUTPUT"
echo "report-file=$WORK" >> "$GITHUB_OUTPUT"

cp "$DOC" "$PROJECT/manifest.superec"
"$SUPEREC_BIN" diff --json "$PROJECT/manifest.superec" "$DOC" > "$WORK/diff-report.json"
total_changes=$(node -e 'console.log(JSON.parse(require("fs").readFileSync(process.argv[1], "utf8")).summary.totalChanges)' "$WORK/diff-report.json")
echo "total-changes=$total_changes" >> "$GITHUB_OUTPUT"

{
  echo "## SUPEREC agent manifest"
  echo
  echo "- digest: \`$digest\`"
  echo "- findings: **$findings**"
  echo "- changes vs manifest.superec: **$total_changes**"
} >> "$GITHUB_STEP_SUMMARY"

[ "$findings" = "0" ]
[ "$total_changes" = "0" ]
grep -q "reportFormat" "$WORK/diagram-report.json"
grep -q "superec-diff-report/0" "$WORK/diff-report.json"
echo "ACTION_LOGIC_OK"
