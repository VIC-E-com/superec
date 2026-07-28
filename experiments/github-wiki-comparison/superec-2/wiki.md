# Vegeta Wiki

> This wiki was generated exclusively from the enriched SUPEREC system map of
> `github.com/tsenart/vegeta/v12` (digest `sha256:49c50a9e…73f874d`) and its
> derived projections (context pack and OKF bundle). Where the available
> material does not cover a topic, that is stated explicitly.

## Overview

**Vegeta** is a versatile HTTP load testing tool built to drill HTTP services
with a **constant request rate**. It is delivered both as a **command line
tool** and as a **Go library**, under the Go module
`github.com/tsenart/vegeta/v12`.

Its stated design properties are:

- **Avoids Coordinated Omission** — it measures latency honestly under a
  constant load instead of pausing and thereby hiding queueing delay.
- **UNIX pipe composability** — the CLI subcommands are composed over
  stdin/stdout pipes.
- **Distributed load testing** — listed as a design property of the system.
- **Static binary** — the tool ships as a static binary.

The system map accounts for 41 resources and 41 relationships: 1 system
("Vegeta"), 1 repository, 2 build units (CLI and library), 1 Go toolchain
(1.22), and 36 Go module dependencies.

## Features

Facts recorded in the system map:

- **Constant request rate attack engine** with a guarantee of a constant
  request rate **without Coordinated Omission** (library guarantee).
- **Four CLI subcommands**: `attack`, `encode`, `report`, and `dump`,
  composed over stdin/stdout pipes.
- **Multiple report formats**: text, JSON, histogram, and plot reporters over
  computed metrics.
- **Dual usage modes**: command line tool and embeddable Go library for
  programmatic load testing.
- **Distributed load testing** (design attribute; operational details are not
  covered by available material).
- **Static binary** distribution.

Any finer-grained feature list (individual CLI flags, target file formats,
rate syntax, etc.) is not covered by available material.

## Architecture

The repository `github.com/tsenart/vegeta/v12` contains three mapped nodes:

```
repository github.com/tsenart/vegeta/v12
├── contains → system "Vegeta"                    [observed, evidence README.md]
├── contains → build-unit "vegeta CLI"            [observed, evidence README.md]
├── contains → build-unit "vegeta library"        [observed, evidence README.md]
├── depends-on → toolchain "go" 1.22              [declared, evidence go.mod, go.sum]
└── depends-on → 36 golang packages               [16 resolved/direct, 20 inherited/indirect]

build-unit "vegeta CLI" --depends-on--> build-unit "vegeta library"
    [declared, module scope, evidence main.go, comment: "the CLI composes the library"]
```

