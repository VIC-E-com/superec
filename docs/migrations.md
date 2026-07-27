# Migrations

SUPEREC upgrades are explicit transformations, never permissive parsing of a
newer or older semantic contract.

## CLI

```text
superec migrate [--target VERSION] [--output FILE|-] [--report-json] FILE|-
```

The current `0.1.0` registry supports an idempotent `0.1.0 → 0.1.0` validation
and establishes the migration contract. Every later draft that supports
migration must register each supported adjacent step and publish source and
target conformance fixtures.

`--report-json` writes a machine-readable plan and before/after digest report
to stderr so document bytes remain clean on stdout.

## SDK

```go
registry, err := superec.NewMigrationRegistry(steps...)
plan, err := registry.Plan(fromVersion, targetVersion)
output, report, err := registry.Migrate(input, targetVersion)
```

Each `MigrationStep` declares exactly one `From`, one `To`, and an `Apply`
function. A step must:

1. validate the source document using the source version's rules;
2. perform a deterministic transformation;
3. preserve unknown optional namespaced extensions;
4. re-seal integrity under the target rules;
5. return a document accepted by the target conformance suite.

Registries reject ambiguous outgoing steps, missing paths, cycles, invalid
versions, and transformations that do not produce a valid target document.
Released schema directories and fixtures remain immutable so migrations can
always be tested against their original contracts.
