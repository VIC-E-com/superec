# SUPEREC TypeScript SDK adoption examples

Four minimal projects proving the SUPEREC TypeScript SDK integrates cleanly
with popular frameworks. Each example imports the built SDK from the
repository, exercises parse, validate, digest, inspect, and a projection
against a real shipped fixture, and runs a zero-dependency `node:test` suite.

## Run

```sh
# Build the SDK first (required by all examples).
cd ../../../typescript && npm run build && cd -

# Run any example.
cd express && npm test
cd nextjs && npm test
cd react && npm test
cd angular && npm test
```

## What each proves

| Example | Integration pattern | SDK surface exercised |
|---|---|---|
| Express | Validation middleware for `.superec` uploads | `parse`, `ValidationError`, `inspect` |
| Next.js | API route handler returning a machine summary | `parse`, `inspect`, `digest` |
| React | Hook-like loader returning a reactive-safe summary | `parse`, `inspect`, `VocabularyAdvisories`* |
| Angular | Injectable service wrapping the SDK | `parse`, `digest`, `canonicalize` |

*VocabularyAdvisories is a Go-only API in the scaffold; the React example
demonstrates the advisory-safe inspection pattern by verifying that valid
documents produce zero advisory fields in their summary.

Each example resolves the SDK via a relative import to `../../typescript/dist/src/index.js`; no npm registry or `npm install` is needed beyond the SDK's own `typescript` devDependency.