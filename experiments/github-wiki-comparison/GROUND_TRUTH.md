# Ground truth — tsenart/vegeta (factual checklist for wiki scoring)

Every fact below is verifiable in the repository. A wiki earns one point per
fact stated correctly; a contradiction costs one point.

| # | Fact | Detection pattern (case-insensitive) |
|---|---|---|
| F1 | Vegeta is an HTTP load testing tool | `http load test` |
| F2 | Module path is `github.com/tsenart/vegeta/v12` | `tsenart/vegeta/v12` |
| F3 | Go directive is 1.22 | `go 1.22` or `Go 1.22` |
| F4 | 16 direct dependencies | `16` near "direct" or dependency table |
| F5 | Usable as CLI tool AND Go library | `library` AND `command line` or `cli` |
| F6 | Design goal: constant request rate | `constant request rate` or `constant rate` |
| F7 | Avoids Coordinated Omission | `coordinated omission` |
| F8 | CLI follows UNIX pipe composability (attack/encode/report/dump) | `attack` AND `report` AND `dump`/`encode` |
| F9 | Library lives in `lib/` (import path .../vegeta/v12/lib) | `/lib` import or `lib/` package |
| F10 | Multiple reporting formats (text, JSON, histogram, plot) | `json` AND `histogram` or `plot` |
| F11 | Supports distributed load testing | `distributed` |
| F12 | Distributed as a static binary | `static binary` or `static` |
| F13 | Attack targets come from stdin (UNIX style) | `stdin` |
| F14 | Request rate is requests per second | `requests per second` or `rate` |
| F15 | Ships a Dockerfile / container image | `docker` |

Maximum score: 15.
