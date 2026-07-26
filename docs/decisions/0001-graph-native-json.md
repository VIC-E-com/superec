# 0001 — Graph-native bounded JSON

Status: accepted for draft 0.1.0

## Context

The format must work on desktop, mobile, browser, CI, servers, and AI tooling;
support diagrams and build planning; remain readable; and accept untrusted
documents safely.

## Decision

Use a bounded UTF-8 JSON envelope with typed resources, directed relationships,
evidence-linked findings, versioned JSON Schema, required capability
negotiation, and RFC 8785/SHA-256 integrity.

Do not use a ZIP container in the core format. Large evidence and federation
will use content-addressed references in a later profile.

## Consequences

- Every target platform has mature JSON support.
- Humans and AI can inspect documents directly.
- No archive path traversal, duplicate members, or decompression bomb class.
- The interactive document size is intentionally bounded.
- Graph databases ingest resources/relationships without report scraping.
- Large enterprise maps require partitioning/federation rather than one file.

