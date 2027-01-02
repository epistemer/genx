# Status log

Newest first. Every working session adds an entry: what landed, the decisions
taken for you, what's next, and what's waiting on you. The terms are in
[ownership.md](ownership.md).

## 2027-01-02: amendment A7, a timeout for a generator (proposed)

- **An app needs it:** a generator had genx's 30 seconds and nothing could give it
  more, whatever its domain files and the computer are like.
- **How it got in:** the limit was picked in the interface's review as a guard
  against a query that never ends, for generators as small as the first ones.
  A producer's time became a field of the manifest, a generator's stayed a
  constant, and its message said only that the time was over.
- **Why nothing caught it:** `failures.md` said "not scripted: it takes 30 s".
  What no script could try, nobody met before an app did.
- **Landed:** `timeout` in the map form of a `use` entry, by the code that reads
  a producer's; the message shows the line to write; the script
  `generator_timeout`, with a query that never ends.
- **Decided for you:** the details in A7. A default of the package's own in
  `genx.meta.yaml` is written down there and not built: an older genx refuses
  a metafile with a field that it doesn't know.
- **Next:** the release.
- **Waiting on you:** A7, before the release.

## 2026-12-27: the review of A6, and the lock written before a producer

- **Found by the review of A6 (#22):** an output of a generator that runs
  before a producer, renamed in case alone, left both names in `genx.lock` and
  both files on disk. genx refuses such a lock, and the way out that its message
  gives leaves files that it refuses to replace. Proved with a failing script,
  then fixed. The script showed three more of the kind:
  - the same two names with A5 alone, in v0.3.0: a first producer's flush
    deleted the old file, and the next producer's flush listed it again;
  - a file deleted before one producer was back in the lock before the next;
  - with no lock on disk, files written early and deleted at the end left a
    lock that listed them, so `genx check` failed after a good run.
- **How it got in:** the lock written before a producer was put together from two
  maps, the previous lock and the files written early, by exact path. Reading a
  lock compares paths without case. The end of a run makes its lock from the
  outputs alone, which can't hold two such names, so the rule was only needed
  in the one place that didn't have it. The other two come from the same split:
  what a flush had deleted or created was never told to what ran after it.
- **Why nothing caught it:** the script for A5 has two producers, but its
  generator's file was new, never renamed or dropped, before the second one
  failed. No script had a name that changes in case before a producer.
- **Now:** a flush returns the lock as it is on disk, and the next flush and the
  end of the run start from that one. `lock.set` lists a path in place of its
  other cases. Scripts `producer_after_case` and `producer_after_early`.
- **Also from the review:** a generator that already ran in its own place isn't
  run early as well (it failed with "writes, which it writes too"); generators
  that run early go in the order of what they read from each other; a writer of
  another major version doesn't count as the other writer that A6 asks for;
  `genx list` says "each in its own place" for more than one.
- **Next:** v0.4.0, once a second look at the fix holds nothing.
- **Waiting on you:** nothing.

## 2026-12-16: project skills for Claude and Gemini (docs and CI only)

- **Asked by you:** "Add skills to the repos" (2026-12-16): the neozp skills
  lived only in `~/.claude/skills` on one computer, so cloud sessions and agy
  never loaded them.
- **Landed:** `.claude/skills/genx/SKILL.md`, brought up to this repository's
  current release, plus neozp's design rules (`.claude/skills/neozp/`,
  vendored from epistemer/neozp); identical copies in `.agents/skills/` for
  agy; `AGENTS.md` with a Skills section, which `CLAUDE.md` and
  `GEMINI.md` import; a `Skills` CI job running neozp's `tools/agents/check`
  (copies identical, the skill changed with the API, release tags listed).
- **Next:** update the skill in the same pull request as any public API
  change.

## 2026-12-02: amendment A5, a producer runs after named generators; v0.3.0

- **Asked by you:** F33's first half (neozp D13, 2026-12-02): a manifest key
  on a producer that names generators it runs after.
