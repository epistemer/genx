---
name: genx
description: How to use genx (github.com/epistemer/genx), neozp's code generation driver. Use it when writing or changing an app's genx.yaml (producers, use, parameters in use's map form, a producer's needs and after), ordering a producer after the generators whose files it type-checks (after, A5), a package's trivial generator (genx.meta.yaml, jq units/out, a Go template, emits), a producer that writes domain files such as labels/v1, running genx / genx check / genx list or wiring them into go generate and CI, or testing with genxtest (AssertGenerated, Render, RenderParams), or using the typed identifiers generated code declares instead of key strings.
---

# Using genx

Written for **genx v0.4.0** (2026-12-27): a producer can run after a generator
that also reads what the producer writes (`after`, amendments A5 and A6).
Nothing that worked with v0.3.0 changes. Look at the version in the app's go.mod; if it's newer, read the
repo's CHANGELOG.md. The source is https://github.com/epistemer/genx; the
contract is its `docs/interface.md` (locked 2026-11-13, amendments A1–A6);
when this skill and that file disagree, the file wins. genx depends on no
other neozp package; load the `cfgx` and `i18n` skills when wiring their
producer and generator. Guides: `docs/guides/producer.md` and
`docs/guides/generator.md`; a complete, CI-tested example is
`examples/labels`. Every failure and its message: `docs/failures.md`. A
step-by-step quickstart for an app on cfgx and i18n: the README.

Release tags this skill is written for: `v0.3.0`, `v0.4.0`.

## The model

- **Producers** are programs (cfgx, sqlc, your own command) that write
  **domain files**: one JSON or YAML value (`.yaml`/`.yml`) in a named,
  versioned shape such as `labels/v1`.
- **Trivial generators** are data shipped in a Go package: a jq query and a
  Go template that turn domain files into code. No Go of theirs runs.
- The app's **manifest**, `genx.yaml`, is the only file that names both.
  genx runs every step in the order the domains imply, writes only what
  changed, and deletes what nothing produces any more.
- A producer never names a consumer; a consumer never names a producer.
  Labels are the first shared domain: every producer writes `labels/v1`,
  and i18n's generator reads only that.

## The manifest (app module root, next to go.mod)

```yaml
version: 1
producers:
  - name: settings                      # [a-z][a-z0-9-]*
    dir: internal/settings              # optional, default "."
    run:   [go, tool, cfgx, gen, ./schema]        # argv, no shell
    check: [go, tool, cfgx, gen, -check, ./schema] # optional; writes nothing
    emits:
      - internal/settings/zz_settings.labels.json
  - name: models
    run: [go, tool, sqlc, generate, -f, config/sqlc.yaml]
    emits:
      - path: models/codegen_request.json         # a foreign file:
        domain: sqlc.request/v1                   # the manifest names its domain
  - name: routes                                  # type-checks a package that holds
    run: [go, tool, handlers, gen, ./internal/admin]   # a generator's output:
    after: [github.com/epistemer/models:views]   # A5, <package>:<generator>
    emits: [internal/admin/adminroutes/zz_adminroutes.routes.json]
use:
  - github.com/epistemer/i18n: [labels]           # a package import path
  - github.com/epistemer/models:                  # the map form sets parameters (A4)
      generators: [views, labels]                 # every generator in an after is on here
      params: {dir: internal/db, table_prefix: app_}
```

- `use` names **Go packages** (not `package main`), resolved with one `go list` (module cache,
  `replace`, `go.work`, `-mod=vendor` all work). If nothing imports the
  package yet, `go mod tidy` drops it: keep a file with
  `//go:build genx` and `import _ "<package>"`. Packages resolve with
  `-tags=genx`.
- Optional per producer: `timeout` (default 10m), `needs: [domain/vN]`,
  `after: [<package>:<generator>]` (A5, from v0.3.0): run after those
  generators and find their files on disk (genx writes them just before the
  producer, with the lock). The generator must be switched on in `use`; a
  repeat, a malformed name, or a cycle through `after` and domains is an
  error. A producer that needs another producer's file uses `needs`, not
  `after`. `genx list` shows each producer's `after`.
  From v0.4.0 (A6), `after` may name a generator that also
  reads what the producer writes, as i18n's `labels` does: it runs before the
  producer over what other steps wrote, and again in its own place (`twice` in
  `genx list`). An app's settings and `handlers gen` name models' `enums`,
  `views` and `pgx`, and i18n's `labels`.
