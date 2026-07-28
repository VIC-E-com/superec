# vegeta — Project Wiki

> **Provenance note.** This wiki was generated exclusively from a sealed SUPEREC
> system map of the repository (`superec:repository:759c2dbe5071863cfd2795d33429b326`,
> digest `sha256:78d6eee50f4fec3dea0b7f5161808d08e59a9703384894651a1b8fac656347a4`,
> produced by "superec export golang/dev" on 2026-07-28T02:05:34Z) and its derived
> projections (a context pack and an OKF knowledge bundle). The map accounts for
> **38 resources** (1 repository, 36 packages, 1 toolchain) and **37 relationships**,
> all `depends-on` edges, with **0 findings**. Every fact below is backed by that
> record; topics the record does not cover are marked **"not covered by available
> material"** rather than guessed.

## Overview

**vegeta** is a Go project whose module path is `github.com/tsenart/vegeta/v12`.
The `/v12` suffix in the module path indicates the module is on its twelfth major
version line under Go semantic import versioning. The system map records the
project purely through its dependency graph: one repository resource, one Go
toolchain resource (Go 1.22), and 36 module dependencies pinned by lockfile.

The stated purpose, feature set, and usage of the project are **not covered by
available material** — the sealed map captures build-time dependency structure,
not source code, documentation, or runtime behavior.

## Features

Not covered by available material. The SUPEREC map records resources and
dependency relationships only; it contains no feature descriptions, and its
`findings` section is empty (`findings: null`).

