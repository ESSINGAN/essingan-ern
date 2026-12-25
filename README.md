# essingan-ern — the ERN and ERI library of ESSINGAN

**One library for every service, the CLI and the console** (ADR-0051 D12, register D70). It is a Go module and a TypeScript package, and both run **the same test vectors**.

- **Owners:** Gébril (Go, lot L3), Eric (TypeScript). **Reviewers:** Rykiel (IAM, first consumer), the CTO office.
- **Specification:** corpus Doc 73-01 (ERN v2) and ADR-0051 (D1 to D12).

## What it does

| Function | Rule |
|---|---|
| **Build and parse** | `ern:<partition>:<service>:<location>:<account>:<resource-path>` and the eleven patterns E1–E11 (E11, the Spoke with its home as location: ADR-0051 D14) |
| **Validate** | Partition `essingan`, `essingan-staging`, `essingan-dev` or `essingan-<id>` (D11). Service from the closed namespace list (Doc 73-01 §5, with `clavis` and `officina` of ADR-0051 D13, `limen`, `custos`, `statio` and `sce` of ADR-0051 D15, and `partner` and `partnerprogram` of ADR-0086, proposed), generated from the Tabula registry (`registry/`). Location `<provider>-<region>`, the provider from the **open registry** (D7), given as data, never hard-coded. Account: 12 digits |
| **Match** (policies only) | `*` and `?` inside one component or segment. `**` for any number of whole segments, only as the last element of a resource path (D10) |
| **Create ERIs** | `<prefix>-` + the first 16 characters of a ULID, lowercased (10 of time, 6 of entropy). Time-sortable. A collision is caught by the owner's unique constraint and retried (D10) |

## The partition

**What it is.** The partition is the first field of an ERN (`ern:<partition>:…`). It names a sovereign trust domain: the global ESSINGAN Hub is `essingan`, and a franchise Hub, run by someone else under its own authority, gets its own `essingan-<id>`. Names from two partitions never refer to the same resource.

**Where it will come from (proposed).** Each Hub gets one source of truth for its partition, `global.partition` in its deploy values (essingan-services-deploy, a separate PR). The deploy will render it as the environment variable `ESSINGAN_PARTITION` into every service's container; a service then calls `ern.FromEnv()` once at startup and stops if it fails, and the builders use `ern.Partition()`. Until then, nothing renders the variable: a service must not call `ern.FromEnv()` before its deploy provides it. Today every Hub's services build ERNs with `essingan`, so no ERN changes; moving a Hub to another partition later becomes a change of one value.

**Transition.** While a service has not been updated to call `ern.FromEnv()`, `ern.Partition()` falls back to `essingan` and logs one warning per process. This fallback, and the deprecated `ern.DefaultPartition`, will be removed once every service configures the partition. The proposal is the PENDING register entry "One source of truth for the ERN partition" (21 Dec 2026), not yet decided.

## Layout (to build)

```
go/            Go module  github.com/ESSINGAN/essingan-ern/go
ts/            TypeScript package  @essingan/ern
testdata/      vectors.json — the single source of the cases both languages run
registry/      Tabula's public registry: namespaces, resource types, ERI prefixes, patterns, lifecycle (ADR-0088, accepted 25 Dec 2026)
```

## Rules

- **A namespace, a resource type or an ERI prefix is added to `registry/` first,** then `cd registry/tool && go run . generate` (see `registry/README.md`). The namespace list in `go/` is generated, never edited.
- **A case is added to `testdata/vectors.json` first,** then both implementations pass it in CI.
- **No service keeps its own copy after M1.** IAM's `facade/internal/ern` (essingan-iam #129) seeds this repository; Gébril reconciles it with his own implementation through the vectors.
- Every PR carries the integration sheet (corpus Doc 73-15).
