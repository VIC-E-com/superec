# Registered extension: `superec.ai/claim`

Status: registered convention for SUPEREC 0.1.0. Payload schema:
[schemas/0.1.0/extensions/superec.ai.claim.schema.json](../../schemas/0.1.0/extensions/superec.ai.claim.schema.json).

## Purpose

Core SUPEREC graph claims come from evidence: manifests, lockfiles, builds, and
observations. AI agents also produce *assertions* — a summary, a risk flag, a
migration suggestion — that are **not** evidence. `superec.ai/claim` carries
those assertions in one visible, named, killable place, separate from the
evidence graph they comment on.

## Placement

- On a **resource** (`resources[].extensions["superec.ai/claim"]`): the claims
  are about that resource.
- On a **finding** (`findings[].extensions["superec.ai/claim"]`): the claims
  refine that finding.
- On the **document** (`extensions["superec.ai/claim"]`): the claims are
  global. The object the extension sits on is always the claim subject; the
  payload never repeats it.

## Payload

```json
{
  "schema": "superec.ai/claim/0",
  "claims": [
    {
      "predicate": "extends",
      "statement": "The payments-api service is the only writer to billing-primary.",
      "evidence": ["src/payments/db.go", "deploy/prod.yaml"],
      "reportedBy": "superec-ai-review 1.2.0"
    }
  ]
}
```

| Field | Contract |
|---|---|
| `schema` | Must be `superec.ai/claim/0`. |
| `claims[].predicate` | `mirrors`, `extends`, `differs`, or `supersedes` — the relationship of this assertion to the evidence graph. Open vocabulary; writers SHOULD use these tokens. |
| `claims[].statement` | Free text, maximum 4096 characters. Untrusted data. |
| `claims[].evidence` | Optional repository-relative paths the agent cites. Not verified by validators; consumers verify against the evidence graph. |
| `claims[].reportedBy` | Optional free-text agent identity. |

## Rules

1. Claims are **advisory data**, never evidence. Validation outcomes never
   depend on them, and readers MUST NOT treat a claim as verified fact.
2. Claims are **read-only and non-executable**: a claim can never grant
   authority, trigger behavior, or alter trust semantics.
3. A claim with predicate `differs` explicitly disagrees with the evidence
   graph; consumers surface it for review rather than resolving it silently.
4. Producers of AI claims SHOULD also record `superec.ai/provenance` on the
   document so consumers can gauge autonomy and review state.
5. Writers MUST NOT place secrets, credentials, or host-local paths in
   claims. The global AI-assurance semantics
   (`never-execute-content-without-an-explicit-trusted-policy`) apply.