- **Parameters** (A4, from v0.2.0): the list form keeps every default. An
  unknown parameter, or a value whose JSON type differs from a non-null
  default's, is an error with file and line. Values belong to the entry: a
  package in two entries runs each entry's generators with its own values.
- **A generator's time** (A7, newer than v0.4.0): `timeout: 2m` in the map form
  of its `use` entry, for each generator of the entry; 30 s without one. Give a
  slow one an entry of its own.
- Unknown fields are errors; messages carry file and line.

## A trivial generator (genx.meta.yaml in an importable package's directory)

```yaml
version: 1
params:                      # optional (A4): shared by every generator here
  dir: {doc: the package's directory, default: models}   # both required
  package: {doc: null means the last element of dir, default: null}
defs: |                      # optional jq definitions for every query
  def pascal: [splits("[^\\p{L}\\p{N}]+") | select(length > 0)
               | (.[0:1] | ascii_upcase) + .[1:]] | join("");
generators:
  labels:
    doc: one line, shown by genx list
    needs: [labels/v1]
    units: |                 # input: {"labels/v1": [file, ...]} in path order
      .["labels/v1"] | group_by(.package.dir)[]
      | {package: .[0].package, labels: [.[].labels[]]}
    out: '"\(.package.dir)/zz_\(.package.name)_i18n.go"'   # one string per unit
    template: labels.go.tmpl # a file name next to the metafile; the unit is "."
```

- Each value `units` outputs is one file. No `vars`: the unit is the
  template's data.
- `$params` is bound in every query (`defs`, `units`, `out`): every declared
  parameter, the app's value or else the default; `{}` when none are
  declared. Templates don't see it: copy what they need into the unit.
  Names match `[a-z][a-z0-9_]*`; a null default accepts any type.
- Instead of `template`, `emits: labels/v1` makes each unit a domain file
  that genx encodes as JSON (keys sorted); each unit carries the top-level
  `"domain": "labels/v1"` itself, which genx checks; later generators read it. That is
  how a foreign file becomes a domain.
- `out`: relative, slash-separated, cleaned; elements only
  `A-Z a-z 0-9 . _ -`; no dot-directories; base name starts with `zz_`.
- Templates: `text/template`, no extra functions, `missingkey=error` (give
  every key the template reads a value, `null` if need be). A `.go` output
  is gofmt'd and must start with `// Code generated ... DO NOT EDIT.`.
  An empty render writes no file.
- Queries are jq as gojq v0.12.20: object keys come out sorted; arrays keep
  order. Refused: the clock and dates (`now`, `strftime`, ...), `env`/`$ENV`,
  `input(s)`, `debug`, `stderr`, `halt`, `import`/`include`. Use `\p{L}`,
  `\p{N}`, not `[[:alnum:]]`. `error("...")` stops the run with the message.
  A generator's queries share 30 s, or the app's `timeout` for it (A7).

## Domain files and labels/v1

- Top-level `"domain": "name/vN"`; committed; a neozp producer names them
  `zz_<name>.<domain name>.json` (`zz_settings.labels.json`). A foreign
  file named in the manifest keeps its tool's name and needs no `domain`
  field. Within a major, fields are only added.
- `labels/v1`: `{domain, producer, package: {name, dir}, labels: [{key,
  text, path?, var?}]}`. `var` and `package.name` are Go identifiers; `var`
  and `path` unique per file; `dir` is `.` for the root package. A renderer
  may declare only each `var`, `L10n` and `l10n` in that package. genx
  checks every labels file it reads; `testdata/labels/` holds conformance
  files (valid, and one invalid file per rule with its message).

## Using what generators write

neozp's point is type safety: a name is declared once and every use is a Go
identifier the compiler checks, never a repeated string literal. Generated
code is how a declaration reaches the app, so reference its identifiers:

```go
settings.L10nServerAddr.T(ctx)  // the generated var for the label: a typo fails the build
settings.L10n("server.addr")    // a path string: only for a path the store hands you at run time
```

- Keys, paths and `var`s live in the domain file and its producer's
  declarations (a cfgx schema, a handlers route); don't retype them in
  business code. If a name has no generated identifier yet, declare it once
  as a typed package-level value and refer to that.
- The manifest's own names (`producers[].name`, `<package>:<generator>` in
  `after`, generators in `use`) are YAML, checked by genx on every run and
  in `genx check`, not by the compiler: copy them from `genx list`.
- A generator's template should emit typed identifiers (a `var` per label)
  for app code to use, not leave callers to pass keys as strings.

