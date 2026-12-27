package run

import (
	"bytes"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/epistemer/genx/internal/manifest"
	"github.com/epistemer/genx/internal/paths"
	"github.com/epistemer/genx/internal/render"
)

// flushAfter makes the generators a producer runs after leave their files on
// disk the way a finished run would, so the producer finds them (interface.md
// §3, A5). Those generators have all rendered, so their outputs are final. It
// applies §7–8's rules to them, deletes the files the previous lock credits to
// them that they no longer write, writes the lock (the previous lock's lines,
// less those deleted, plus every file flushed so far in this run) and then the
// outputs whose bytes changed. The lock goes first, so a run that stops
// anywhere leaves no file genx would refuse to overwrite. Other leftovers are
// deleted at the end of the run, as before.
//
// early names the generators that run again after the producer (A6), and twice
// are their outputs for now. They are written like the others, and nothing of
// those generators is deleted yet: a file missing here may come with the domain
// files still to be written. Only the old name of a file that is written here
// goes, where the two names differ in case alone: one directory and one lock
// can't hold both.
//
// What it wrote and deleted is in prev when it returns, as the lock on disk has
// it, so the next flush and the end of the run start from there.
func (s *state) flushAfter(prev *lock, p manifest.Producer, early []string, twice []output) error {
	outs := slices.Clone(twice)
	produced := map[string]bool{}
	for _, o := range s.outputs {
		produced[o.path] = true
		if slices.Contains(p.After, o.step) {
			outs = append(outs, o)
		}
	}
	writes, folded := map[string]bool{}, map[string]bool{}
	for _, o := range outs {
		writes[o.path], folded[paths.Fold(o.path)] = true, true
	}
	// Files of these generators in the previous lock that this run no longer
	// writes, and the old names of files that it does, still on disk under
	// that name.
	var gone []string
	var problems []string
	for _, f := range prev.sorted() {
		renamed := folded[paths.Fold(f)] && !writes[f]
		unwritten := !produced[f] && !slices.Contains(early, prev.steps[f]) && slices.Contains(p.After, prev.steps[f])
		if !renamed && !unwritten {
			continue
		}
		actual, b, err := s.onDisk(f)
		if err != nil {
			return err
		}
		if actual != f {
			continue
		}
		if isGo(f) && !render.HasHeader(b) {
			problems = append(problems, fmt.Sprintf("%s, which %s wrote, is no longer generated, but it has lost its generated-code header, so it may hold edits; delete it or move it, then run genx again", f, prev.steps[f]))
			continue
		}
		gone = append(gone, f)
	}
	more, err := s.outputProblems(*prev, outs)
	if err != nil {
		return err
	}
	if problems = append(problems, more...); len(problems) > 0 {
		return fmt.Errorf("before producer %s, which runs after %s:\n%s", p.Name, strings.Join(p.After, ", "), strings.Join(problems, "\n"))
	}
	if len(outs) == 0 && len(gone) == 0 {
		return nil
	}

	next := lock{exists: true, steps: maps.Clone(prev.steps)}
	for _, f := range gone {
		delete(next.steps, f)
	}
	for _, o := range outs {
		next.set(o.path, o.step)
	}
	data := next.encode()
	if old, err := s.root.ReadFile(LockFile); err != nil || !bytes.Equal(old, data) {
		if err := s.writeFile(LockFile, data); err != nil {
			return fmt.Errorf("writing %s: %w", LockFile, err)
		}
	}
	for _, f := range gone {
		if err := s.root.Remove(filepath.FromSlash(f)); err != nil {
			return fmt.Errorf("deleting %s, which %s wrote: %w", f, prev.steps[f], err)
		}
		fmt.Fprintf(s.opts.Stdout, "deleted %s\n", f)
	}
	for _, o := range outs {
		if actual, old, err := s.onDisk(o.path); err == nil && actual == o.path && bytes.Equal(old, o.data) {
			continue
		}
		if err := s.writeFile(o.path, o.data); err != nil {
			return fmt.Errorf("%s: writing %s: %w", o.step, o.path, err)
		}
		fmt.Fprintf(s.opts.Stdout, "wrote %s\n", o.path)
	}
	*prev = next
	return nil
}
