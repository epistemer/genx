# Changelog

## [Unreleased]

Interface amendment A7, a timeout for a generator
([docs/interface.md](docs/interface.md) §13).

- **`timeout` in the map form of a `use` entry** is how long each of its
  generators has for its queries, in the form a producer's `timeout` has:
  `- <package>: {generators: [views], timeout: 2m}`. Without one it is the 30
  seconds it was.
- The message of a generator that ran out of time says how to give it more.

## v0.4.0 (2026-12-27)

Interface amendment A6, a producer that runs after a generator which also
reads what the producer writes ([docs/interface.md](docs/interface.md) §13).
In an app of one module, the settings' and the routes' producers type-check the
models, whose code needs the keys that i18n's `labels` writes.

- **`producers[].after`** may name such a generator, which was a cycle. It runs
  before the producer, over the domain files written by then, and again in its
  own place. The producer waits for the steps that write those files.
- **`genx list`** shows it on the producer's `twice` line.
- Where nothing but the producer writes what the generator reads, the `after`
  is still an error.

Nothing that worked with v0.3.0 changes.

Fixed, from the review of this version. The first two are in v0.3.0 too:

- **A file whose name changes in case alone** (`zz_Foo.go` to `zz_foo.go`),
  written before a producer that runs after its generator, was listed in
  `genx.lock` under both names when a later producer failed. genx then refused
  its own lock. The new name now takes the old one's place, on disk and in the
  lock.
- **A file that genx deleted before one producer** was back in the lock before
  the next, and stayed there if that one failed.
- **Without a lock**, files written before a producer and deleted at the end
  left a lock that still listed them, so `genx check` failed after a good run.

## v0.3.0 (2026-12-02)

Interface amendment A5, a producer that runs after named generators
([docs/interface.md](docs/interface.md) §13), for Confab's F33: a change to
sqlc's options broke the pipeline because cfgx's producer and `handlers gen`
type-check packages that hold generated files.

- **`producers[].after`** is a list of `<package>:<generator>`, as `genx list`
  and `genx.lock` name them. The producer runs after those generators, and
  genx writes their files before it runs, so the producer finds them on
  disk. The lock is written with them first, so a producer that fails leaves
  nothing genx would refuse to overwrite.
- **Errors:** an `after` that names a generator `use` doesn't switch on, a
  repeat, a malformed name, and a cycle through `after` and domains.
- **`genx check`** orders steps the same way and still writes nothing; it
  reports the named generators' stale or missing outputs before the
  producer's `check` runs.
- **Leftovers of the named generators** (files they no longer write) are
  deleted before the producer runs, and the lock is written before the files.
- **`genx list`** shows a producer's `after`.

Nothing that worked with v0.2.0 changes: a manifest without `after` runs
exactly as before.

## v0.2.0 (2026-11-14)

Interface amendment A4, parameters for a generator
([docs/interface.md](docs/interface.md) §13), for the models package, whose
generators need an app's package directory, name and table prefix.

- **A metafile declares parameters** in a top-level `params:`, each with a
  one-line `doc` and a `default` (any JSON value, `null` included), shared
  by all its generators.
- **An app sets them** in the map form of a `use` entry,
  `- <package>: {generators: [...], params: {name: value}}`. The list form
  still works and keeps every default. An unknown parameter, or a value
  whose JSON type differs from a non-null default's, is an error with the
  file and line.
- **Queries read them as `$params`**, in `defs`, `units` and `out`: every
  declared parameter, the app's value or else the default. Templates still
  see only the unit.
- **`genx list`** shows each generator's parameter values and marks those
  left at their default.
- **`genxtest.RenderParams`** renders a generator with parameters set,
  validated as genx validates them; `Render` uses the defaults.

Nothing that worked with v0.1.0 changes.

## v0.1.0 (2026-11-13)

The first release, built against the interface locked on 2026-11-13
([docs/interface.md](docs/interface.md)) and its amendments A1–A3.

- **The manifest**, `genx.yaml`, at the app's module root: producers (a
  command, its `dir`, an optional `check` command, a `timeout`, the domains it
  `needs`, and the domain files it `emits`, foreign files with their domain),
  and `use`, which switches on generators by Go package import path.
- **Trivial generators**, a `genx.meta.yaml` in an importable package's
  directory: jq queries (gojq v0.12.20, with the clock, the environment and
  file reads refused) for the units and each unit's output path, and either a
  Go `text/template` or `emits`, which writes the unit as a domain file for
  later generators. Packages resolve through the go command: the module
  cache, `replace`, `go.work` and vendoring work as they do for builds.
- **Running:** `genx` orders every step by the domains it needs and writes,
  runs it, and writes only the generated files whose bytes changed,
  atomically and only inside the module. It deletes files nothing produces
  any more, never replaces a file it didn't write, and keeps a Go file that
  lost its generated-code header. `genx.lock` lists what it wrote.
- **`genx check`** writes nothing and reports every stale, missing or
  leftover file, and every producer whose own check fails. **`genx list`**
  shows the steps in order, and the generators in the build that `use`
  doesn't switch on.
- **`labels/v1`**, the first shared domain: a JSON Schema, checks beyond it
  on every labels file genx reads, and 44 conformance files for producers'
  tests: 6 valid, and 38 invalid, each with its message.
- **`genxtest`**: `AssertGenerated` runs `genx check` from a test, and
  `Render` runs one generator over files, for golden tests.
- **Messages** name the file and line, the step or the producer, and say
  what to do next; [docs/failures.md](docs/failures.md) lists each with the
  test that shows it. The first Ctrl-C stops the running step and writes
  nothing more.
- **Guides** for writing a producer and a generator, and a complete example
  generator in `examples/labels`.

cfgx (`App.Labels`, from v0.2.0) and i18n (the `labels` generator, from
v0.2.0) are its first users.

### Since v0.1.0-rc.3

- `use` refuses a `package main` directory, and resolves packages with
  `-tags=genx`, as `genx list` lists them.
- A YAML anchor reached on two paths is no longer refused as circular, and a
  file whose aliases expand past a limit is refused (amendment A3). A broken
  second document in a manifest or metafile is an error.
- `genxtest.Render` refuses an input in another major version than the
  generator needs.
- Non-Go outputs get LF line endings, whatever a unit's text holds.
- Clearer messages for a missing command, a timeout, a domain nothing
  writes, a package without a metafile or a template, names and domains in
  the wrong form, and a damaged `genx.lock`.
