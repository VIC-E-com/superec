# Vegeta Wiki

## Overview

Vegeta is a versatile HTTP load testing tool, written in Go, built out of a need to drill HTTP services with a **constant request rate**. It is usable both as a command-line tool and as a Go library (`github.com/tsenart/vegeta/v12/lib`). The project is authored by Tomás Senart and licensed under the MIT License (copyright 2013–2023).

Key design goals stated in the repository:

- CLI designed with UNIX composability in mind (targets in via stdin, results out via stdout, pipes between subcommands).
- Avoids the "Coordinated Omission" problem common in load generators (referenced via README links to pull request #92 and the highscalability.com article).
- Extensive reporting functionality (text, JSON, histogram, HDR plot, HTML plot).
- Simple to use for distributed load testing.
- Easy to install and run (static binary, package managers).

The module is `github.com/tsenart/vegeta/v12` and targets Go 1.22 (per `go.mod`). Both the library and the CLI are versioned with SemVer v2.0.0; after v8.0.0 they are versioned separately. CLI releases are tagged `cli/vMAJOR.MINOR.PATCH`, while library versions are tagged both `lib/vMAJOR.MINOR.PATCH` and `vMAJOR.MINOR.PATCH` (the latter for `go mod` compatibility).

## Features

From the README and source:

- **Constant-rate load generation** with configurable rate (`-rate`), including `0`/`infinity` for "as fast as possible" mode.
- **Command-line tool and Go library** sharing the same engine.
- **Two target formats**: a plain-text `http` format resembling RFC 2616 request lines, and a line-delimited `json` format (defined by `lib/target.schema.json`) for programmatically generated targets.
- **Coordinated-omission avoidance**: latency measurement designed so results aren't skewed by the generator blocking on responses.
- **HTTP/2 support** (`-http2`, default true), **h2c** (HTTP/2 without TLS, `-h2c`), HTTP/1.1 keepalive control.
- **TLS options**: client certificates (`-cert`/`-key`), custom root CAs (`-root-certs`), `-insecure` skip verify, TLS session resumption (`-session-tickets`).
- **Connection controls**: max idle connections per host (`-connections`, default 10000), max connections per host (`-max-connections`), local source address (`-laddr`), unix socket dialing (`-unix-socket`), `-connect-to` address remapping with round-robin, proxy CONNECT headers (`-proxy-header`).
- **DNS controls**: DNS caching with TTL (`-dns-ttl`; 0 = forever, negative = disabled) and custom resolvers (`-resolvers`, non-Windows only).
- **Worker model**: initial workers (`-workers`, default 10) that scale up dynamically to sustain the requested rate, bounded by `-max-workers`.
- **Response body capture limits** (`-max-body`, supports human-friendly sizes like "10 MB"; -1 = no limit).
- **Redirects** control (`-redirects`, default 10; -1 = don't follow but mark success).
- **Streaming/lazy targets** (`-lazy`) for low-memory attacks on dynamically generated target streams.
- **Prometheus exporter** built into the attack command (`-prometheus-addr`).
- **Profiling** of the CLI itself (`-profile cpu,heap`) and CPU count control (`-cpus`).
- **Multiple result encodings**: Gob (binary default), JSON, CSV; the `encode` command converts between them.
- **Report types**: text, json, hist (with custom buckets), hdrplot (for hdrhistogram.github.io), plus an interactive HTML `plot`.

## Architecture

The repository is organized as a thin CLI front-end (package `main` at the repo root) over a reusable library (`lib/`, package `vegeta`).

### Top-level layout

- `main.go` — entry point. Registers the subcommands `attack`, `report`, `plot`, `encode`, and `dump` (deprecated, returns an error pointing to `encode`). Handles global flags `-cpus` (sets `runtime.GOMAXPROCS`), `-profile` (writes `cpu.pprof`/`heap.pprof` via `runtime/pprof`), and `-version`. Version, commit and build date are injected at link time via `-ldflags -X` (see `Makefile`).
- `attack.go`, `report.go`, `plot.go`, `encode.go`, `dump.go` — CLI subcommand implementations. `attack_nonwindows.go`/`attack_windows.go` and `report_nonwindows.go`/`report_windows.go` hold OS-specific bits (e.g. the `-resolvers` DNS flag is non-Windows only).
- `flags.go`, `file.go` — flag parsing helpers and file handling utilities.
- `lib/` — the core library (see below).
- `internal/` — internal packages: `internal/cmd/jsonschema` (generates `lib/target.schema.json` from the `Target` type) and `internal/resolver` (custom DNS resolver support).
- `scripts/load-ramping/` — auxiliary scripts.
- `Dockerfile`, `Makefile` — build machinery (see Installation & build).

### Library (`lib/`)

- `attack.go` — the `Attacker` type wraps an `http.Client` plus a `net.Dialer`. `NewAttacker` accepts functional options (`Workers`, `MaxWorkers`, `Connections`, `MaxConnections`, `Redirects`, `Timeout`, `TLSConfig`, `LocalAddr`, `KeepAlive`, `ChunkedBody`, `MaxBody`, `UnixSocket`, `SessionTickets`, `Client`, `ProxyHeader`, `ConnectTo`, `DNSCaching`, etc.). Defaults include: 10 initial workers, unbounded max workers (`math.MaxUint64`), 30s timeout, 10 redirects, 10000 idle connections per host, and no response-body limit (`-1`). `DNSCaching` uses `github.com/rs/dnscache` with a refresh goroutine when TTL > 0, and dials one random IP per IP family concurrently, first success wins. `ConnectTo` wraps the dialer to remap `addr:port` pairs with round-robin across multiple destinations.
- `pacer.go` — the `Pacer` interface (`Pace(elapsed, hits) (wait, stop)` and `Rate(elapsed)`) defines hit scheduling. `ConstantPacer` (aliased as `Rate` for backwards compatibility) computes sleep time so that the *expected* number of hits for the elapsed time is maintained — if the attack falls behind it fires immediately rather than skipping, which is the mechanism that avoids coordinated omission. A `SinePacer` models sinusoidally varying rates (`R = M + A·sin(O + (2π/P)t)`), with named offsets `MeanUp`, `Peak`, `MeanDown`, `Trough`.
- `targets.go` — `Target` (`Method`, `URL`, `Body`, `Header`) is an HTTP request blueprint; `Targeter` functions produce targets. Includes eager and lazy readers for the `http` and `json` formats; `TargetFormats` enumerates the supported formats. A JSON schema for the json format is generated into `target.schema.json` via `go:generate`.
- `results.go` — `Result` records a single hit (attack name, sequence, status code, timestamp, latency, bytes in/out, error, body, method, URL, headers). Provides `Decoder`/`Encoder` machinery for Gob, JSON, and CSV, with `DecoderFor` auto-detecting the encoding of an input stream. JSON (un)marshalling uses generated `easyjson` code (`results_easyjson.go`).
- `metrics.go` — `Metrics` aggregates results: latency percentiles (computed with `github.com/influxdata/tdigest`), bytes in/out, earliest/latest/end timestamps, duration, wait, request count, rate, throughput, success ratio (2xx/3xx counted as success), status code histogram, and a unique error set.
- `histogram.go` — bucketed histogram support for `hist[buckets]` reports.
- `reporters.go` — the `Report` interface (`Add(*Result)`, optional `Close()`), the `Reporter` function type, and concrete reporters: text, JSON metrics, histogram text, and HDR-plot format.
- `lib/plot/` — the HTML time-series plot generator; embeds its JS/HTML assets (via `vfsgen`-generated `assets.go`/`embed.go`) and downsamples series above a threshold using LTTB (`lib/lttb`, wrapping `github.com/dgryski/go-lttb`).
- `lib/prom/` — the Prometheus exporter used by `attack -prometheus-addr`; also ships `grafana.json`, a sample Grafana dashboard.

### Data flow

`targets (stdin/file) → attack → Result stream (Gob by default, stdout/file) → report | plot | encode`. Each stage is a separate process connected by pipes, which is what makes distributed and composable usage natural. `report` and `plot` accept multiple result files, reading and merging them ordered by timestamp.

## Core concepts

- **Target** — an HTTP request blueprint: method, URL, optional body and headers. Two input formats: `http` (hand-writable, `#` comments, `@file` body references) and `json` (one JSON object per line, body base64-encoded; schema in `lib/target.schema.json`).
- **Targeter** — a function/generator that yields targets, enabling dynamic target streams (e.g. via `jq` piped into `vegeta attack -format=json -lazy`).
- **Rate / Pacer** — the attack schedule. `Rate{Freq, Per}` (e.g. `50/1s`) is a constant pacer; `0` or `infinity` means send as fast as possible (combine with `-max-workers` to model a fixed pool of serial concurrent users).
- **Attacker & workers** — an `Attacker` starts with `-workers` goroutines and spawns more on demand (up to `-max-workers`) to sustain the requested rate despite slow responses.
- **Result** — per-request record: timestamp, latency (time until the response, including up to `-max-body` bytes of body, is read), status code, bytes in/out, error, sequence number. Status code `0` means the request failed to be sent.
- **Success** — a response counts as successful if it didn't error and the status code is ≥ 200 and < 400.
- **Metrics** — streaming aggregation of results: latency min/mean/p50/p90/p95/p99/max, bytes, rate (requests over the attack period), throughput (successful requests over the total period), success ratio, status codes, and the unique error set. Duration is decomposed into `attack` (issuing requests) + `wait` (waiting for the last responses).
- **Encodings** — Gob (binary, default output of `attack`), JSON, CSV (12 columns: unix-nano timestamp, status, latency ns, bytes out, bytes in, error, base64 body, attack name, seq, method, URL, base64 headers; no header row).

## CLI usage

General form: `vegeta [global flags] <command> [command flags]`.

Global flags: `-cpus` (default: all), `-profile` (`cpu`, `heap`), `-version`.

### attack

```console
echo "GET http://localhost/" | vegeta attack -duration=5s | tee results.bin | vegeta report
```

Important flags (full list in `vegeta -h`): `-targets` (default stdin), `-format` (`http`|`json`), `-rate` (default `50/1s`), `-duration` (0 = forever), `-workers` (default 10), `-max-workers`, `-connections` (default 10000), `-max-connections`, `-timeout` (default 30s; 0 disables), `-redirects` (default 10; -1 = no follow but success), `-body`, `-chunked`, `-header` (repeatable), `-cert`, `-key`, `-root-certs`, `-insecure`, `-session-tickets`, `-http2` (default true), `-h2c`, `-keepalive` (default true), `-laddr`, `-unix-socket`, `-connect-to`, `-proxy-header`, `-dns-ttl`, `-resolvers` (non-Windows), `-max-body` (-1 = no limit), `-lazy`, `-name`, `-output` (default stdout), `-prometheus-addr`.

### report

```console
vegeta report [-type=text|json|hist[buckets]|hdrplot] [-buckets='[0,1ms,10ms]'] [-every=100ms] [-output=file] [file...]
```

- `text` (default): Requests / Duration / Latencies / Bytes In / Bytes Out / Success / Status Codes / Error Set.
- `json`: machine-readable `Metrics`; duration fields in nanoseconds; `buckets` only when `-buckets` given.
- `hist[0,2ms,4ms,6ms]`: text histogram with `#` bars; bucket upper bounds non-inclusive.
- `hdrplot`: output plottable at hdrhistogram.github.io/plotFiles.html.
- `-every` writes incremental reports at the given interval; multiple input files are merged sorted by timestamp.

### encode

```console
cat results.gob | vegeta encode [-to=json|gob|csv] [-output=file] [file...]
```

Converts between encodings; input encoding per file is auto-detected. Useful with `jq` for result post-processing (e.g. stripping bodies then re-encoding to Gob).

### plot

```console
cat results.bin | vegeta plot [-title="Vegeta Plot"] [-threshold=4000] > plot.html
```

Emits a self-contained interactive HTML page: X = elapsed seconds since earliest attack, Y = latency in ms; click-drag to zoom, double-click to zoom out, configurable moving-average window. Series with more than `-threshold` points are downsampled. Accepts multiple result files to overlay attacks (e.g. `-name=50qps` vs `-name=100qps`).

### dump

Deprecated; the command now just errors out and points to `vegeta encode`.

### Generated targets example

```console
jq -ncM 'while(true; .+1) | {method: "POST", url: "http://:6060", body: {id: .} | @base64 }' | \
  vegeta attack -rate=50/s -lazy -format=json -duration=30s | tee results.bin | vegeta report
```

## Library usage

Import path: `vegeta "github.com/tsenart/vegeta/v12/lib"` (library docs on pkg.go.dev). Since `lib/v9.0.0` the library is versioned independently of the CLI under SemVer.

```go
package main

import (
	"fmt"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func main() {
	rate := vegeta.Rate{Freq: 100, Per: time.Second}
	duration := 4 * time.Second
	targeter := vegeta.NewStaticTargeter(vegeta.Target{
		Method: "GET",
		URL:    "http://localhost:9100/",
	})
	attacker := vegeta.NewAttacker()

	var metrics vegeta.Metrics
	for res := range attacker.Attack(targeter, rate, duration, "Big Bang!") {
		metrics.Add(res)
	}
	metrics.Close()

	fmt.Printf("99th percentile: %s\n", metrics.Latencies.P99)
}
```

Key API surface:

- `vegeta.NewAttacker(opts ...func(*Attacker))` with functional options (`Workers`, `MaxWorkers`, `Connections`, `MaxConnections`, `Timeout`, `Redirects`, `TLSConfig`, `KeepAlive`, `ChunkedBody`, `MaxBody`, `UnixSocket`, `SessionTickets`, `Client`, `ProxyHeader`, `ConnectTo`, `DNSCaching`, ...).
- `Attacker.Attack(targeter, pacer, duration, name)` returns a channel of `*Result`; `Attacker.Stop()` stops an ongoing attack.
- `Targeter` producers: `NewStaticTargeter`, plus readers for the `http`/`json` formats (`NewEagerTargeter` / lazy variants from an `io.Reader`).
- `Pacer` implementations: `ConstantPacer`/`Rate`, `SinePacer`, and `PacerFunc` for custom schedules.
- Aggregation & reporting: `Metrics`, `Histogram`, `Results`, and `Reporter` constructors (`NewTextReporter`, `NewJSONReporter`, `NewHistogramReporter`, `NewHDRHistogramPlotReporter`).
- Encoders/decoders: `NewEncoder`, `NewGobEncoder`/`NewJSONEncoder`/`NewCSVEncoder`, and `DecoderFor` for auto-detection.

### Library limitations (from README)

There is an upper bound on the sustainable rate per machine: possibly CPU bound (unlikely), memory bound (more likely), or limited by OS resource limits — notably file descriptors (`ulimit -n`) and processes/threads (`ulimit -u`), which should be raised for high-rate attacks.

## Installation & build

### Pre-compiled binaries

Download static executables from the GitHub releases page.

### Package managers

- macOS (Homebrew): `brew update && brew install vegeta`
- macOS (MacPorts): `port install vegeta`
- Arch Linux: `pacman -S vegeta`
- FreeBSD: `pkg install vegeta`

### From source

```console
git clone https://github.com/tsenart/vegeta
cd vegeta
make vegeta
mv vegeta ~/bin   # or elsewhere on PATH
```

The `Makefile`:

- `make generate` installs `easyjson` and `vfsgen` and runs `go generate ./...` (regenerates JSON marshalling code, the target JSON schema, and embedded plot assets).
- `make vegeta` (depends on `generate`) builds a static binary with `CGO_ENABLED=0 go build -tags=netgo` and injects `main.Version`, `main.Commit`, `main.Date` from git via `-ldflags -X`.

The module requires Go 1.22 (`go.mod`). Notable dependencies include `golang.org/x/net` (HTTP/2), `github.com/rs/dnscache`, `github.com/influxdata/tdigest` (latency percentiles), `github.com/mailru/easyjson`, `github.com/miekg/dns`, `github.com/prometheus/client_golang`, and `pgregory.net/rapid` (property-based tests).

## Reporting

Result processing is decoupled from attacking: `attack` streams encoded `Result`s; downstream tools aggregate them.

- **`report -type=text`** — summary table: request totals/rate/throughput; duration split into total/attack/wait; latency min/mean/p50/p95/p99/max; bytes in/out totals and means; success ratio; status-code histogram; and the unique error set (a status code of `0` means the request never got sent).
- **`report -type=json`** — the full `Metrics` struct as JSON; durations in nanoseconds; optional `buckets` histogram.
- **`report -type=hist[...]`** — ASCII histogram over custom buckets.
- **`report -type=hdrplot`** — percentile table for HdrHistogram's online plotter.
- **`plot`** — interactive HTML latency time series with LTTB downsampling (threshold default 4000 points).
- **`encode`** — transcode results between gob/json/csv for use with other tools (e.g. `jq`).
- **Real-time terminal analysis** — README shows piping `vegeta encode` JSON into `jaggr` + `jplot` for live rps/latency/bytes plots in iTerm.

### Prometheus support

`vegeta attack -prometheus-addr=0.0.0.0:8880` exposes a Prometheus HTTP endpoint for the lifespan of the attack. Exported metrics (labeled by url, method, status; failures also by message):

- `request_bytes_in`, `request_bytes_out` — byte counters,
- `request_seconds` — latency histogram and counters,
- `request_fail_count` — failure counter.

A sample Grafana dashboard ships at `lib/prom/grafana.json`. Documented limitations: Prometheus assigns scrape-time (not result-time) timestamps; scrape configuration is out-of-band; and an attack may finish before Prometheus scrapes the final observations (remote-write integration is tracked as the proper fix; pushgateway was rejected, per the linked PR discussion).

## Operations (docker/distributed)

### Docker

The root `Dockerfile` is a two-stage build:

1. `golang:1.20-alpine3.18` builder: installs `make build-base git`, downloads modules (go.mod/go.sum cached layer), copies the source, runs `make generate` and `make vegeta`.
2. `alpine:3.18.0` runtime: copies only the static `vegeta` binary to `/bin/vegeta` with `ENTRYPOINT ["vegeta"]`.

So `docker build -t vegeta .` then `docker run vegeta attack ...` works like the native CLI. (Image publishing/registry details: not covered by available material.)

### Distributed load testing

When a single machine's limits (open files, memory, CPU, bandwidth) cap the attack rate, split the rate across machines. The README's recipe for 60k rps across 3 machines:

1. Raise `ulimit` for file descriptors and processes on each machine.
2. Divide the target rate by the machine count and launch with `pdsh`:

   ```console
   PDSH_RCMD_TYPE=ssh pdsh -b -w '10.0.1.1,10.0.2.1,10.0.3.1' \
     'echo "GET http://target/" | vegeta attack -rate=20000 -duration=60s > result.bin'
   ```

3. Gather result files (`scp` per machine) and report over all of them at once — `vegeta report *.bin` merges files sorted by timestamp.

Alternatively, run every instance with `-prometheus-addr` and scrape all of them from one Prometheus server to aggregate distributed results (see Prometheus Support above; note its timestamp-accuracy caveats).

### Tuning checklist (from README)

- Raise `ulimit -n` (file descriptors) and `ulimit -u` (processes/threads).
- Tune `-workers`/`-max-workers` and `-connections`/`-max-connections` for the target rate.
- Use `-rate=0` with a bounded `-max-workers` to emulate a fixed number of concurrent users issuing requests serially; beware unbounded workers with infinite rate can exhaust resources and crash the process.
