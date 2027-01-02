# Writing a trivial generator

A trivial generator turns domain files into code with a jq query and a Go
template, and nothing else: no Go code of yours runs. It ships in a Go
package as `genx.meta.yaml` and its templates, and an app switches it on
with `use`. This guide writes the generator of
[examples/labels](../../examples/labels), which CI runs.

The contract is [interface.md](../interface.md), §4–§7, and amendment A4
for parameters.

## 1. The package

The metafile and its templates live in the directory of an importable Go
package, so that `go mod vendor` copies them (ADR 0003). The package needs
one Go file, which can be empty but for its doc comment.

<!-- file: gen/gen.go -->
```go
// Package gen ships the example's trivial generator, labels, which turns
// every labels/v1 file into Go: L10n, which gives a label's text by key,
// and a constant for each label's key that has a var. It holds no code: genx.meta.yaml and labels.go.tmpl are all
// of it. The Go file is here so that the package can be imported, which
// keeps it in go.mod and in vendor/ (genx ADR 0003).
package gen
```

## 2. The metafile

<!-- file: gen/genx.meta.yaml -->
```yaml
version: 1

generators:
  labels:
    doc: the texts of every label by key, and a constant per key
    needs: [labels/v1]
    # One unit per package: the labels of all its files, one per key. The
    # template declares only each var, L10n and l10n, as labels/v1 allows.
    units: |
      .["labels/v1"] | group_by(.package.dir)[]
      | .[0].package as $package
      | [.[].labels[] | {key, text, var: (.var // null)}]
      | (group_by(.key) | map(select(map(.text) | unique | length > 1) | .[0].key)) as $clash
      | if $clash != [] then error("labels: one key, two texts: \($clash | join(", "))") else . end
      | {package: $package, labels: unique_by(.key)}
    out: '"\(.package.dir)/zz_\(.package.name)_labels.go"'
    template: labels.go.tmpl
```

- `needs` lists the domains it reads. The input is an object keyed by
  domain, each holding that domain's files in path order.
- `units` is a jq query. Each value it outputs is rendered into one file.
  Here, one unit per Go package, with the labels of every file for that
  package, merged.
- `out` is a query over a unit: the file's path, relative to the module
  root. Its base name starts with `zz_`.
- Give every key the template reads a value, `null` if need be
  (`.var // null` above): the template stops on a missing key, which also
  catches typos.
- Queries can't read the clock, the environment or other files (§5). Use
  `\p{L}` and `\p{N}` in regular expressions, not `[[:alnum:]]`.
- To write a domain instead of code, replace `template` with `emits` and
  make each unit the domain document; genx encodes it.

## 3. The template

<!-- file: gen/labels.go.tmpl -->
```gotemplate
// Code generated from labels by github.com/epistemer/genx/examples/labels/gen. DO NOT EDIT.

package {{.package.name}}

// l10n holds every label's text in the source language, by key.
var l10n = map[string]string{
{{- range .labels}}
	{{printf "%q" .key}}: {{printf "%q" .text}},
{{- end}}
}

// L10n returns the text of the label with the key, or "" if there is none.
func L10n(key string) string { return l10n[key] }

// The keys of the labels that have a name.
const (
{{- range .labels}}{{if .var}}
	{{.var}} = {{printf "%q" .key}}
{{- end}}{{end}}
)
```

- Start a Go file with the generated-code header; genx refuses one without
  it, and uses it to tell generated files from edited ones.
- `text/template` with no added functions. genx formats `.go` output with
  gofmt, so don't fuss over spacing.
- Several producers can feed one package, so declare nothing but what the
  domain lets you: for labels, each `var`, `L10n` and `l10n` (§11). The
  example's `l10n` map would not compile with one key twice, so its query
  keeps one label per key and refuses one key with two texts.

## 4. Test it without an app

`genxtest.Render` runs one generator on example files, with no manifest
and no producers, and returns what it would write. Compare it with a golden
file.

