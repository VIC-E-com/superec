# SUPEREC TypeScript SDK (scaffold)

TypeScript SDK for the SUPEREC system-map format. This is the battle-plan
scaffold: strict defensive parsing, full 0.1.0 validation, RFC 8785
canonicalization, and integrity digest — proven byte-identical to the Go
reference SDK by re-verifying every shipped document's digest. Projection
operations (context, query, diff, diagram) land as the scaffold grows toward
Phase 1 parity.

Zero runtime dependencies. Requires Node.js 20+.

```sh
npm ci
npm test        # builds with tsc, then runs the node:test suite
```

## Usage

```ts
import { parse, validate, digest, inspect, canonicalize, ValidationError } from "superec-sdk-typescript";

const document = parse(bytesOrText);   // strict: size, UTF-8, duplicates, validation, digest
const summary = inspect(document);
const again = digest(document);        // === document.integrity.digest

try {
  validate(JSON.parse(text));          // validation without the digest check
} catch (error) {
  if (error instanceof ValidationError) {
    // Stable error.code ("envelope" | "graph" | "integrity" | ...) and error.path.
  }
}
```

## Parity contract

- `digest()` matches the Go SDK's `Digest` byte for byte: the digest input is
  the RFC 8785 canonical form of the document with integrity values zeroed
  (the `document-without-integrity` scope).
- JSON `null` decodes to zero values exactly as in Go: null collections,
  objects, strings, and maps behave as empty; a null workspace is a
  `workspace` violation.
- Validation throws `ValidationError` with the same stable `code`/`path`
  contract as the Go SDK's `ValidationError`.
- Duplicate JSON members and nesting beyond 64 levels are rejected by a
  structural scan before parsing.

The package is `private` and unpublished until the project name decision
lands; it versions with this repository.
