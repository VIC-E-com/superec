# Package channels

Every channel below is rendered from the release's own `SHA256SUMS` by
[`render.sh`](render.sh) — never hand-edited, so manifests can never drift
from the artifacts they describe. The release workflow renders and attaches
them to each GitHub Release automatically.

## Container image (ghcr.io)

Multi-platform (`linux/amd64`, `linux/arm64`) scratch image with a static
binary and CA certificates, non-root by default, built by
[`Dockerfile`](../Dockerfile) with provenance attestation and SBOM:

```sh
docker run --rm -v "$PWD:/work" -w /work ghcr.io/vic-e-com/superec:0.1.0 version
docker run --rm -v "$PWD:/work" -w /work ghcr.io/vic-e-com/superec:0.1.0 \
  validate --advisory system.superec
docker run --rm -i ghcr.io/vic-e-com/superec:0.1.0 mcp --allow /work/system.superec
```

## Homebrew (tap)

`packaging/homebrew/superec.rb.tmpl` renders to `superec.rb` with the four
macOS/Linux checksums filled from the release. Publish it to a
`VIC-E-com/homebrew-tap` repository under `Formula/superec.rb`:

```sh
brew tap vic-e-com/tap && brew install superec
```

## WinGet

The three rendered manifests (`VIC-E-com.superec*.yaml`) install the portable
Windows binaries on x64 and arm64. Submit with
[wingetcreate](https://github.com/microsoft/winget-create) to
`microsoft/winget-pkgs` under `manifests/v/VIC-E-com/superec/<version>/`:

```powershell
winget install VIC-E-com.superec
```

## MCP registry

`mcp/server.json` describes the read-only `superec mcp` server (OCI package
on ghcr.io, stdio transport, required `--allow` argument) for the official
Model Context Protocol registry. Validate and publish with the registry's
`mcp-publisher` tool after creating the ghcr image. The GitHub-verified name
`io.github.vic-e-com/superec` requires no DNS setup; a `com.vic-e` name can
be claimed later through DNS verification.

## SchemaStore

`schemastore/catalog-entry.json` is the catalog entry for
[schemastore.org](https://www.schemastore.org). Submitting it (one PR to
`schemastore/schemastore` adding the entry to `src/api/json/catalog.json`)
gives every editor `.superec` auto-completion and inline validation against
the published schema — no plugin needed.
