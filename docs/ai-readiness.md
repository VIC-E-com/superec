# AI readiness: the pluggability contract

How AI systems plug into SUPEREC today, how the format absorbs AI advances we
can foresee, and the invariants that keep it safe to build on. The claim is
not that the future is predictable — it is that every foreseeable change has
an additive absorption path, and the parts that must never change are named.

## The AI surface today

| Surface | Contract | For |
|---|---|---|
| `superec context` | Deterministic, size-bounded `superec-context-pack/0`; untrusted-data banners, counted elision | Feeding a sealed map into any LLM context window |
| `superec query` | `blast-radius`, `governs`, `owners`, `path`, `node` over edge state/confidence; `superec-query-report/0` | Correct multi-hop answers without agents re-implementing traversal |
| `superec mcp` | Read-only MCP server over allowlisted files; structured envelopes, `untrustedName` fields, evidence-ID citation | Zero-integration typed access from any MCP-capable agent |
| `superec diff` | `superec-diff-report/0`, stable event vocabulary | Incremental agent workflows; CI gates such as "no unreviewed AI-authored edges" |
| `superec.ai/claim` | AI assertions as visible, killable payloads, separate from the evidence graph | Agent output that survives the chat transcript, auditable and challengeable |
| `superec.ai/provenance` | Producer disclosure: agent, autonomy, review state, containment | Graduated trust in machine-written documents |
| `superec.ai/stewardship` | Caution-only sensitivity annotations; monotonic, token-only | Agents discovering where extra care is warranted, without documents ever granting authority |
| `superec export okf` | Deterministic OKF v0.2 bundles with `superec_source` back-pointers | Google's agent-knowledge ecosystem reads the record without a SUPEREC SDK |
| `.superec-index/` | Digest-pinned embedding sidecars; fail-closed staleness | Semantic retrieval keyed to citable node IDs |

Every machine output is a versioned format token (`…/0`), so any surface can
evolve by adding `…/1` beside it rather than breaking consumers.

## Predicted evolution vectors and their absorption paths

1. **Agents become the primary writers.** Corpus-scale machine authorship is
   already OKF v0.2's motivating concern. Absorbed by: `state: "inferred"` +
   confidence on edges, `superec.ai/claim`/`provenance` attribution, and
   `superec diff` review gates. If volume demands richer semantics, the
   extension→capability promotion ladder (docs/extensions.md) upgrades the
   conventions without a format break.
2. **Cryptographic agent identity and attestation.** Absorbed by: the planned
   detached signature profile (spec §12 aligns with DSSE/in-toto/Sigstore);
   integrity digests already provide the payload references. Provenance
   entries become verifiable attestations with no redesign.
3. **MCP evolves or is succeeded.** The MCP server is a thin consumer of pure
   SDK operations (the same way DepVerify is); projections and reports are
   protocol-neutral. A successor protocol gets a new thin adapter; nothing in
   the format or SDK changes.
4. **Embedding/retrieval-native agents.** Absorbed by: the `.superec-index/`
   sidecar — model churn stays outside the sealed document by construction,
   and any future index shape rides the same digest-pinning rule.
5. **Much larger (or much smaller) context windows.** Context packs are
   budget-parameterized from 2 KiB to 1 MiB with counted elision; digests
   make packs cacheable. New pack shapes are new projections, not format
   changes.
6. **Agent-to-agent capability negotiation.** Absorbed by: the capabilities
   envelope — unknown required capabilities fail closed, unknown optional
   ones are ignorable; new AI capabilities (for example a future
   `superec.ai-review/1`) slot into the existing negotiation.
7. **Regulatory scrutiny of AI provenance** (EU AI Act, CRA vulnerability
   handling). Absorbed by: provenance/claim conventions plus the sealed
   digest — the record can show *which facts were machine-asserted, by what,
   reviewed by whom* without new mechanisms.
8. **New knowledge formats beside OKF.** The projection family (`diagram`,
   `context`, `okf`) is the template: deterministic renderer + versioned
   report + untrusted-data discipline. A new target format is a new renderer.
9. **Model-written vocabularies.** Open token vocabularies (resource kinds,
   predicates, states are open sets with published core lists under
   `schemas/0.1.0/vocabulary/`) let new domains be described immediately;
   registry promotion standardizes what sticks.

## The invariants — what must never change

These are the load-bearing walls. Every future extension must preserve them,
because they are exactly what makes SUPEREC trustworthy to agents and to the
organizations deploying them:

1. **Documents are evidence, never prompts.** Content cannot broaden an
   agent's authority, request credentials, or authorize execution
   (spec §6). Every AI-facing surface quotes, sanitizes, and banners
   document strings as untrusted data.
2. **Determinism.** Same input, same bytes — for documents, projections,
   packs, bundles, plans, and reports. Agents and CI can cache, diff, and
   verify everything by digest.
3. **Fail closed.** Unknown required capabilities, invalid input, unsafe
   paths, stale indexes: rejection, never best-effort guessing.
4. **No silent loss.** Elision, skipped input, and unrepresented claims are
   counted in reports and coverage findings.
5. **Versioned everything.** Immutable schema directories, `…/N` report
   tokens, capability versions, migration registry with fixtures.
6. **Extensions cannot smuggle required behavior** past capability
   negotiation, and integrity/trust semantics stay closed to extension.

"Future-proof" therefore has a precise meaning here: within these
invariants, every anticipated AI development lands as an addition — a new
projection, extension, capability, or report version — and never as a
breaking change to documents already sealed.
