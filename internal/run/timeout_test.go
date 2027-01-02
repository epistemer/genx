package run

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/epistemer/genx/internal/manifest"
)

// A use entry's timeout is for each of its generators, and genx's own stands
// where it gives none: genxtest, which has no manifest, runs under that one too.
func TestGeneratorTimeout(t *testing.T) {
	dir := t.TempDir()
	const gen = "{doc: d, needs: [a/v1], emits: b/v1, units: '{}', out: '\"zz_b.json\"'}"
	if err := os.WriteFile(filepath.Join(dir, MetaFile), []byte("version: 1\ngenerators:\n  x: "+gen+"\n  y: "+gen+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for given, want := range map[time.Duration]time.Duration{0: GeneratorTimeout, 3 * time.Minute: 3 * time.Minute, time.Second: time.Second} {
		gens, err := compileUse(manifest.Use{Package: "example.com/a", Generators: []string{"x", "y"}, Timeout: given}, dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range gens {
			if g.timeout != want {
				t.Errorf("given %v: %s has %v, want %v", given, g.step, g.timeout, want)
			}
		}
	}
	mf, root, err := readMetafile("example.com/a", dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if g, err := compile("example.com/a", mf, root, "x", nil); err != nil || g.timeout != GeneratorTimeout {
		t.Errorf("without an entry: %v, %v", g.timeout, err)
	}
}
