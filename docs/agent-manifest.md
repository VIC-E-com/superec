# Agent Manifest GitHub Action

The composite action at [actions/agent-manifest](../actions/agent-manifest/action.yml)
turns every commit into a sealed, machine-readable system map — the per-commit
infrastructure AI agents need — without blocking anyone's pipeline.

For each run it:

1. **Produces** a `.superec` document: from your own `superec-file`, or by running
   `superec export golang` on the repository's `go.mod` (static parsing, never
   executing Go tooling).
2. **Seals and validates** it: `superec validate --advisory` — cryptographic
   digest plus core-vocabulary advisories in the log.
3. **Renders** the deterministic Mermaid diagram with its
   `superec-diagram-report/0` machine report.
4. **Diffs** against a base manifest (`base-file`, typically `manifest.superec`
   refreshed nightly) and reports `totalChanges` from `superec-diff-report/0`.
5. **Summarizes** digest, findings, and changes in the job summary, and
   exposes them as action outputs for downstream gates.

## Usage

```yaml
- uses: VIC-E-com/superec/actions/agent-manifest@v0.1.0
  with:
    cli-source: download
    superec-version: "0.1.0"
    release-repository: VIC-E-com/superec
    superec-sha256: "0123…"        # strict pin; or omit to verify against SHA256SUMS
    golang-root: .
    base-file: manifest.superec
    fail-on-findings: "false"
    fail-on-diff: "false"
```

A complete two-job setup (per-commit map + nightly base refresh) lives in
[docs/examples/agent-manifest.yml](examples/agent-manifest.yml). The action
uploads nothing itself; pass `steps.<id>.outputs.report-file` to
`actions/upload-artifact` as the example shows.

## CLI acquisition

| `cli-source` | Contract |
|---|---|
| `download` | Downloads `superec-<version>-<os>-<arch>` from `release-repository` releases and verifies SHA-256: against your explicit `superec-sha256` pin when given, otherwise against the release's `SHA256SUMS`. Version and checksum travel together, so the gate is exactly as strong as the pin you choose. |
| `build` | Compiles `./cmd/superec` from a `superec-checkout` path (requires Go on the runner). This is how this repository dogfoods the action in CI before its first release exists. |

## Gates are opt-in

Advisory by default, matching the adoption playbook:

- `fail-on-findings: "true"` fails the job when the document carries
  findings (for example the exporter's unrepresented-directives coverage
  finding).
- `fail-on-diff: "true"` fails when the graph changed versus `base-file` —
  the "unreviewed architecture drift" gate, with the diff event stream in the
  job log for review.

Both evaluate machine reports, never prose. The action is a convention-level
consumer of the SUPEREC CLI: it grants no authority, requires no service, and
works with any CI that can run bash, node, and the pinned `superec` binary.
