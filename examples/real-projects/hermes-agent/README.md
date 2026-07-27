# Hermes Agent SUPEREC example

Source: [NousResearch/hermes-agent](https://github.com/NousResearch/hermes-agent)  
Pinned commit:
[`9de7dfe1cc3bd3a1b7ae96d9380fe65b1a01e412`](https://github.com/NousResearch/hermes-agent/commit/9de7dfe1cc3bd3a1b7ae96d9380fe65b1a01e412)  
Captured: 2026-07-25  
Upstream license: MIT

This checked-in `.superec` file demonstrates a serious multi-ecosystem project:

- Python `pyproject.toml` with `uv.lock`;
- npm workspaces with `package-lock.json`;
- multi-stage, multi-architecture Docker build;
- digest-pinned uv and Node base images;
- repository, build-unit, evidence-file, package, and container-image nodes;
- dependency, configuration, inclusion, lock, and base-image relationships;
- evidence-linked reproducibility findings.

The example contains the complete direct Python dependency set from the pinned
`[project].dependencies` array and the root npm dependencies. Optional Python
extras and every transitive lock entry are intentionally outside this first
architectural projection; the evidence files and lock relationships state that
boundary explicitly.

Evidence hashes:

| File | SHA-256 |
|---|---|
| `pyproject.toml` | `9fda3dba4e4738393509f48e21d805422a05f51e9588d0e7c0bbb89a68958f1a` |
| `package.json` | `e53cfd9c14c1a7fa6bea9d9ee35c2a057cdf78ea1700ecb98f11fa710fbc2118` |
| `Dockerfile` | `25b3ec8a3726324f0cdfe9a95ad68eacb30d9d0e0b47fe7f884ee57ec0a2df15` |

Regenerate from the repository root:

```text
go run ./internal/generate-real-examples
```

This is an independent interoperability example. VIC-E.com is not affiliated
with or endorsed by Nous Research. Upstream names identify the analyzed public
project and remain subject to their owners' rights.