- **vegeta CLI** — entrypoint `main.go` at the repository root. Implements the
  `attack`, `encode`, `report`, and `dump` subcommands composed over
  stdin/stdout pipes. It depends on the library build unit ("the CLI composes
  the library").
- **vegeta library** — a Go package at `lib/` (import path
  `github.com/tsenart/vegeta/v12/lib`) providing programmatic load testing.
  All attack execution, rate control, and metrics computation live here; the
  CLI is a thin composition layer on top.

### Dependency profile

The repository depends on the Go 1.22 toolchain and 36 modules pinned in
`go.mod`/`go.sum`. The 16 direct (resolved) dependencies are:

| Module | Pinned version |
|---|---|
| github.com/streadway/quantile | v0.0.0-20220407130108-4246515d968d |
| github.com/dgryski/go-lttb | v0.0.0-20230207170358-f8fc36cdbff1 |
| github.com/tsenart/go-tsz | v0.0.0-20180814235614-0bd30b3df1c3 |
| pgregory.net/rapid | v1.1.0 |
| github.com/c2h5oh/datasize | v0.0.0-20231215233829-aa82cc1e6500 |
| github.com/miekg/dns | v1.1.61 |
| github.com/dgryski/go-gk | v0.0.0-20200319235926-a69029f61654 |
| github.com/influxdata/tdigest | v0.0.1 |
| github.com/prometheus/prometheus | v0.53.1 |
| github.com/google/go-cmp | v0.6.0 |
| github.com/bmizerany/perks | v0.0.0-20230307044200-03f9df79da1e |
| github.com/mailru/easyjson | v0.7.7 |
| github.com/prometheus/client_golang | v1.19.1 |
| github.com/alecthomas/jsonschema | v0.0.0-20220216202328-9eeeec9d044b |
| github.com/rs/dnscache | v0.0.0-20230804202142-fc85eb664529 |
| golang.org/x/net | v0.27.0 |

The remaining 20 modules (e.g. `golang.org/x/sys`, `golang.org/x/text`,
`google.golang.org/protobuf`, `github.com/prometheus/common`,
`github.com/beorn7/perks`, `github.com/pkg/errors`) are inherited (indirect)
dependencies. The exact role each dependency plays in the codebase is not
covered by available material.

## Core concepts

The library exposes these documented concepts:

- **Rate** — the requested load expressed in requests per second.
- **Attacker** — the component that executes the attack at the given rate.
- **Targeter** — supplies the HTTP targets to attack.
- **Metrics** — the computed attack metrics that reporters render.

The central behavioral guarantee is a **constant request rate without
Coordinated Omission**: the attacker sustains the configured rate and measures
true service latency rather than coordinating with the system under test.

## CLI usage

The CLI (`vegeta`) provides four subcommands that are composed over
stdin/stdout pipes:

- **`attack`** — runs the load attack.
- **`encode`** — encodes attack results.
- **`report`** — renders reports from encoded results.
- **`dump`** — dumps result data.

Because the subcommands communicate through pipes, a typical workflow chains
them (attack output piped into report or encode), in line with the UNIX pipe
composability design property. The CLI's entrypoint is `main.go` at the
repository root, and it composes the library build unit for all execution.

Exact flags, arguments, and example invocations for each subcommand are not
covered by available material.

## Library usage

The library is a Go package located at `lib/`, imported as:

```go
import "github.com/tsenart/vegeta/v12/lib"
```

It is intended for **programmatic load testing**: you configure a **Rate**
(requests per second), supply a **Targeter**, and run an **Attacker** that
executes the attack and yields results from which **Metrics** are computed.
The library guarantees a constant request rate without Coordinated Omission.
Reporters for text, JSON, histogram, and plot output operate over the computed
metrics.

Concrete API signatures and code examples are not covered by available
material.

## Installation & build

- **Toolchain**: the module declares Go **1.22** (evidence: `go.mod`,
  `go.sum`).
- **Module path**: `github.com/tsenart/vegeta/v12`; a source build compiles
  from this module, with the CLI entrypoint `main.go` at the repository root.
- **Distribution channels** (recorded for the CLI build unit):
  - static pre-compiled binaries
  - Homebrew
  - MacPorts
  - pacman
  - pkg
  - source build

Exact install commands per channel are not covered by available material.

## Reporting

The library computes metrics from attack results and provides **four reporter
types**:

- **text** reporter
- **JSON** reporter
- **histogram** reporter
- **plot** reporter

All reporters operate over the computed metrics. On the CLI, reporting is
reached through the `report` subcommand (and result encoding through
`encode`), which consume attack output via stdin. Field-level details of each
report format are not covered by available material.

## Operations (docker/distributed)

- **Docker**: the CLI build unit records that a **Dockerfile builds a runnable
  image**. Image name, registry, and build/run commands are not covered by
  available material.
- **Distributed load testing**: listed as a design property of the Vegeta
  system. The mechanism for coordinating distributed attackers is not covered
  by available material.
- **Static binary**: the CLI ships as a static binary, simplifying deployment
  to load-generating hosts.

---

### Provenance note

This wiki is derived from a sealed SUPEREC document produced by
`superec export golang dev`. The map carries one resolved finding
(`finding:enrichment:product-semantics`, severity info): the lockfile exporter
maps build reality only, and purpose/feature/CLI/library semantics were added
by review with `README.md` citations (enrichment round 2). Evidence sources
used by the map are `README.md`, `main.go`, `go.mod`, and `go.sum`.
