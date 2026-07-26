# Contributing

SUPER changes must improve interoperability rather than encode one product's
private behavior.

## Change classes

- Editorial: wording only; no schema or semantic impact.
- Additive: optional field, identifier, relationship, or extension guidance.
- Semantic: changes interpretation, validation, canonicalization, or security.
- Breaking: invalidates a conforming existing producer or consumer.

Semantic and breaking changes require:

1. a written design record under `docs/decisions/`;
2. schema and specification updates in the same change;
3. valid and invalid conformance fixtures;
4. reference SDK tests;
5. compatibility and security analysis;
6. approval under [GOVERNANCE.md](GOVERNANCE.md).

## Quality gates

- Format Go source with `gofmt`.
- Run `go test -race ./...` where the platform supports the race detector.
- Run `go vet ./...`.
- Maintain complete coverage of normative validation and canonicalization
  branches. Generated command wiring is measured separately.
- Never commit credentials, proprietary repository data, or personal paths in
  fixtures.
- Do not add executable behavior to document parsing.

Contributor submissions are licensed under Apache-2.0 as described in
[LICENSE](LICENSE), without an additional contributor license agreement.

