# DepVerify HTTP integration

The SUPEREC format and SDK do not require an HTTP service. DepVerify exposes this
optional loopback API for its UI and local automation.

Base path: `/api/superec/v1`

Every response containing private workspace state uses `Cache-Control:
no-store`. Request bodies are bounded by the same 8 MiB limit as the SDK.
Validation failures return `422`; unsupported media types return `415`; an
oversized body returns `413`.

## Export a workspace

```http
GET /api/superec/v1/workspaces/{workspaceId}?include=inventory
Accept: application/vnd.superec+json
```

`include=inventory` runs offline dependency discovery and adds resources,
relationships, conflicts, warnings, and coverage findings. Omitting the query
exports only portable workspace configuration.

The response is a `.superec` attachment with media type
`application/vnd.superec+json`. `HEAD` returns the same metadata without a
body.

## Validate

```http
POST /api/superec/v1/validate
Content-Type: application/vnd.superec+json

{ ...SUPEREC document... }
```

Success:

```json
{
  "valid": true,
  "format": "SUPEREC",
  "specVersion": "0.1.0",
  "profile": "workspace",
  "digest": "sha256:...",
  "resources": 42,
  "relationships": 81,
  "findings": 3
}
```

`application/json` is also accepted for clients that cannot register a vendor
media type.

## Render a diagram

```http
POST /api/superec/v1/diagram?excludeFindings=false
Content-Type: application/vnd.superec+json

{ ...SUPEREC document... }
```

The response is deterministic Mermaid text (`text/plain; charset=utf-8`).
Document labels are escaped as untrusted display data. The endpoint never
executes Mermaid or opens a browser.

## Import a workspace

```http
POST /api/superec/v1/workspaces
Content-Type: application/json

{
  "document": { "...": "SUPEREC document" },
  "reposRoot": "C:\\Source\\Product",
  "name": "Optional local name"
}
```

`reposRoot` must already be an accessible local directory. Import creates a
fresh workspace ID, activates the workspace atomically, and never copies
credentials from either the document or another workspace.

The API version describes the HTTP surface; the `specVersion` inside the
document independently controls format compatibility.
