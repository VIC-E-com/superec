# Derived index sidecar contract (`super-index/0`)

Embedding and search indexes over a SUPER document live **outside** the
document. Vectors are model-dependent and non-deterministic across embedders;
embedding them in `.super` files would poison canonicalization stability and
pressure the document size bound. SUPER therefore defines only the derived
sidecar contract — the plan an external builder consumes, the manifest shape
it produces, and the hashing that pins both to the sealed document. Embedding
models, vector encodings, and retrieval are explicitly out of scope.

## Layout

```text
system.super-index/
├── manifest.json          # super-index/0, pins everything by digest
└── embeddings-001.f32     # opaque payload files, named by the manifest
```

## Plan: what a builder consumes

`super index plan FILE` (SDK: `super.BuildIndexPlan`) emits a deterministic
`super-index-plan/0` object: the source document digest plus one entry per
resource, sorted by resource ID:

```json
{
  "planFormat": "super-index-plan/0",
  "sourceDigest": "sha256:…",
  "entries": [
    { "resourceId": "super:service:a…", "contentHash": "sha256:…" }
  ]
}
```

`contentHash` is SHA-256 over the RFC 8785 canonicalization of the resource's
JSON object (SDK: `super.ResourceContentHash`) — cheap per-node staleness
detection that reuses the document's existing canonicalizer.

## Manifest: what a builder produces

```json
{
  "index": "super-index/0",
  "sourceDigest": "sha256:…",
  "embedder": { "name": "example-embedder", "version": "3.1", "dimensions": 1024 },
  "entries": [
    { "resourceId": "super:service:a…", "contentHash": "sha256:…",
      "file": "embeddings-001.f32", "offset": 0 }
  ],
  "files": [
    { "name": "embeddings-001.f32", "digest": "sha256:…" }
  ]
}
```

- `sourceDigest` MUST equal the sealed document's integrity digest.
- Each entry cites the `contentHash` from the plan it was built against.
  Multiple entries per resource are allowed (chunked payloads); `file` and
  `offset` are opaque to SUPER.
- `files` pins every payload file by SHA-256.
- Unknown additional members are tolerated, so the manifest can grow
  additively without breaking existing verifiers.

## Verification: fail closed on staleness

`super index verify --manifest manifest.json FILE` (SDK:
`super.VerifyIndexManifest`) checks the manifest against the document and
reports `super-index-verify-report/0`:

- **digest mismatch** → the index was built from a different document; it is
  invalid regardless of entry hashes.
- **stale entry** (content hash no longer matches) or **unknown entry**
  (resource absent from the document) → invalid.
- **uncovered resources** (document nodes with no entry) are counted but do
  not invalidate — partial indexes are legitimate.
- The CLI additionally digest-checks every payload file next to the
  manifest, rejecting traversal-unsafe names and non-SHA-256 digests, and
  exits `1` unless the index is fresh.

Consumers MUST discard an invalid index rather than serve results from it,
and retrieval results SHOULD carry resource IDs plus the untrusted-data label
like every other projection, so each retrieved fact stays citable and
verifiable against the canonical graph.

## Boundaries

- The SDK surface is pure (no file I/O, no execution); only the CLI touches
  the filesystem, with bounded manifest input (8 MiB) and streaming file
  digests.
- Nothing in the SUPER format depends on an index; producing or verifying
  one is never required for conformance.