<!-- file: gen/gen_test.go -->
```go
package gen

import (
	"bytes"
	"flag"
	"os"
	"testing"

	"github.com/epistemer/genx/genxtest"
)

var update = flag.Bool("update", false, "rewrite the golden file")

// TestLabels renders the generator on a labels file, with no manifest, and
// compares the result with a golden file.
func TestLabels(t *testing.T) {
	files := genxtest.Render(t, ".", "labels", genxtest.Input{Path: "testdata/settings.labels.json"})
	got, ok := files["internal/settings/zz_settings_labels.go"]
	if !ok || len(files) != 1 {
		t.Fatalf("got files %v, want internal/settings/zz_settings_labels.go only", keys(files))
	}
	const golden = "testdata/zz_settings_labels.go.golden"
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func keys(m map[string][]byte) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}
```

To test what a generator refuses (a query's `error`), give `Render` a
`testing.TB` that records the failure instead of stopping. i18n's generator
tests its checks this way:

```go
type failure struct {
	testing.TB
	msg string
}

func (f *failure) Helper()                         {}
func (f *failure) Fatalf(format string, args ...any) { f.msg = fmt.Sprintf(format, args...) }

f := &failure{TB: t}
files := genxtest.Render(f, ".", "labels", genxtest.Input{Path: "testdata/clash.json"})
// files is nil, and f.msg holds genx's message with the query's error.
```

## 5. Parameters

A generator that needs something only the app knows, such as the directory
of the package it writes, declares a parameter (interface amendment A4).
Parameters are declared once per metafile and shared by its generators:

```yaml
version: 1

params:
  dir:
    doc: the models package's directory, from the module root
    default: models
  package:
    doc: the package's name; null means the last element of dir
    default: null
  table_prefix:
    doc: a prefix that table names carry and labels leave out
    default: ""

defs: |
  def pkg: $params.package // ($params.dir | split("/") | last);

generators:
  labels:
    doc: a label for every table
    needs: [sqlc.request/v1]
    emits: labels/v1
    units: |
      .["sqlc.request/v1"][0]
      | {domain: "labels/v1", producer: "models",
         package: {name: pkg, dir: $params.dir}, labels: [...]}
    out: '"\($params.dir)/zz_\(pkg).labels.json"'
```

- Every parameter needs a one-line `doc`, which `genx list` doesn't show
  but readers of the metafile do, and a `default`. Write `default: null`
  for one with no sensible default; a null default accepts any value.
- Queries read them as `$params`, in `defs` too: an object with every
  parameter, the app's value or else the default. Templates don't see
  `$params`; put what a template needs into the unit.
- An app's value must have the default's JSON type, unless the default is
  null. Check anything more in a query, and stop with `error`.
- [params.txtar](../../internal/e2e/testdata/script/params.txtar) runs this
  shape end to end.

An app also says how long a generator may take, next to `params`: `timeout: 2m`
in its `use` entry. Without one a generator's queries share 30 seconds.

Test with other values with `genxtest.RenderParams`; `Render` uses the
defaults:

```go
files := genxtest.RenderParams(t, ".", "labels",
	map[string]any{"dir": "internal/db", "table_prefix": "app_"},
	genxtest.Input{Path: "testdata/request.json", Domain: "sqlc.request/v1"})
```

An unknown parameter or a value of the wrong type fails the test, as it
fails genx.

## 6. Switch it on in an app

```yaml
use:
  - github.com/epistemer/genx/examples/labels/gen: [labels]
```

To set parameters, give the entry its map form; the list form keeps every
default:

```yaml
use:
  - example.com/models:
      generators: [labels]
      params: {dir: internal/db, table_prefix: app_}
```

`genx list` shows it in the app's order, with each parameter's value and
`(default)` after the ones the app didn't set; generators in the build that
the app hasn't switched on are listed after the steps.
