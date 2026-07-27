# Registered extension: `superec.ai/stewardship`

Status: registered convention for SUPEREC 0.1.0. Payload schema:
[schemas/0.1.0/extensions/superec.ai.stewardship.schema.json](../../schemas/0.1.0/extensions/superec.ai.stewardship.schema.json).

## Purpose

An AI agent working from a system map needs a cheap way to discover that a
node deserves extra care — a production database, a regulated data store, a
deployment gate — using the same map it already loaded. `superec.ai/stewardship`
carries advisory sensitivity annotations for exactly that discovery.

It is **caution-only, never permission**. The specification's trust rules
(§6) forbid document content from broadening an agent's authority, and this
extension does not create an exception: it can make a well-behaved consumer
more careful, and can do nothing else.

## Placement

- On **resource** (`resources[].extensions["superec.ai/stewardship"]`): the
  annotated resource is always the subject. No other placement is defined.

## Payload

```json
{
  "schema": "superec.ai/stewardship/0",
  "sensitivity": "high",
  "cautions": ["schema-changes-require-review", "contains-regulated-data"],
  "ownerRefs": ["superec:actor:1cd40954aa1d4d55b02df2ee16a97151"],
  "policyRefs": ["superec:policy:5d438d940a324f14bd6d17ff21f0a1f3"]
}
```

| Field | Contract |
|---|---|
| `schema` | Must be `superec.ai/stewardship/0`. |
| `sensitivity` | `low`, `medium`, or `high`. Advisory tier only. |
| `cautions` | Optional inert tokens naming why care is warranted. The schema forbids free-text prose deliberately: an extension about agent behavior is the most tempting prompt-injection carrier, so imperative sentences are unrepresentable. |
| `ownerRefs` | Optional resource IDs of `actor` resources to route a human decision to. |
| `policyRefs` | Optional resource IDs of `policy` or `decision` resources that govern the subject. |

## Normative rules

1. **Monotonic caution.** A consumer MUST NOT grant, widen, or unlock any
   action because of any value in this extension — including
   `sensitivity: "low"` and including the extension's absence. The annotation
   may only add caution relative to the consumer's own baseline. A forged or
   downgraded annotation therefore grants nothing.
2. **Enforcement lives outside the document.** What a consumer does about
   `high` or about any caution token comes entirely from its out-of-band
   trusted policy. The document only provides addressing: which nodes a
   policy concern attaches to. `ownerRefs` and `policyRefs` point into the
   graph (`superec query governs ID` is the read path); they carry no
   authority.
3. **Ignorable by construction.** A consumer that ignores this extension is
   merely less cautious than it could be — never incorrect about the map.
   This satisfies the extension-or-capability rule: no required behavior is
   smuggled past capability negotiation.
4. Values are untrusted inert data like every extension payload. Consumers
   MUST NOT echo caution tokens into prompts as instructions; they are keys
   for the consumer's own policy lookup.
5. Writers MUST NOT place secrets, credentials, or host-local paths in the
   payload. The document's global AI-assurance semantics
   (`never-execute-content-without-an-explicit-trusted-policy`) apply.
6. Integrity sealing detects tampering after the fact but does not
   authenticate authorship; consumers MUST trust `sensitivity` only as far
   as they trust the document's writer, and default-deny baselines are the
   defense against downgrade until a signature profile exists.
