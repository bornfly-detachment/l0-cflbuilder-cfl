# CFLbuilder-L0

`CFLbuilder-L0` is the cold-start workspace for turning L0 CFL construction
rules into deterministic executable checks.

Markdown records intent, but it is not control. A rule becomes part of the CFL
construction constitution only when `cflbuilder-l0 verify` can reject violations.

This builder is only for L0 CFL construction. L1 and L2 CFL builders have
different logical constitutions and must not reuse this builder as their
construction authority.

## Current Cold Start

The first executable material is the early PRVS Go CFL code pulled from GitHub:

- `cold-start/prvs/p-cfl`
- `cold-start/prvs/r-cfl`
- `cold-start/prvs/value-cfl`
- `cold-start/prvs/s-cfl`
- `cold-start/value/value-layer-classifier-cfl`

`value-layer-classifier-cfl` is the Value CFL used here only for three-layer
information classification: L0, L1, and L2 with Pattern/Relation evidence.

## Verify

```bash
go run . verify
```

Current constitutional checks:

- the internal Relation executor must execute `Relation/cfl/dependencies.json`;
- CFLbuilder-L0 owns its Agent-loop; model calls must go through `l0-model-api-cfl`;
- PRVS dependencies are defined by Relation, not hardcoded external harnesses;
- June 2026 PRVSE/L2-L0 authority sources from `egonetics-desktop-runtime/docs`
  and the canonical Relation nature definition must be declared as source constraints;
- `Relation/pattern.md` must preserve the three required Relation classes:
  `cfl_dependency`, spacetime `data_lineage`, and L2 `rooted_in_human_original`;
- L0 backend construction must declare the three infrastructure CFLs:
  `postgres-state-cfl`, `nats-jetstream-cfl`, and `openfga-relation-auth-cfl`;
- the backend construction surface must preserve the UX human-words to AI to
  controlled SQL to PostgreSQL to Pattern-grounded Relation projection loop;
- every Markdown file under this workspace is at most 200 lines;
- every `pattern.md` core value is at most 100 characters;
- every L0 builder source `.go`, `.json`, and `.md` surface is checked through
  the three-layer information classifier interface backed by `value-layer-classifier-cfl`;
- L2 content must stay at or below 30% per checked file;
- files with L2 content must explicitly mark subjective L2 information;
- human-origin input evidence must preserve raw text plus source, timestamp, and
  who/when/where/what/why;
- CFLbuilder-L0 itself has Pattern, Relation, Value, State, and Evolution directories;
- each PRVSE directory has `pattern.md`;
- each second-level CFL directory has same-name Markdown;
- construction Value rules are reached through the Relation dependency flow;
- required construction constitution files exist;
- PRVS cold-start repositories exist;
- each cold-start repository points to its expected GitHub origin;
- upstream source-constraint documents still exist.

More CFL construction rules should be added to `rules/constitution.json` first,
then enforced by code.

When verification finds problems, CFLbuilder-L0 writes all of them to
`Relation/cfl/inbox-checklist.json` and exits successfully as a feedback
transport. It does not edit the target CFL. A failed check is communication
feedback, not authority to mutate another CFL.