The only observable signal is the dependency footprint itself (see
[Architecture](#architecture)): the project directly depends on, among others,
`github.com/prometheus/client_golang`, `github.com/prometheus/prometheus`,
`github.com/influxdata/tdigest`, `github.com/streadway/quantile`,
`github.com/dgryski/go-lttb`, `github.com/tsenart/go-tsz`, `github.com/rs/dnscache`,
`github.com/miekg/dns`, and `golang.org/x/net`. What each dependency is used for
inside the project is not recorded in the map.

## Architecture

The map describes a single-repository Go module with a flat, hub-shaped
dependency topology: the repository node has exactly 37 outgoing `depends-on`
edges (36 module-scoped, 1 language-scoped) and no incoming edges. There are no
recorded relationships between the dependency packages themselves, no owners or
governance edges (an `owners` query returns 0 results), and no recorded blast
radius beyond the repository's own edges (a `blast-radius` query from the
repository returns 0 results under default traversal settings).

### Toolchain

| Toolchain | Version | Relationship state | Scope |
|-----------|---------|--------------------|-------|
| `go`      | 1.22    | declared           | language |

### Direct dependencies (16)

These edges have state `resolved` and `indirect: "false"`:

| Package | Pinned version |
|---------|----------------|
| `github.com/alecthomas/jsonschema` | v0.0.0-20220216202328-9eeeec9d044b |
| `github.com/bmizerany/perks` | v0.0.0-20230307044200-03f9df79da1e |
| `github.com/c2h5oh/datasize` | v0.0.0-20231215233829-aa82cc1e6500 |
| `github.com/dgryski/go-gk` | v0.0.0-20200319235926-a69029f61654 |
| `github.com/dgryski/go-lttb` | v0.0.0-20230207170358-f8fc36cdbff1 |
| `github.com/google/go-cmp` | v0.6.0 |
| `github.com/influxdata/tdigest` | v0.0.1 |
| `github.com/mailru/easyjson` | v0.7.7 |
| `github.com/miekg/dns` | v1.1.61 |
| `github.com/prometheus/client_golang` | v1.19.1 |
| `github.com/prometheus/prometheus` | v0.53.1 |
| `github.com/rs/dnscache` | v0.0.0-20230804202142-fc85eb664529 |
| `github.com/streadway/quantile` | v0.0.0-20220407130108-4246515d968d |
| `github.com/tsenart/go-tsz` | v0.0.0-20180814235614-0bd30b3df1c3 |
| `golang.org/x/net` | v0.27.0 |
| `pgregory.net/rapid` | v1.1.0 |

### Indirect (inherited) dependencies (20)

These edges have state `inherited` and `indirect: "true"`:

| Package | Pinned version |
|---------|----------------|
| `github.com/beorn7/perks` | v1.0.1 |
| `github.com/cespare/xxhash/v2` | v2.3.0 |
| `github.com/gogo/protobuf` | v1.3.2 |
| `github.com/golang/protobuf` | v1.5.4 |
| `github.com/grafana/regexp` | v0.0.0-20240518133315-a468a5bfb3bc |
| `github.com/iancoleman/orderedmap` | v0.3.0 |
| `github.com/josharian/intern` | v1.0.0 |
| `github.com/matttproud/golang_protobuf_extensions` | v1.0.4 |
| `github.com/munnerz/goautoneg` | v0.0.0-20191010083416-a7dc8b61c822 |
| `github.com/pkg/errors` | v0.9.1 |
| `github.com/prometheus/client_model` | v0.6.1 |
| `github.com/prometheus/common` | v0.55.0 |
| `github.com/prometheus/procfs` | v0.15.1 |
| `golang.org/x/exp` | v0.0.0-20240119083558-1b970713d09a |
| `golang.org/x/mod` | v0.19.0 |
| `golang.org/x/sync` | v0.7.0 |
| `golang.org/x/sys` | v0.22.0 |
| `golang.org/x/text` | v0.16.0 |
| `golang.org/x/tools` | v0.23.0 |
| `google.golang.org/protobuf` | v1.34.2 |

Every dependency edge carries `resolution: "lock"` with a `pinned-version`, and
every edge is backed by two high-confidence evidence sources: `go.mod`
(source-manifest) and `go.sum` (lockfile). Each package is identified by a Go
ecosystem purl (e.g. `pkg:golang/golang.org/x/net@v0.27.0`).

## Core concepts

The available material defines the project only in terms of its module identity
and dependency graph:

- **Module**: `github.com/tsenart/vegeta/v12` — a single Go module and repository.
- **Toolchain**: Go 1.22, declared at language scope.
- **Dependencies**: 36 pinned modules, split into 16 direct (`resolved`) and 20
  transitive (`inherited`) dependencies, all locked via `go.sum`.

Domain concepts of the project itself (targets, attack rates, result metrics,
etc.) are **not covered by available material**.

## CLI usage

Not covered by available material. The system map contains no information about
commands, subcommands, flags, or whether the module ships a command-line
executable at all.

## Library usage

Not covered by available material. The map identifies the module path
`github.com/tsenart/vegeta/v12` (which is the address a Go consumer would
import), but records no exported API, package layout, or usage examples.

## Installation & build

What the map supports:

- The project is a Go module built with **Go 1.22** (toolchain `go`, version
  `1.22`, declared in `go.mod`).
- Dependencies are **lockfile-pinned** (`resolution: "lock"`, evidence from both
  `go.mod` and `go.sum`), so a module-aware Go toolchain can reproduce the
  recorded dependency set.
- The module follows Go semantic import versioning: the `/v12` major-version
  suffix is part of the module path and is required when resolving it.

Concrete install commands, release artifacts, build tags, and Makefile/CI
workflows are **not covered by available material** (the map records no CI
connections — `ciConnections` is empty).

## Reporting

Not covered by available material. The map records no reporters, output formats,
or metrics pipeline. It only records that the module directly depends on the
packages listed in [Architecture](#architecture) (including Prometheus client
libraries, quantile/t-digest sketches, LTTB, and go-tsz); how, or whether, they
feed any reporting feature is not stated in the record.

## Operations (docker/distributed)

Not covered by available material. The system map contains no container images,
orchestration resources, services, or distributed-deployment relationships. The
workspace configuration lists no excluded repositories, aliases, nested
checkouts, ownership overrides, or CI connections.