- **Landed:** `producers[].after`, `<package>:<generator>`; the plan waits for
  them; before the producer runs, genx writes those generators' outputs and
  the lock with them added, so the producer finds them on disk and a failure
  leaves nothing genx would refuse to overwrite. Errors for an unknown or
  unswitched generator, a repeat, a bad name and a cycle. `genx list` shows
  `after`. ADR 0009, interface A5, the producer guide §6, the `genx` skill.
- **Decided for you:** only the details in A5's last list (leftovers still go
  at the end; a producer's `check` sees the disk). Each can be overturned.
- **Next:** nothing planned until Confab or neozp's producers find something.
- **Waiting on you:** nothing.

## 2026-11-24: Confab's answers, F31 and the v1 gate (docs only)

- **Landed** (docs only, straight to `main`):
  - **F31:** the README, the producer guide and the `genx` skill say that
    templ runs before genx. `handlers gen` type-checks packages with templ
    templates, and `genx check` can't see a stale `_templ.go`. The order
    Confab uses: `//go:generate go tool templ generate`, then
    `//go:generate go tool genx`.
  - **The v1 gate:** the roadmap's versions rule, backlog item 1 and the
    risks table now follow neozp decision D2: `v1.0.0` waits until Confab
    uses genx's whole surface with no open bug or contradiction finding. The
    lines that waited for another app are gone from the roadmap.
  - **G1, `genx run <producer>`** (Confab's F32): dropped, back in the
    roadmap's backlog as item 9 with no current user.
- **Next:** nothing planned until Confab finds something in genx.
- **Waiting on you:** nothing. Tagging `v1.0.0` stays yours.

## 2026-11-14: amendment A4, parameters for a generator; v0.2.0

- **Landed** ([PR #15](https://github.com/epistemer/genx/pull/15)):
  interface amendment A4, as you approved it on 2026-11-14, for the models
  package:
  - a metafile declares `params:` (`{doc, default}`), shared by its
    generators;
  - an app sets them in the map form of a `use` entry,
    `{generators, params}`; the list form keeps every default; an unknown
    parameter or a value of the wrong JSON type is an error with file and
    line;
  - every query reads `$params` (`defs`, `units`, `out`); templates don't;
  - `genx list` shows each value and marks the defaults;
  - `genxtest.RenderParams`, validated as genx validates.
  Three e2e scripts (`params`, `params_entries`, `params_failures`; the
  first is the models shape end to end), twelve rows in failures.md, the
  generator guide's new §5, the README, the CHANGELOG and the `genx` skill.
- **`v0.2.0`** is tagged and resolves through the module proxy.
- **Reviewed:** [review 0010](reviews/0010-gemini-a4-review.md), Gemini 4
  Hydrogen (High), about 82k tokens, over the diff only; Argon was out of
  quota for 20 hours. No finding was a divergence from the design. Five of
  six accepted: `RenderParams` reported problems in map order and stopped
  at the first; missing tests for one package in two entries and for
  non-scalar values in `genx list`; the map form skipped checking `params`
  when `generators` was missing; nested bad values were reported at the
  wrong line. One rejected (an alias budget that can't be reached, since
  yamlx expands aliases first).
- **Decided for you** (in A4's text, each can be overturned):
  - values belong to the `use` entry, so one package in two entries runs
    each entry's generators with that entry's values, and the list form
    always means the defaults;
  - an integer and a fraction are both numbers; `null` for a parameter
    with a non-null default is a type error;
  - `$params` is `{}` when a metafile declares none;
  - values aren't checked beyond their type: a generator checks the rest
    with `error`.
- **Next:** the models package's M2 on `v0.2.0`.
- **Waiting on you:** nothing. Deleting the merged branch `a4-params` is
  yours.

## 2026-11-13: M9, v0.1.0; i18n v0.2.0 and cfgx v0.2.0

- **Landed:**
  - **M9.1** ([PR #12](https://github.com/epistemer/genx/pull/12)):
    - [failures.md](failures.md) lists every failure with its message and the
      e2e script that shows it, and a test keeps each row true.
    - Messages that didn't say what to do next now do.
    - Ctrl-C stops the running step and writes nothing more. Before, genx
      died at once and could leave a temporary file behind.
  - **M9.3** ([PR #13](https://github.com/epistemer/genx/pull/13)):
    [review 0009](reviews/0009-gemini-m9.3-review.md) checked genxtest and
    both formats against the interface. All 14 findings were accepted: five
    fixes and ten missing tests.
  - **M9.2, M9.4, M9.5** ([PR #14](https://github.com/epistemer/genx/pull/14)):
    - the README's quickstart, which I followed step by step in a fresh
      `cfgx init` app;
    - the timings: cfgx's backend example takes 2.8 s warm, 2.5 s of it cfgx;
      the enums of a 5 MB sqlc request take 0.36 s;
    - the CHANGELOG.
  - **`v0.1.0`** is tagged and resolves through the module proxy.
  - **The release order is complete:**
    - i18n `v0.2.0` ([i18n PR #10](https://github.com/epistemer/i18n/pull/10)):
      genx finds its generator in an app that requires only i18n.
    - cfgx `v0.2.0` ([cfgx PR #42–#44](https://github.com/epistemer/cfgx/pull/44)):
      `App.Labels()`, with its example on the released versions of both.
- **Reviewed:** Gemini 4 Hydrogen (High), about 464k tokens, reviewed M9.3.
  Argon was out of quota. What it caught:
  - a YAML anchor used twice was refused as circular. The bug had also
    been the only guard against "billion laughs" files, so both YAML readers
    now have an expansion limit (amendment A3);
  - a broken second YAML document was ignored;
  - `genxtest.Render` accepted an input in another major version;
  - `use` accepted a `package main` directory.
- **Decided for you:**
  - Amendment A3, the alias limit: 10,000 values plus 100 per byte of the
    file. It only refuses files that no real app writes.
  - The timings don't call for parallel steps or caching, so backlog item
    8 stays where it is.
- **Next:** the backlog's first item, neozp's models package on sqlc. It is
  the second user the formats need before `v1.0.0`. On 2026-11-14 you
  created [epistemer/models](https://github.com/epistemer/models) and I
  prepared it for another session: its `docs/brief.md` holds what genx's
  work established, and spike S4's generators, checked again with `v0.1.0`.
  Its first open question comes back here: a generator can't be told an
  app's Go package or table prefix, which is backlog item "parameters for
  a generator in `use`" (interface §12).
- **Waiting on you:** nothing. `v1.0.0` is yours to call, after the models
  package has used the formats in a real app.

## 2026-11-13: M8, cfgx and i18n generate through genx; v0.1.0-rc.3

- **Landed:**
  - You merged cfgx PR #41 and i18n PR #7 and kept `genxtest`'s API as
    proposed; it's interface amendment A1.
  - **M8.2** (in i18n): the `labels` generator and its checks (i18n PR #8),
    then `examples/basic` through genx (i18n PR #9).
  - **M8.3** (in cfgx): `App.Labels()` (cfgx PR #42), then `examples/backend`
    through genx and `App.I18n()` removed (cfgx PR #43). The file genx
    writes has the declarations cfgx's own did; a test keeps it so.
  - **M8.4**: [friction.md](friction.md), six entries. The one genx fix:
    producers saw `go generate`'s `GOPACKAGE`, so cfgx wrote `zz_main.go`
    (amendment A2, [PR #10](https://github.com/epistemer/genx/pull/10),
    `v0.1.0-rc.3`). The generator guide gained a recipe for testing what a
    generator refuses ([PR #11](https://github.com/epistemer/genx/pull/11)).
- **Reviewed:** Gemini 3.8 Flash (High) reviewed i18n's generator (about
  228k tokens; 2 of 6 findings taken); Flash (Medium) reviewed cfgx M11.1
  (about 68k; 4 of 6).
- **Next:** M9, then `v0.1.0`; i18n `v0.2.0` and cfgx `v0.2.0` follow.
- **Waiting on you:** deleting the merged branches.

## 2026-11-13: M2–M7, the driver works; v0.1.0-rc.2

- **Landed:**
  - **M2** ([PR #4](https://github.com/epistemer/genx/pull/4)): the walking
    skeleton. Strict YAML for the manifest and metafiles, path rules, gojq
    with the refused list, templates, and a runner that writes only what
    changed, atomically, through `os.Root`.
  - **M3, M4** ([PR #5](https://github.com/epistemer/genx/pull/5)):
    everything a metafile can say, and the plan that orders producers and
    generators by the domains they need and write. `genx list`.
  - **M6** ([PR #6](https://github.com/epistemer/genx/pull/6)): generator
    packages from the module cache, `replace`, `go.work` and vendoring
    offline, tested through a local module proxy; generators not switched
    on; version mismatches that name the files.
  - **M5** ([PR #7](https://github.com/epistemer/genx/pull/7)):
    `genx.lock`, leftovers, never-replace, `genx check` (it writes nothing;
    a script compares the tree's hash), and `go generate`.
  - **M7** ([PR #8](https://github.com/epistemer/genx/pull/8)): `labels/v1`
    checks with 38 conformance files, `genxtest`, two guides, and the
    example module `examples/labels`, which CI tests.
  - **M8.1** ([PR #9](https://github.com/epistemer/genx/pull/9)):
    `v0.1.0-rc.2` is tagged; in an empty module `go get -tool` fetches it
    through proxy.golang.org and `go tool genx` runs. `v0.1.0-rc.1` can't be
    fetched: two conformance files differed only in case, which the go
    command refuses to zip. They're renamed, and a test now fails on any
    such pair.
  - **The `genx` skill**, `~/.claude/skills/genx/`, and a pointer to it in
    your global CLAUDE.md.
- **Reviewed:** reviews [0004](reviews/0004-gemini-m2-review.md) to
  [0008](reviews/0008-gemini-m7-review.md). Gemini wrote the leaf packages,
  the plan, M6 and the labels checks; I reviewed each and wrote the runner,
  M5 and genxtest, which Gemini reviewed. The catches that mattered:
  - the jq refusal walk named gojq's syntax tree by hand; it now walks
    every field by reflection;
  - on a first run a producer that needs a domain could run before the one
    that writes it;
  - `genx list` failed on a clean checkout, and a stale file on disk could
    raise a false version error;
  - a run that stopped before writing the lock would have wedged the next;
  - the example generator declared a name `labels/v1` doesn't allow.
- **Spent:** about 5.1M Gemini tokens over the whole session, nearly all on
  Gemini 3.8 Flash (High) (14 runs, 5.0M); Hydrogen (High) 98k for the two
  design reviews; Flash (Medium) 61k. Argon was out of quota throughout.
- **Decided for you:**
  - A producer's domains are read from its files before it runs when they
    exist, as a guess that orders steps but raises no error; on a first run
    they're learned as it runs. A step that needs a domain waits for
    producers that need nothing.
  - A file that already holds exactly what genx would write is taken as
    genx's, so a run that stopped before writing the lock recovers.
  - `genx list` lists with `-tags=genx`, so packages kept by ADR 0003's
    build-tagged blank import show up.
  - The guides' code is the example's files, checked by a test.
- **Next:** M8.2–M8.4 in i18n and cfgx, then M9 and `v0.1.0`.
- **Waiting on you:**
  - **genxtest's API** (interface §12): this session's summary has the
    question.
  - **cfgx PR #41 and i18n PR #7**, the design records. M8.2 (i18n's
    generator) and M8.3 (cfgx's `App.Labels()`) change both packages'
    APIs, so they wait for you to accept those records.
  - Deleting the merged branches and the broken tag `v0.1.0-rc.1`, which
    the safety checks leave to you.

## 2026-11-13: ownership, M0 and the spikes; the interface waits for its freeze

- **Landed:**
  - **Ownership** ([ownership.md](ownership.md)): Claude owns genx until
    `v1.0.0`, on cfgx's and i18n's terms. MIT license.
  - **M0** ([PR #1](https://github.com/epistemer/genx/pull/1), green on all
    six jobs): the module and its package skeleton, CI, the testscript
    harness and the golden helper ([ADR 0002](adr/0002-test-harness.md)).
  - **M0.5** ([PR #2](https://github.com/epistemer/genx/pull/2)): the design
    review of ADR 0001 and the roadmap. 13 of 16 findings went into roadmap
    items; ADR 0001 gained changes 9–12 (inputs keyed by domain, generators
    declare `emits`, domain files encoded by genx, output path safety).
  - **M1.1–M1.5** ([PR #3](https://github.com/epistemer/genx/pull/3)): the
    five spikes, ADRs 0003–0007, and [ADR 0008](adr/0008-yaml.md). None hit
    its kill criterion. The labels pilot reproduced cfgx's 117 lines of
    declarations through gojq; sqlc's JSON request reproduced a large
    app's `enums.go` with jq alone.
  - **M1.6, draft:** [interface.md](interface.md) and
    `schema/labels.v1.json`, revised by review 0003.
- **Reviewed:**
  - [0001](reviews/0001-gemini-m0-review.md), M0: Gemini 3.8 Flash
    (Medium), about 61k tokens; 6 of 15 findings accepted (most of the rest
    were disproved by green CI).
  - [0002](reviews/0002-gemini-design-review.md), ADR 0001 and the roadmap:
    Gemini 4 Hydrogen (High), about 39k.
  - [0003](reviews/0003-gemini-interface-review.md), the interface draft:
    Hydrogen (High), about 59k; all 19 findings taken, two in part.
  - The spikes ran on Gemini 3.8 Flash (High): S1 about 410k tokens, S2
    535k, S4 456k, S5 395k. I ran S3 myself and reproduced the claim each
    ADR rests on.
  - Argon was out of quota all session (about 42 hours left), so Hydrogen
    (High) took the design reviews. About 2.0M Gemini tokens in all.
- **Decided for you:**
  - The CLI has no command library; the scripts run `genx` through
    `testscript.Main`.
  - The spikes' code isn't kept: each ADR holds the evidence.
  - Under `check`, a producer without a check mode is trusted and named,
    not run in a copy (ADR 0007). This is in the freeze too.
- **Next:** once the interface is locked, M2 (the walking skeleton), then M3,
  M4 and M6 side by side.
- **Locked:** you locked interface.md the same day, choosing `use` by
  package, no `vars`, and `zz_` names for generator outputs. cfgx M11.1 and
  i18n M6.1 can start.
- **Waiting on you:**
  - cfgx PR #41 and i18n PR #7, which hold the design records. ADR 0003
    answers i18n's open question about where the generator's files sit.
  - Deleting the merged branches (`m0-foundations`, `m0.5-design-review`,
    `m1-spikes`), which the safety checks leave to you.
  - Your global CLAUDE.md still says every neozp generator emits its own
    i18n keys; ADR 0001 replaces that with "a generator writes a
    `labels/v1` file". I left that line for you to change.

## 2026-11-13: the repository starts with its design records

- **Landed:** ADR 0001 (one generation pipeline over shared metadata) and the
  roadmap, moved here from cfgx's `docs/neozp/`, where they were parked
  while this repository didn't exist; an ADR template copied from cfgx; this
  log; a README. That is roadmap item M0.4 except `ownership.md`.
- **Changed in the move:** the name is no longer a working name, links to
  cfgx and i18n are absolute, and the roadmap drops the decision about the
  name and the repository.
- **Not reviewed yet:** ADR 0001 and the roadmap haven't had the
  cross-model review M0.5 asks for.
- **Next:** M0.1–M0.3 (module, CI, test harness), then the spikes.
- **Waiting on you:**
  - ownership: whether Claude owns genx until `v1.0.0` on cfgx's and i18n's
    terms;
  - cfgx PR #41 and i18n PR #7, which refer to these records;
  - a license. The roadmap plans MIT, like cfgx and i18n, in M0.1.
