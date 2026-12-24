# ADR 0010: A producer may run after a generator that reads what it writes (A6)

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-24 |
| Roadmap item | Amends ADR 0009 (A5) |
| Deciders | Claude, on epistemer's standing word to take the defaults of the packages' designs |

## Context

An app moved its business packages and its program into one Go module. Its
settings' producer and `handlers gen` now type-check the package that holds
the models, and with it every business package. After a new query or enum,
`genx` failed: the producers ran before the models' generators.

A5's `after` covers three of the four generators that write into that package.
The fourth is i18n's `labels`, which writes the keys that the enums and views
use. It reads the settings' own labels too, so it can't run before them.

## Options

- **a. Two runs of genx**, the first with the producers doing nothing. It
  works today, and each app has to find and spell it out itself.
- **b. Split i18n's generator** into one for each writer of labels. Rejected:
  the generator would know who writes them, which `labels/v1` is there to avoid.
- **c. Render the generator twice** (chosen): before the producer, over what
  there is, and in its own place. Generators are data and render in
  milliseconds; nothing outside genx can see that one ran twice.
- **d. A new key** for this (`before: partly`). Rejected: the app's author
  wants "after the models' code is whole", which `after` says. What decides
  whether a generator runs twice can be read off the graph.

## Decision

`plan.Loosen` takes such an `after` out of the graph and gives the producer
the other writers to wait for. It decides on the graph as the manifest has it,
so two producers that name the same generator don't wait for each other: the
manifest's order holds, and the second sees the first's files. The run renders
the generator over a copy of its state, so the first pass claims no path and
records no domain file.

A generator with nothing to read before the producer stays a cycle, since an
`after` that does nothing would hide a mistake.

## Consequences

- Manifests that worked before run exactly as before.
- One manifest error became valid: a cycle through a generator that has other
  input.
- The files of the first pass may differ from the final ones, so a producer must
  not copy them. It type-checks them, which is what `after` is for.