## Commands

| Command | Does |
|---------|------|
| `go tool genx` | runs every step, deletes leftovers, writes what changed, writes `genx.lock` |
| `go tool genx check` | writes nothing; fails on stale, missing or leftover files or a stale lock; runs producers' `check`, trusts (and names) producers without one |
| `go tool genx list` | the steps in order with what each reads and writes and each generator's parameters (`param   dir = "db"`, `(default)` when unset), then generators in the build not switched on |

Exit 0, 1 on failure, 2 on usage. `genx.lock` lists the files generators
wrote; commit it. genx never overwrites a file it didn't write, nor a Go
file that lost its header. For `go generate`, put `//go:generate go tool
genx` in the root package (or any package genx doesn't write into).

**templ runs before genx** (Confab's F31). templ isn't a genx producer. A
producer that type-checks packages with templ templates (`handlers gen`
does) fails on a stale `_templ.go`, and `genx check` can't see one go
stale. In an app with templ, put the two directives in this order:

```go
//go:generate go tool templ generate
//go:generate go tool genx
```

and run `templ generate` before `genx check` in CI.

**Order and removal** (Confab's F33). A producer runs after the steps that
write the domains in its `needs`; one with no `needs` runs before the
generators, unless it says `after: [<package>:<generator>]`
(A5, v0.3.0): then genx writes those generators' files first and the producer
type-checks a fresh package. Use it for a producer that type-checks packages
holding generated files (cfgx's, `handlers gen`). Without it (or on v0.2.x),
fix or delete the stale file by hand and run genx again. Taking a generator out of
`use` makes its files leftovers and genx deletes them; once
you restore them from version control they aren't in the lock, and genx
refuses to overwrite them. Put the generator back, move the files away and
run genx, or restore `genx.lock` with them. `genx.lock` lists generators'
files only: a producer's own files are its to clean up.

## Tests

```go
func TestGenerated(t *testing.T) { genxtest.AssertGenerated(t) } // genx check from a test

files := genxtest.Render(t, ".", "labels",                       // one generator, no manifest
	genxtest.Input{Path: "testdata/settings.labels.json"})
got := files["internal/settings/zz_settings_i18n.go"]            // compare with a golden file

files = genxtest.RenderParams(t, ".", "labels",                // A4: some parameters set,
	map[string]any{"dir": "internal/db"}, in)                  // the rest at their defaults
```

This is the whole API (amendments A1 and A4). `Render` uses every
parameter's default; `RenderParams` validates as genx does (unknown name or
wrong type fails t) and reads each value as its JSON encoding. Both read
inputs in path order, refuse one in another major version than the generator needs,
and fail the test on any error. To test a generator's failures, pass a
wrapper of `t` whose `Fatalf` records the message and calls
`runtime.Goexit`, run in its own goroutine (`docs/guides/generator.md`).

## Gotchas

- First run: a producer's domain is unknown until its file exists. genx
  runs producers that need nothing first; if a producer with `needs` turns
  out to write something a step already used, genx says "run genx again".
- A metafile in a folder without Go files is lost to `go mod vendor`.
- `genx list` lists with `-tags=genx`, so build-tagged blank imports count.
- Don't hand-edit `zz_` files; `genx check` in CI catches it.
- YAML aliases that expand past 10,000 values plus 100 per byte of the file
  are refused (amendment A3).
- Ctrl-C stops the running step and writes nothing more; a second one ends
  genx at once.
- Timings (README): genx adds about 0.3 s to its producers, mostly one
  `go list`; a cold build cache costs tens of seconds compiling the tools.

## Working with Gemini (agy)

agy reads workspace skills from `.agents/skills/`, so this file has an
identical copy at `.agents/skills/genx/SKILL.md`, and the repository's
`GEMINI.md` tells Gemini to read it. When you brief Gemini on genx code, name
that path and ask it to read the file first; don't paste the file into the
brief.

## Keeping this skill current

This file lives in genx's repository at `.claude/skills/genx/SKILL.md`
(https://github.com/epistemer/genx), with an identical copy for agy at
`.agents/skills/genx/SKILL.md`. When the exported API changes, update this file
in the same pull request and copy it over the `.agents` copy. When you
prepare a release, bump the "Written for" line and add the new tag to the
line "Release tags this skill is written for:". CI (neozp's
`tools/agents/check`) fails when the copies differ, when the API changed but
this file didn't, and when a release or a pushed tag isn't on that line. Apps vendor
it with neozp's `tools/skills/sync`.
