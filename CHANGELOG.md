# Changelog

All notable changes use Keep a Changelog conventions. Versions follow Semantic
Versioning; specification stability is separate from SDK package stability.

## [Unreleased]

### Added

- Initial repository structure, governance, security policy, and Apache-2.0
  licensing.
- SUPER `0.1.0` workspace and graph model.
- Deterministic JSON integrity and defensive validation.
- Go reference SDK, CLI, schemas, examples, and conformance suite.
- Uniform reverse-DNS extension points with lossless round-trip rules.
- Deterministic Mermaid `diagram` SDK/CLI projection with escaped labels.
- Size-safe `auto`, `overview`, `standard`, and `complete` diagram detail levels
  with explicit fallback, counted whole-graph summaries, and future-kind black
  boxes.
- Machine-readable `super-diagram-report/0` SDK/CLI projection metadata for
  automation and AI agents.
- Migration registry, stable diagnostic codes/paths, and 100% SDK statement
  coverage gate.
- Pinned NousResearch Hermes Agent real-project example.
- DCO-based contribution process, trademark policy, adopted royalty-free
  specification patent grant, and objective conformance safeguards.
- Pull-request checks for provenance, licensing, patent awareness, security,
  tests, and normative contract updates.
- Cross-platform line-ending rules for source, specifications, schemas,
  fixtures, scripts, and documentation.
- Public contributor onboarding, issue forms, conduct rules, objective review
  criteria, conflict recusals, appeals, and evidence-based maintainer progression.

### Fixed

- PowerShell verification now writes SDK coverage to the ignored `coverage/`
  directory instead of a literal tracked `$profile` artifact.
- Diagram output can no longer replace its SUPER input, and stdout short writes
  now fail instead of reporting partial output as success.
