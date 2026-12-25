# Tabula: the public registry

Tabula is ESSINGAN's ontology standard and its registry (ADR-0088, accepted 25 Dec 2026). This folder holds its **public core**:
what every service, the CLI and the console need to name a resource. The private extension (relations, events,
access levels, labels) lives with the API contracts; the corpus keeps its own graph.

| File | Holds |
|---|---|
| `tabula.yaml` | The registry version, the partitions, the ERN patterns E1 to E11, the shared shapes (operation, approval) |
| `namespaces.yaml` | The closed list of service namespaces, each with its owner, planes and status |
| `resource-types.yaml` | Every resource type: its namespace, ERI prefix (current, legacy, proposed), patterns, parent, lifecycle |
| `lifecycle.yaml` | The seven shared states and the per-type phase profiles mapped onto them |
| `prefix-exceptions.yaml` | The ERI prefixes still held by more than one type, each to settle; the list only shrinks |
| `attributes.yaml` | The attribute sets: closed vocabularies several types carry, with their values, defaults, labels and retired names (the workload profile, ADR-0102) |
| `schema/tabula.cue` | The shape of each file |
| `tool/` | `tabula check` and `tabula generate`, a Go module of its own so the library keeps no dependency |
| `dist/` | Generated: `tabula.json` (the whole registry) and `namespaces.cue` (for brick manifests) |

`go/registry_gen.go` is generated too: the library's namespace list and its table of resource types.

## Statuses

`active` is decided. `provisional` is in the library ahead of its decision, behind a feature flag. `proposed` is
written in a proposed decision: the library refuses a proposed namespace, and a proposed prefix is never minted.
`deprecated` is kept for ever and never reused with another meaning. An entry is never more decided than its namespace.

## Adding a type or a namespace

1. Edit the YAML, citing the decision in `introduced_by`. A new namespace also needs an ADR-0051 amendment, in the same
   pull-request pair. A new type or prefix is approved by the data architect; the ERN library owner reviews the prefix.
2. Run, from `registry/tool`:

   ```
   go run . generate   # writes go/registry_gen.go and dist/
   go run . check      # TAB-01 to TAB-13
   go test ./...
   ```

3. Check the shape of each file:

   ```
   cue vet -c registry/schema/tabula.cue registry/resource-types.yaml -d '#ResourceTypes'
   ```

   (`#Tabula`, `#Namespaces`, `#ResourceTypes`, `#Lifecycle`, `#PrefixExceptions`, `#AttributeSets`, one file at a
   time.)

## Checks

| Rule | Checks |
|---|---|
| TAB-01 | The six files decode, with no unknown field; the version is MAJOR.MINOR.PATCH |
| TAB-02 | Namespaces are unique lowercase tokens with a status, a plane and a decision |
| TAB-03 | A type's namespace is registered, and the type is not more decided than it |
| TAB-04 | A type is listed once, in kebab-case, with a decision |
| TAB-05 | The identifier form and the prefix agree; a pending prefix is a recorded finding |
| TAB-06 | Patterns are declared; a sub-resource (E8) names a registered parent |
| TAB-07 | A current prefix belongs to one type or to one shared shape; a proposed prefix is free |
| TAB-08 | Every prefix clash is a listed exception, and every exception still clashes |
| TAB-09 | The shared states are ADR-0057 D3's; every phase maps onto one of them |
| TAB-10 | An attachment joins registered types |
| TAB-11 | An example names the type's namespace and ends on `<type>/<prefix>-…`; findings are `TAB-Fnn: …` |
| TAB-12 | The generated files are up to date |
| TAB-13 | An attribute set is versioned and carried by registered types; its attributes are unique and typed, an enum has closed values and a valid default, a code or an ERN has a pattern; labels are unique valid keys under the set's domain; a retired name is never reused, and a merged one names where it went |

The library's tests also parse every example that carries no finding, and check that the shared vectors only use
registered types and prefixes.

## Attribute sets

An attribute set is a closed vocabulary, not a resource type: it has no ERN and no prefix. The registry names its
attributes, values, defaults and Kubernetes labels (the label value is the enum value in lower-kebab-case); what each
one drives (rules, inference steps, admission checks) is the private extension's. The first set is the workload
profile 0.2.0 (ADR-0102, accepted 25 Dec 2026; Doc 83 annex A), carried by Veloce components, IAM agents and service
accounts and STIF governance bindings. A retired attribute stays listed with its fate (merged, observed, dropped) so
that a decoder refuses it and nobody reuses the name.

## Known findings

A type that the library cannot name yet as decided carries a `known_issue` (`TAB-Fnn`). Each one is a gap to close,
not a rule to keep: when it is closed, the finding goes and the example parses.

## Versions

The registry follows SemVer. A minor version adds; a major version follows a deprecation. Contracts will pin the
version they were checked against.
