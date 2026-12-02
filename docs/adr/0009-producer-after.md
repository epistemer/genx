# ADR 0009: A producer runs after named generators (A5)

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-02 |
| Roadmap item | Backlog (Confab's F33, half 1) |
| Deciders | epistemer chose the manifest key (neozp D13); Claude designed the details |

## Context

Producers read no domain, so §9's Order runs them before every generator. A
producer that type-checks a package (cfgx's, `handlers gen`) fails while the
package holds a generator's stale output: Confab changed sqlc's options and
had to fix a file by hand twice. Generators render in memory and genx writes
everything at the end of the run, so even a producer that ran later would not
find the new files.

## Options

- **a. A manifest key `after: [<package>:<generator>]`** (chosen). Explicit,
  checked at load, one more edge in the plan.
- **b. Infer the order from the producer's Go imports.** Rejected: genx would
  read Go source.
- **c. Do nothing; keep the guide's manual fix.** The fallback for older genx.
- Where the files come from: **writing the named generators' outputs just
  before the producer** (chosen) against **writing every output as it is
  rendered**. The second changes when a failed run leaves files behind for
  every manifest, not just those using `after`.

## Decision

`producers[].after` names generators switched on in `use`. The plan waits for
them (an unknown writer that has an `after` no longer holds back other steps,
so it can't deadlock a generator it waits for). Before such a producer runs,
genx applies §7–8's rules to those outputs, writes the changed ones and writes
the lock (the previous lock, less the named generators' files that nothing writes
any more, plus every file written early in the run), deletes those unwritten
files, and then writes the outputs. Other leftovers stay a job for the end of
the run. `genx check` orders the same way, reports the named generators' stale
or missing outputs, and writes nothing. Review 0013 (below) found the
first design's lock-accumulation, leftover and ordering bugs.

## Consequences

- Manifests without `after` behave exactly as before.
- A producer that fails after the flush leaves its generators' files on disk
  and in the lock: the next run starts from there.
- A file a named generator no longer writes is deleted before the producer, so
  it can't wedge a producer's type-check; other leftovers wait for the end.
- A producer's `check` cannot see a generator's in-memory output: only the
  disk. `genx check` still reports that output stale.
- Docs: interface §3, §9 and A5; the producer guide §6; the `genx` skill.
