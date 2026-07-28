# Per-fact accuracy matrix (wiki comparison)

| Fact | Claim | Baseline | SUPEREC r1 | SUPEREC r2 |
|---|---|---|---|---|
| F1 | HTTP load testing tool | yes | — | yes |
| F2 | module path github.com/tsenart/vegeta/v12 | yes | yes | yes |
| F3 | Go directive 1.22 | yes | yes | yes |
| F4 | 16 direct dependencies | — | yes | yes |
| F5 | CLI tool AND Go library | yes | yes | yes |
| F6 | constant request rate | yes | — | yes |
| F7 | avoids Coordinated Omission | yes | — | yes |
| F8 | UNIX pipe composability | yes | — | yes |
| F9 | library package at lib/ | yes | — | yes |
| F10 | multiple report formats | yes | — | yes |
| F11 | distributed load testing | yes | yes | yes |
| F12 | static binary distribution | yes | — | yes |
| F13 | targets from stdin | yes | — | yes |
| F14 | rate as requests per second | — | — | yes |
| F15 | Dockerfile / container image | yes | yes | yes |

Totals: baseline 13/15, SUPEREC r1 7/15, SUPEREC r2 15/15.
