package plan

import (
	"fmt"
	"strings"

	"github.com/epistemer/genx/internal/domain"
)

// Step is one producer or generator, as the plan sees it.
type Step struct {
	Name  string // for messages, e.g. "producer settings" or "github.com/epistemer/i18n:labels"
	Needs []domain.Domain
	// After names steps that must have run before this one, whatever they
	// write (a producer's "after" key, interface amendment A5).
	After []string
	// Early names those of After that run twice, for the caller (Loosen):
	// once before this step, over what is written by then, and once in their
	// own place. The plan doesn't make the step wait for them.
	Early  []string
	Writes []domain.Domain // what the step is known, or guessed, to write
	Known  bool            // false: a producer whose writes are learned when it has run
	// Peeked marks Writes as a guess: a producer's domains read from files
	// a previous run left. A guess orders steps, but no error rests on it.
	Peeked bool
}

// Plan is a scheduler that orders producers and generators by domain dependencies.
type Plan struct {
	steps        []Step
	finished     []bool
	actualWrites [][]domain.Domain
	lenient      bool // Order: report the order, not missing domains
	// relaxed: a producer with "after" whose writes aren't known no longer
	// holds back steps that aren't its prerequisites. Next sets it only when
	// nothing is ready without it, so two such producers waiting for
	// different generators can't hold those generators back from each other.
	relaxed bool
}

// Loosen takes out of steps each "after" that could never hold, where the
// named step can do part of its work before: it reads a domain that this step
// writes, itself or through others, and that at least one other step writes
// which doesn't wait for this one. The name moves from After to Early, and the
// step waits for those other writers in its place (interface amendment A6).
//
// So an app's settings can run after the generator that writes a Go file for
// every labels file, the settings' own among them. Where nothing else writes a
// domain that the named step reads, it would have nothing to do before, and the
// "after" stays the cycle that Next reports.
func Loosen(steps []Step) []Step {
	out := make([]Step, len(steps))
	copy(out, steps)
	// The graph as the manifest has it: what is loosened for one step doesn't
	// change what another waits for, so no edge added here can close a cycle.
	g := &Plan{steps: steps, finished: make([]bool, len(steps))}
	for i, s := range steps {
		var after, early []string
		waits := map[string]bool{}
		for _, a := range s.After {
			w := g.named(a)
			if w < 0 || w == i || !g.waitsForAll(w, i) {
				after = append(after, a)
				continue
			}
			before, ok := g.writersBefore(w, i)
			if !ok {
				after = append(after, a)
				continue
			}
			early = append(early, a)
			for _, b := range before {
				waits[steps[b].Name] = true
			}
		}
		if len(early) == 0 {
			continue
		}
		for _, x := range steps { // in the manifest's order
			if waits[x.Name] && !contains(after, x.Name) {
				after = append(after, x.Name)
			}
		}
		out[i].After, out[i].Early = after, early
	}
	return out
}

// named returns the index of the step called name, or -1.
func (p *Plan) named(name string) int {
	for i, s := range p.steps {
		if s.Name == name {
			return i
		}
	}
	return -1
}

// writersBefore returns the steps that write what step w needs and don't wait
// for step i. ok is false when one of w's domains has no such writer.
func (p *Plan) writersBefore(w, i int) (before []int, ok bool) {
	for _, d := range p.steps[w].Needs {
		found := false
		for x := range p.steps {
			if x == i || x == w || !p.steps[x].Known || !writes(p.steps[x], d) || p.waitsForAll(x, i) {
				continue
			}
			if !p.steps[x].Peeked && !containsDomain(p.steps[x].Writes, d) {
				continue // it writes another major version, and that's no guess
			}
			found = true
			before = append(before, x)
		}
		if !found {
			return nil, false
		}
	}
	return before, len(before) > 0
}

