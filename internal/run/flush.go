package run

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/epistemer/genx/internal/manifest"
)

// flushAfter writes the outputs of the generators a producer runs after, so
// the producer finds them on disk (interface.md §3, A5). It applies the rules
// of §7-8 to those outputs only, writes the ones whose bytes changed, and
// writes the lock with them added to the previous lock's lines, so a run that
// stops at the producer leaves nothing genx would refuse to overwrite. Leftover
// output is deleted at the end of the run, as before: the producer can still
// see a file a generator no longer writes until the next run.
func (s *state) flushAfter(prev lock, p manifest.Producer) error {
	var outs []output
	for _, o := range s.outputs {
		if slices.Contains(p.After, o.step) {
			outs = append(outs, o)
		}
	}
	if len(outs) == 0 {
		return nil
	}
	problems, err := s.outputProblems(prev, outs)
	if err != nil {
		return err
	}
	if len(problems) > 0 {
		return fmt.Errorf("producer %s runs after %s: %s", p.Name, strings.Join(p.After, ", "), errors.New(strings.Join(problems, "\n")))
	}
	for _, o := range outs {
		if old, err := s.root.ReadFile(filepath.FromSlash(o.path)); err == nil && bytes.Equal(old, o.data) {
			continue
		}
		if err := s.writeFile(o.path, o.data); err != nil {
			return fmt.Errorf("%s: writing %s: %w", o.step, o.path, err)
		}
		fmt.Fprintf(s.opts.Stdout, "wrote %s\n", o.path)
	}
	partial := lock{exists: true, steps: map[string]string{}}
	for k, v := range prev.steps {
		partial.steps[k] = v
	}
	for _, o := range outs {
		partial.steps[o.path] = o.step
	}
	data := partial.encode()
	if old, err := s.root.ReadFile(LockFile); err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err := s.writeFile(LockFile, data); err != nil {
		return fmt.Errorf("writing %s: %w", LockFile, err)
	}
	return nil
}
