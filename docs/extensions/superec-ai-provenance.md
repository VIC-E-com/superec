# Registered extension: `superec.ai/provenance`

Status: registered convention for SUPEREC 0.1.0. Payload schema:
[schemas/0.1.0/extensions/superec.ai.provenance.schema.json](../../schemas/0.1.0/extensions/superec.ai.provenance.schema.json).

## Purpose

When an AI agent produces or modifies a SUPEREC document, consumers need to
know *how it came to be* before deciding how much to trust it — and EU AI Act
Art. 12-style record-keeping asks for exactly this. `superec.ai/provenance`
records the producing agent, its autonomy level, its inputs, and its review
state in one registered place, at document level.

It answers: *who (or what) made this, from what, and did a human check it?*

## Placement

Document level only: `extensions["superec.ai/provenance"]`. One producer story
per document; documents assembled from multiple producers describe the final
assembler and cite the others in `inputs`.

## Payload

```json
{
  "schema": "superec.ai/provenance/0",
  "agent": { "name": "superec-ai-writer", "version": "1.4.0" },
  "autonomy": "assisted",
  "inputs": ["go.mod", "go.sum", "src/"],
  "review": {
    "state": "approved",
    "by": "j.doe@example.com",
    "at": "2026-07-26T14:00:00Z"
  },
  "containment": "no network access; repository read-only"
}
```

| Field | Contract |
|---|---|
| `schema` | Must be `superec.ai/provenance/0`. |
| `agent.name`, `agent.version` | Required identity of the producing agent or pipeline. |
| `autonomy` | `draft` (agent output, not yet used), `assisted` (human in the loop), or `autonomous` (no human review before use). |
| `inputs` | Optional repository-relative paths or locator strings the agent consumed. |
| `review.state` | Optional: `pending`, `approved`, or `rejected`. |
| `review.by`, `review.at` | Optional reviewer identity and RFC 3339 timestamp. |
| `containment` | Optional free-text description of sandboxing applied. |

## Rules

1. Provenance is **disclosure, not endorsement**: `autonomous` + missing
   review is a statement of fact, and gates may fail on it. Validation never
   depends on the payload.
2. Producers MUST NOT mark `approved` reviews they cannot evidence; the
   extension is data, and the trust decision belongs to the consumer's policy.
3. `review.by` SHOULD be an organizational identity, not a personal email,
   where policy requires.
4. A document without this extension makes no AI claim at all — absence is
   not evidence of human authorship.
5. The global AI-assurance semantics apply: provenance values are untrusted
   data and never executable.