// waitsForAll reports whether from waits for goal, directly or through others:
// an "after", or any writer of a domain that it needs. reaches follows one
// writer of each domain, which is enough to order the steps left.
func (p *Plan) waitsForAll(from, goal int) bool {
	seen := make([]bool, len(p.steps))
	stack := []int{from}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for y := range p.steps {
			if y == x || seen[y] || !(contains(p.steps[x].After, p.steps[y].Name) || p.writesFor(y, x)) {
				continue
			}
			if y == goal {
				return true
			}
			seen[y] = true
			stack = append(stack, y)
		}
	}
	return false
}

// writesFor reports whether y writes a domain that x needs.
func (p *Plan) writesFor(y, x int) bool {
	for _, d := range p.steps[x].Needs {
		if writes(p.steps[y], d) {
			return true
		}
	}
	return false
}

// writes reports whether s writes d's name, in any major version.
func writes(s Step, d domain.Domain) bool {
	for _, x := range s.Writes {
		if x.Name == d.Name {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// New checks what can be checked up front and returns a plan.
func New(steps []Step) (*Plan, error) {
	seen := make(map[string]bool, len(steps))
	copied := make([]Step, len(steps))
	for i, s := range steps {
		if seen[s.Name] {
			return nil, fmt.Errorf("two steps are named %s", s.Name)
		}
		seen[s.Name] = true
		copied[i] = s
		copied[i].Needs = append([]domain.Domain(nil), s.Needs...)
		copied[i].After = append([]string(nil), s.After...)
		copied[i].Writes = append([]domain.Domain(nil), s.Writes...)
	}
	for _, s := range copied {
		for _, a := range s.After {
			switch {
			case a == s.Name:
				return nil, fmt.Errorf("%s runs after itself", s.Name)
			case !seen[a]:
				return nil, fmt.Errorf("%s runs after %s, which isn't a step", s.Name, a)
			}
		}
	}
	return &Plan{
		steps:        copied,
		finished:     make([]bool, len(steps)),
		actualWrites: make([][]domain.Domain, len(steps)),
	}, nil
}

// Next returns the index of the next step to run: the lowest-indexed pending
// step none of whose needed domains has another pending writer that is
// Known, and, if it needs anything, with no pending unknown step that needs
// nothing. ok is false when no step is pending; then Next checks that every
// needed domain was written. An error means the remaining steps can't run
// (a cycle), or a step needs a domain nobody writes or writes in another
// major version.
func (p *Plan) Next() (i int, ok bool, err error) {
	if !p.pending() {
		if p.lenient {
			return 0, false, nil
		}
		return 0, false, p.checkAllWritten()
	}
	for _, relaxed := range []bool{false, true} {
		p.relaxed = relaxed
		for cand := range p.steps {
			if !p.finished[cand] && p.isReady(cand) {
				p.relaxed = false
				if err := p.validateChosen(cand); err != nil {
					return 0, false, err
				}
				return cand, true, nil
			}
		}
	}
	p.relaxed = false
	return 0, false, p.cycleError()
}

// Done records that step i ran and what it actually wrote (for a Known step,
// what it declared). It fails when an already-finished step needed one of these
// domains: that step ran too early.
func (p *Plan) Done(i int, wrote []domain.Domain) error {
	if i < 0 || i >= len(p.steps) {
		return fmt.Errorf("step index %d out of range", i)
	}
	if p.finished[i] {
		return fmt.Errorf("step %d is already finished", i)
	}
	for _, d := range wrote {
		for j := range p.steps {
			if j != i && p.finished[j] && containsDomain(p.steps[j].Needs, d) {
				return fmt.Errorf("%s needed %s, but ran before %s, which writes it; run genx again: the second run reads the domain from the file",
					p.steps[j].Name, d, p.steps[i].Name)
			}
		}
	}
	p.finished[i] = true
	p.actualWrites[i] = append([]domain.Domain(nil), wrote...)
	return nil
}

// Order returns the order a run would take, for genx list, without running
// anything: each step is taken to write what it is known or guessed to
// write. It reports cycles, not missing domains: a step whose producer
// hasn't run yet may need a domain nothing is known to write.
func Order(steps []Step) ([]int, error) {
	p, err := New(steps)
	if err != nil {
		return nil, err
	}
	p.lenient = true
	var order []int
	for {
		i, ok, err := p.Next()
		if err != nil {
			return nil, err
		}
		if !ok {
			return order, nil
		}
		order = append(order, i)
		if err := p.Done(i, p.steps[i].Writes); err != nil {
			return nil, err
		}
	}
}

func (p *Plan) pending() bool {
	for _, f := range p.finished {
		if !f {
			return true
		}
	}
	return false
}

// pendingAfter returns the steps cand must run after that haven't.
func (p *Plan) pendingAfter(cand int) []int {
	var out []int
	for _, a := range p.steps[cand].After {
		for w := range p.steps {
			if w != cand && !p.finished[w] && p.steps[w].Name == a {
				out = append(out, w)
			}
		}
	}
	return out
}

func (p *Plan) isReady(cand int) bool {
	if len(p.pendingAfter(cand)) > 0 {
		return false
	}
	for _, d := range p.steps[cand].Needs {
		if p.pendingKnownWriter(d, cand) >= 0 {
			return false
		}
	}
	// A step that needs anything also waits for every pending step whose
	// writes are unknown and that needs nothing itself: such a step can
	// always run, and it may write what this one needs. (One that has
	// needs of its own doesn't hold others back, so it can't cause a
	// deadlock; Done catches it if it turns out to write a needed domain.)
	if len(p.steps[cand].Needs) > 0 {
		for w := range p.steps {
			if w == cand || p.finished[w] || p.steps[w].Known || len(p.steps[w].Needs) > 0 {
				continue
			}
			// A producer that waits for steps can't run first, but it still
			// holds back every step that isn't one of its prerequisites:
			// those must run before it, the rest after it.
			if len(p.steps[w].After) > 0 && (p.relaxed || p.reaches(w, cand)) {
				continue
			}
			return false
		}
	}
	return true
}

// reaches reports whether goal is a pending step that from waits for,
// directly or through others: a pending "after", or a pending known writer
// of a domain.
func (p *Plan) reaches(from, goal int) bool {
	seen := make([]bool, len(p.steps))
	stack := p.waitsFor(from)
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if x == goal {
			return true
		}
		if !seen[x] {
			seen[x] = true
			stack = append(stack, p.waitsFor(x)...)
		}
	}
	return false
}

// waitsFor returns the pending steps cand waits for: its "after" steps and
// the known writers of the domains it needs.
func (p *Plan) waitsFor(cand int) []int {
	ws := p.pendingAfter(cand)
	for _, d := range p.steps[cand].Needs {
		if w := p.pendingKnownWriter(d, cand); w >= 0 {
			ws = append(ws, w)
		}
	}
	return ws
}

// pendingKnownWriter returns the lowest-indexed pending step other than
// except that is known (or guessed) to write d's name, in any major
// version, or -1. Ordering goes by name, so a stale guess of the major
// still orders a producer before its readers; validation compares majors.
func (p *Plan) pendingKnownWriter(d domain.Domain, except int) int {
	for w := range p.steps {
		if w == except || p.finished[w] || !p.steps[w].Known {
			continue
		}
		for _, x := range p.steps[w].Writes {
			if x.Name == d.Name {
				return w
			}
		}
	}
	return -1
}

// cycleError names the steps that wait on each other: those on a cycle of
// "needs a domain that a pending step writes" or "runs after a pending
// step", not the steps merely waiting behind one.
func (p *Plan) cycleError() error {
	var parts []string
	byAfter := false
	for cand := range p.steps {
		if p.finished[cand] || !p.reaches(cand, cand) {
			continue
		}
		// Name the edge that leads back to cand.
		for _, a := range p.pendingAfter(cand) {
			if a == cand || p.reaches(a, cand) {
				parts = append(parts, fmt.Sprintf("%s (runs after %s)", p.steps[cand].Name, p.steps[a].Name))
				byAfter = true
				break
			}
		}
		if len(parts) > 0 && strings.HasPrefix(parts[len(parts)-1], p.steps[cand].Name+" (runs after") {
			continue
		}
		for _, d := range p.steps[cand].Needs {
			if w := p.pendingKnownWriter(d, cand); w >= 0 && (w == cand || p.reaches(w, cand)) {
				parts = append(parts, fmt.Sprintf("%s (needs %s, written by %s)", p.steps[cand].Name, d, p.steps[w].Name))
				break
			}
		}
	}
	if byAfter {
		return fmt.Errorf("these steps wait for each other (a domain one needs, or an \"after\"): %s", strings.Join(parts, "; "))
	}
	return fmt.Errorf("these steps need each other's domains: %s", strings.Join(parts, "; "))
}

// validateChosen checks a step's needs when it is about to run. A need is
// settled by a finished step that wrote it, or a pending step known for
// sure to write it. While a pending step's writes are unknown or guessed,
// nothing is reported: checkAllWritten has the last word.
func (p *Plan) validateChosen(chosen int) error {
	if p.lenient {
		return nil
	}
	for _, d := range p.steps[chosen].Needs {
		if p.surelyWritten(d) || p.uncertainPending() {
			continue
		}
		return p.missing(chosen, d)
	}
	return nil
}

// checkAllWritten runs once every step has: each need must have been
// written by some step.
func (p *Plan) checkAllWritten() error {
	for i, s := range p.steps {
		for _, d := range s.Needs {
			if !p.surelyWritten(d) {
				return p.missing(i, d)
			}
		}
	}
	return nil
}

// MismatchError is returned when a step needs a domain that another step writes
// in a different major version.
type MismatchError struct {
	Step   string
	Writer string
	Need   domain.Domain
	Wrote  domain.Domain
}

func (e *MismatchError) Error() string {
	return fmt.Sprintf("%s needs %s, but %s writes %s", e.Step, e.Need, e.Writer, e.Wrote)
}

// missing reports a need nothing writes, naming a writer of another major
// version when there is one.
func (p *Plan) missing(i int, d domain.Domain) error {
	name := p.steps[i].Name
	for w := range p.steps {
		writes := p.actualWrites[w]
		if !p.finished[w] {
			if !p.steps[w].Known || p.steps[w].Peeked {
				continue
			}
			writes = p.steps[w].Writes
		}
		for _, x := range writes {
			if x.Name == d.Name && x.Major != d.Major {
				return &MismatchError{
					Step:   name,
					Writer: p.steps[w].Name,
					Need:   d,
					Wrote:  x,
				}
			}
		}
	}
	return fmt.Errorf("%s needs %s, which no step writes; add what writes it to genx.yaml, or remove what needs it", name, d)
}

// surelyWritten reports whether a finished step wrote d, or a pending step
// whose writes aren't a guess will.
func (p *Plan) surelyWritten(d domain.Domain) bool {
	for w := range p.steps {
		if p.finished[w] {
			if containsDomain(p.actualWrites[w], d) {
				return true
			}
		} else if p.steps[w].Known && !p.steps[w].Peeked && containsDomain(p.steps[w].Writes, d) {
			return true
		}
	}
	return false
}

// uncertainPending reports whether a pending step's writes are unknown or
// guessed.
func (p *Plan) uncertainPending() bool {
	for w := range p.steps {
		if !p.finished[w] && (!p.steps[w].Known || p.steps[w].Peeked) {
			return true
		}
	}
	return false
}

func containsDomain(list []domain.Domain, d domain.Domain) bool {
	for _, x := range list {
		if x == d {
			return true
		}
	}
	return false
}
