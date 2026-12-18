package markers

import (
	"github.com/marianogappa/screpdb/internal/cmdenrich"
	"github.com/marianogappa/screpdb/internal/models"
)

// The DSL for composing broad-match predicates. Each helper is a small,
// independently testable rule returning a Predicate — a factory producing a
// fresh PredicateState per invocation. States observe commands as they arrive
// and commit as soon as the answer is determinate; at the RuleDeadline any
// still-Pending state collapses to Rejected via Finalize().
//
// The combinators keep definitions.go reading as flat All(…) / Any(…) trees,
// so marker authors never see the state machinery.

// All matches iff every child matches. Empty All matches.
func All(ps ...Predicate) Predicate {
	return func() PredicateState {
		children := make([]PredicateState, len(ps))
		for i, p := range ps {
			children[i] = p()
		}
		return &allState{children: children}
	}
}

type allState struct{ children []PredicateState }

func (a *allState) Observe(f cmdenrich.EnrichedCommand) {
	for _, c := range a.children {
		c.Observe(f)
	}
}

func (a *allState) Decision(now int) TriState {
	pending := false
	for _, c := range a.children {
		switch c.Decision(now) {
		case Rejected:
			return Rejected
		case Pending:
			pending = true
		}
	}
	if pending {
		return Pending
	}
	return Matched
}

func (a *allState) Finalize() TriState {
	for _, c := range a.children {
		if c.Finalize() == Rejected {
			return Rejected
		}
	}
	return Matched
}

// Any matches iff at least one child matches. Empty Any never matches.
func Any(ps ...Predicate) Predicate {
	return func() PredicateState {
		children := make([]PredicateState, len(ps))
		for i, p := range ps {
			children[i] = p()
		}
		return &anyState{children: children}
	}
}

type anyState struct{ children []PredicateState }

func (a *anyState) Observe(f cmdenrich.EnrichedCommand) {
	for _, c := range a.children {
		c.Observe(f)
	}
}

func (a *anyState) Decision(now int) TriState {
	pending := false
	for _, c := range a.children {
		switch c.Decision(now) {
		case Matched:
			return Matched
		case Pending:
			pending = true
		}
	}
	if pending {
		return Pending
	}
	return Rejected
}

func (a *anyState) Finalize() TriState {
	for _, c := range a.children {
		if c.Finalize() == Matched {
			return Matched
		}
	}
	return Rejected
}

// Not inverts Matched/Rejected. Pending stays Pending.
func Not(p Predicate) Predicate {
	return func() PredicateState {
		return &notState{child: p()}
	}
}

type notState struct{ child PredicateState }

func (n *notState) Observe(f cmdenrich.EnrichedCommand) { n.child.Observe(f) }

func (n *notState) Decision(now int) TriState {
	switch n.child.Decision(now) {
	case Matched:
		return Rejected
	case Rejected:
		return Matched
	}
	return Pending
}

func (n *notState) Finalize() TriState {
	switch n.child.Finalize() {
	case Matched:
		return Rejected
	default:
		return Matched
	}
}

// Leaf predicates: each observes facts monotonically and self-commits as soon
// as its rule is decidable.

// commitState is a mixin for predicates whose answer is a single commit once a
// distinguishing fact arrives.
type commitState struct{ done TriState }

func (c *commitState) finalizeDefaultRejected() TriState {
	if c.done == Pending {
		return Rejected
	}
	return c.done
}

func FirstBuildExists(subject string) Predicate {
	return func() PredicateState {
		return &firstBuildExistsState{subject: subject}
	}
}

type firstBuildExistsState struct {
	commitState
	subject string
}

func (s *firstBuildExistsState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindMakeBuilding && f.Subject == s.subject {
		s.done = Matched
	}
}

func (s *firstBuildExistsState) Decision(int) TriState { return s.done }
func (s *firstBuildExistsState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// FirstProduceExists matches on Train or Unit Morph of `subject`.
func FirstProduceExists(subject string) Predicate {
	return func() PredicateState {
		return &firstProduceExistsState{subject: subject}
	}
}

type firstProduceExistsState struct {
	commitState
	subject string
}

func (s *firstProduceExistsState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindMakeUnit && f.Subject == s.subject {
		s.done = Matched
	}
}

func (s *firstProduceExistsState) Decision(int) TriState { return s.done }
func (s *firstProduceExistsState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// ProduceCountAtLeast is time-agnostic — anchored to the running tally, not to
// a build or second — and backs unit-mass signatures like "10+ Scouts".
func ProduceCountAtLeast(subject string, n int) Predicate {
	return func() PredicateState {
		return &produceCountAtLeastState{subject: subject, want: n}
	}
}

type produceCountAtLeastState struct {
	commitState
	subject string
	want    int
	count   int
}

func (s *produceCountAtLeastState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindMakeUnit && f.Subject == s.subject {
		s.count++
		if s.count >= s.want {
			s.done = Matched
		}
	}
}

func (s *produceCountAtLeastState) Decision(int) TriState { return s.done }
func (s *produceCountAtLeastState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// BuildCountAtLeast is the building analogue of ProduceCountAtLeast, with no
// time bound, for whole-game signatures whose verdict is independent of when
// the builds land. Opening-minute double-tap spam is already collapsed upstream
// (see BuildDedupGapSeconds).
func BuildCountAtLeast(subject string, n int) Predicate {
	return func() PredicateState {
		return &buildCountAtLeastState{subject: subject, want: n}
	}
}

type buildCountAtLeastState struct {
	commitState
	subject string
	want    int
	count   int
}

func (s *buildCountAtLeastState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindMakeBuilding && f.Subject == s.subject {
		s.count++
		if s.count >= s.want {
			s.done = Matched
		}
	}
}

func (s *buildCountAtLeastState) Decision(int) TriState { return s.done }
func (s *buildCountAtLeastState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// HPUpgradeExists matches any tiered weapon/armor/shield upgrade. Used via
// Not() for Never-Upgraded: only HP upgrades count as "upgrading", every other
// upgrade is a research (see NonHPUpgradeExists).
func HPUpgradeExists() Predicate {
	return func() PredicateState { return &upgradeExistsState{wantHP: true} }
}

// NonHPUpgradeExists matches any upgrade outside the HP Upgrades tab. Combined
// with TechExists via Any() for Never-Researched: these are conceptually
// researches, split across tabs only for chart readability.
func NonHPUpgradeExists() Predicate {
	return func() PredicateState { return &upgradeExistsState{wantHP: false} }
}

type upgradeExistsState struct {
	commitState
	wantHP bool
}

func (s *upgradeExistsState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindUpgrade && models.IsHPUpgrade(f.Subject) == s.wantHP {
		s.done = Matched
	}
}

func (s *upgradeExistsState) Decision(int) TriState { return s.done }
func (s *upgradeExistsState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// UpgradeStarted matches once the player starts the named upgrade.
func UpgradeStarted(name string) Predicate {
	return func() PredicateState { return &upgradeStartedState{name: name} }
}

type upgradeStartedState struct {
	commitState
	name string
}

func (s *upgradeStartedState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done == Pending && f.Kind == cmdenrich.KindUpgrade && f.Subject == s.name {
		s.done = Matched
	}
}

func (s *upgradeStartedState) Decision(int) TriState { return s.done }
func (s *upgradeStartedState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// Used via Not() for the Never-Researched marker.
func TechExists() Predicate {
	return func() PredicateState { return &techExistsState{} }
}

type techExistsState struct{ commitState }

func (s *techExistsState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindTech {
		s.done = Matched
	}
}

func (s *techExistsState) Decision(int) TriState { return s.done }
func (s *techExistsState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// Used via Not() for the Never-Used-Hotkeys marker.
func HotkeyExists() Predicate {
	return func() PredicateState { return &hotkeyExistsState{} }
}

type hotkeyExistsState struct{ commitState }

func (s *hotkeyExistsState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindHotkey {
		s.done = Matched
	}
}

func (s *hotkeyExistsState) Decision(int) TriState { return s.done }
func (s *hotkeyExistsState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// Strictly before maxSecond.
func FirstBuildBefore(subject string, maxSecond int) Predicate {
	return func() PredicateState {
		return &firstBuildBeforeState{subject: subject, max: maxSecond}
	}
}

type firstBuildBeforeState struct {
	commitState
	subject string
	max     int
}

func (s *firstBuildBeforeState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindMakeBuilding && f.Subject == s.subject {
		if f.Second < s.max {
			s.done = Matched
		} else {
			s.done = Rejected
		}
	}
}

func (s *firstBuildBeforeState) Decision(now int) TriState {
	if s.done != Pending {
		return s.done
	}
	if now >= s.max {
		return Rejected
	}
	return Pending
}

func (s *firstBuildBeforeState) Finalize() TriState { return s.finalizeDefaultRejected() }

// At or after minSecond.
func FirstBuildAtOrAfter(subject string, minSecond int) Predicate {
	return func() PredicateState {
		return &firstBuildAtOrAfterState{subject: subject, min: minSecond}
	}
}

type firstBuildAtOrAfterState struct {
	commitState
	subject string
	min     int
}

func (s *firstBuildAtOrAfterState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind == cmdenrich.KindMakeBuilding && f.Subject == s.subject {
		if f.Second >= s.min {
			s.done = Matched
		} else {
			s.done = Rejected
		}
	}
}

func (s *firstBuildAtOrAfterState) Decision(int) TriState { return s.done }
func (s *firstBuildAtOrAfterState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// BuildBefore matches if `a` is built AND either `b` is never built or a < b.
// Leverages monotonic arrival: whichever of a/b is observed first wins.
func BuildBefore(a, b string) Predicate {
	return func() PredicateState {
		return &buildBeforeState{a: a, b: b}
	}
}

type buildBeforeState struct {
	commitState
	a, b string
}

func (s *buildBeforeState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind != cmdenrich.KindMakeBuilding {
		return
	}
	switch f.Subject {
	case s.a:
		s.done = Matched
	case s.b:
		s.done = Rejected
	}
}

func (s *buildBeforeState) Decision(int) TriState { return s.done }
func (s *buildBeforeState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// Half-open window (firstBuild(ref), firstBuild(ref)+maxGap]. Both must exist.
func BuildAfterWithin(after, ref string, maxGap int) Predicate {
	return func() PredicateState {
		return &buildAfterWithinState{after: after, ref: ref, maxGap: maxGap, refSec: -1}
	}
}

type buildAfterWithinState struct {
	commitState
	after, ref string
	maxGap     int
	refSec     int // -1 until observed
}

func (s *buildAfterWithinState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind != cmdenrich.KindMakeBuilding {
		return
	}
	switch f.Subject {
	case s.ref:
		if s.refSec < 0 {
			s.refSec = f.Second
		}
	case s.after:
		if s.refSec < 0 {
			s.done = Rejected
			return
		}
		gap := f.Second - s.refSec
		if gap > 0 && gap <= s.maxGap {
			s.done = Matched
		} else {
			s.done = Rejected
		}
	}
}

func (s *buildAfterWithinState) Decision(now int) TriState {
	if s.done != Pending {
		return s.done
	}
	if s.refSec >= 0 && now-s.refSec > s.maxGap {
		return Rejected
	}
	return Pending
}

func (s *buildAfterWithinState) Finalize() TriState { return s.finalizeDefaultRejected() }

func NoProduceBeforeBuild(unit, refSubject string) Predicate {
	return func() PredicateState {
		return &noProduceBeforeBuildState{unit: unit, ref: refSubject}
	}
}

type noProduceBeforeBuildState struct {
	commitState
	unit, ref        string
	sawProduceBefore bool
}

func (s *noProduceBeforeBuildState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	switch f.Kind {
	case cmdenrich.KindMakeUnit:
		if f.Subject == s.unit {
			s.sawProduceBefore = true
		}
	case cmdenrich.KindMakeBuilding:
		if f.Subject == s.ref {
			if s.sawProduceBefore {
				s.done = Rejected
			} else {
				s.done = Matched
			}
		}
	}
}

func (s *noProduceBeforeBuildState) Decision(int) TriState { return s.done }
func (s *noProduceBeforeBuildState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// Used negated to keep a single-production-structure opener honest: a "1 Gate
// Reaver" that already has two Gateways by reaver time is really a 2-Gate build.
func NthBuildBeforeFirstProduce(buildSubject string, n int, produceUnit string) Predicate {
	return func() PredicateState {
		return &nthBuildBeforeFirstProduceState{build: buildSubject, n: n, unit: produceUnit}
	}
}

type nthBuildBeforeFirstProduceState struct {
	commitState
	build, unit string
	n, builds   int
}

func (s *nthBuildBeforeFirstProduceState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	switch f.Kind {
	case cmdenrich.KindMakeBuilding:
		if f.Subject == s.build {
			s.builds++
			if s.builds >= s.n {
				s.done = Matched
			}
		}
	case cmdenrich.KindMakeUnit:
		if f.Subject == s.unit && s.builds < s.n {
			s.done = Rejected
		}
	}
}

func (s *nthBuildBeforeFirstProduceState) Decision(int) TriState { return s.done }
func (s *nthBuildBeforeFirstProduceState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// Strictly before the first Build(refSubject), which must happen.
func ProduceBeforeBuild(unit, refSubject string) Predicate {
	return func() PredicateState {
		return &produceBeforeBuildState{unit: unit, ref: refSubject}
	}
}

type produceBeforeBuildState struct {
	commitState
	unit, ref  string
	sawProduce bool
}

func (s *produceBeforeBuildState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	switch f.Kind {
	case cmdenrich.KindMakeUnit:
		if f.Subject == s.unit {
			s.sawProduce = true
		}
	case cmdenrich.KindMakeBuilding:
		if f.Subject == s.ref {
			if s.sawProduce {
				s.done = Matched
			} else {
				s.done = Rejected
			}
		}
	}
}

func (s *produceBeforeBuildState) Decision(int) TriState { return s.done }
func (s *produceBeforeBuildState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// ProduceCountBeforeBuild matches EXACTLY n Produce(unit) strictly before the
// first Build(refSubject). The early-game spam filter (internal/earlyfilter)
// drops engine-impossible morphs, so Zerg build orders can key off this count
// alone — no timing windows, no race-against-clock heuristics.
func ProduceCountBeforeBuild(unit, refSubject string, n int) Predicate {
	return func() PredicateState {
		return &produceCountBeforeBuildState{unit: unit, ref: refSubject, want: n}
	}
}

type produceCountBeforeBuildState struct {
	commitState
	unit, ref string
	want      int
	// produces buffers each Produce until the ref Build lands, and resolves by
	// game time rather than observation order: the build-dedup tail (see
	// player_marker.go enqueueDedup) holds a Build fact for a few seconds, during
	// which a unit morphed just AFTER the building would be miscounted as before
	// it — inflating "9 Overpool" into "10 Pool".
	produces    []produceObservation
	refSeen     bool
	refFrame    int32
	refSecond   int
	cutoffFrame int32
	exact       bool
}

type produceObservation struct {
	frame  int32
	second int
	count  int
}

// droneTravelGraceFrames is how long after the Build click a Drone morph still
// lands before the building does: the builder Drone is usually already beside
// the spot (engine median 1.3s from the last click to placement), so a Drone
// ordered in that gap is part of the supply the building goes down at. 36
// frames maximised agreement with the engine's placement-time Drone count over
// 8k ladder Pools.
const droneTravelGraceFrames = 36

func (s *produceCountBeforeBuildState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if s.refSeen && f.Frame > s.cutoffFrame {
		s.resolve()
		return
	}
	switch f.Kind {
	case cmdenrich.KindMakeUnit:
		if f.Subject == s.unit {
			s.produces = append(s.produces, produceObservation{frame: f.Frame, second: f.Second, count: factUnitCount(f)})
		}
	case cmdenrich.KindMakeBuilding:
		if f.Subject == s.ref && !s.refSeen {
			s.refSeen, s.refFrame, s.refSecond, s.cutoffFrame, s.exact = true, f.Frame, f.Second, f.Frame, f.Exact
			if s.unit == subjDrone && f.Frame > 0 && !f.Exact {
				s.cutoffFrame = f.Frame + droneTravelGraceFrames
			}
			if s.cutoffFrame == s.refFrame {
				s.resolve()
			}
		}
	}
}

func (s *produceCountBeforeBuildState) resolve() {
	count := 0
	for _, p := range s.produces {
		if s.countsBeforeRef(p) {
			count += p.count
		}
	}
	if s.want == count {
		s.done = Matched
	} else {
		s.done = Rejected
	}
}

func (s *produceCountBeforeBuildState) countsBeforeRef(p produceObservation) bool {
	if s.exact {
		return p.frame < s.refFrame
	}
	if s.cutoffFrame == s.refFrame {
		return p.second < s.refSecond
	}
	return p.frame <= s.cutoffFrame
}

func factUnitCount(f cmdenrich.EnrichedCommand) int {
	if f.Count > 1 {
		return f.Count
	}
	return 1
}

func (s *produceCountBeforeBuildState) Decision(int) TriState { return s.done }
func (s *produceCountBeforeBuildState) Finalize() TriState {
	if s.done == Pending && s.refSeen {
		s.resolve()
	}
	return s.finalizeDefaultRejected()
}

// ProduceCountAtLeastBeforeBuild is ProduceCountBeforeBuild with a >= threshold
// instead of an exact count, for the residual catch-alls that claim the greedy
// tail of the drone ladder (supply >= 13) the exact rungs don't.
func ProduceCountAtLeastBeforeBuild(unit, refSubject string, n int) Predicate {
	return func() PredicateState {
		return &produceCountAtLeastBeforeBuildState{unit: unit, ref: refSubject, want: n}
	}
}

type produceCountAtLeastBeforeBuildState struct {
	commitState
	unit, ref string
	want      int
	count     int
}

func (s *produceCountAtLeastBeforeBuildState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	switch f.Kind {
	case cmdenrich.KindMakeUnit:
		if f.Subject == s.unit {
			s.count += factUnitCount(f)
			if s.count >= s.want {
				s.done = Matched
			}
		}
	case cmdenrich.KindMakeBuilding:
		if f.Subject == s.ref {
			// The first ref build with too few produced can never reach the threshold.
			if s.count < s.want {
				s.done = Rejected
			} else {
				s.done = Matched
			}
		}
	}
}

func (s *produceCountAtLeastBeforeBuildState) Decision(int) TriState { return s.done }
func (s *produceCountAtLeastBeforeBuildState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// BuildCountBeforeFirstBuildOf matches EXACTLY n Build(subject) strictly before
// the first Build(refSubject), compared by game second (not observation order)
// so the build-dedup tail can't miscount a building placed a second or two from
// the reference.
//
// Used by the Terran openers to name "N Fact Expand" deterministically:
// the starting CC is not a build command, the same convention Zerg uses for the
// Hatchery. Rejected if the ref is never built — the no-expansion case has its
// own rule.
func BuildCountBeforeFirstBuildOf(subject, refSubject string, n int) Predicate {
	return func() PredicateState {
		return &buildCountBeforeBuildState{subject: subject, ref: refSubject, want: n}
	}
}

type buildCountBeforeBuildState struct {
	commitState
	subject, ref string
	want         int
	seconds      []int
}

func (s *buildCountBeforeBuildState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending || f.Kind != cmdenrich.KindMakeBuilding {
		return
	}
	switch f.Subject {
	case s.subject:
		s.seconds = append(s.seconds, f.Second)
	case s.ref:
		count := 0
		for _, sec := range s.seconds {
			if f.Exact || sec < f.Second {
				count++
			}
		}
		if count == s.want {
			s.done = Matched
		} else {
			s.done = Rejected
		}
	}
}

func (s *buildCountBeforeBuildState) Decision(int) TriState { return s.done }
func (s *buildCountBeforeBuildState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// BuildCountAtLeastBeforeFirstBuildOf is the "6+" top rung of the N-Fact-Expa
// ladder. It only decides when the ref building arrives: Matched if count >=
// want at that point, Rejected otherwise. If the ref is never built, Finalize
// returns Rejected — a "before expansion" predicate requires an expansion.
func BuildCountAtLeastBeforeFirstBuildOf(subject, refSubject string, n int) Predicate {
	return func() PredicateState {
		return &buildCountAtLeastBeforeBuildState{subject: subject, ref: refSubject, want: n}
	}
}

type buildCountAtLeastBeforeBuildState struct {
	commitState
	subject, ref string
	want, count  int
}

func (s *buildCountAtLeastBeforeBuildState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending || f.Kind != cmdenrich.KindMakeBuilding {
		return
	}
	switch f.Subject {
	case s.subject:
		s.count++
	case s.ref:
		if s.count >= s.want {
			s.done = Matched
		} else {
			s.done = Rejected
		}
	}
}

func (s *buildCountAtLeastBeforeBuildState) Decision(int) TriState { return s.done }
func (s *buildCountAtLeastBeforeBuildState) Finalize() TriState    { return s.finalizeDefaultRejected() }

// NthBuildWithinGapOfFirst detects a Starport cluster: several built in quick
// succession regardless of the opening before them, which is what separates the
// air opener from a lone tech Starport added to a mech build.
func NthBuildWithinGapOfFirst(subject string, n, maxGap int) Predicate {
	return func() PredicateState {
		return &nthBuildWithinGapState{subject: subject, n: n, maxGap: maxGap, firstSec: -1}
	}
}

type nthBuildWithinGapState struct {
	commitState
	subject   string
	n, maxGap int
	firstSec  int
	count     int
}

func (s *nthBuildWithinGapState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending || f.Kind != cmdenrich.KindMakeBuilding || f.Subject != s.subject {
		return
	}
	s.count++
	if s.firstSec < 0 {
		s.firstSec = f.Second
	}
	if s.count >= s.n {
		if f.Second-s.firstSec <= s.maxGap {
			s.done = Matched
		} else {
			s.done = Rejected
		}
	}
}

func (s *nthBuildWithinGapState) Decision(now int) TriState {
	if s.done == Pending && s.firstSec >= 0 && now-s.firstSec > s.maxGap {
		return Rejected
	}
	return s.done
}
func (s *nthBuildWithinGapState) Finalize() TriState { return s.finalizeDefaultRejected() }

// Second strictly less than maxSecond.
func CountBuildsBefore(subject string, n, maxSecond int) Predicate {
	return func() PredicateState {
		return &countBuildsBeforeState{subject: subject, n: n, max: maxSecond}
	}
}

type countBuildsBeforeState struct {
	commitState
	subject string
	n, max  int
	count   int
}

func (s *countBuildsBeforeState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind != cmdenrich.KindMakeBuilding || f.Subject != s.subject {
		return
	}
	if f.Second >= s.max {
		if s.count < s.n {
			s.done = Rejected
		}
		return
	}
	s.count++
	if s.count >= s.n {
		s.done = Matched
	}
}

func (s *countBuildsBeforeState) Decision(now int) TriState {
	if s.done != Pending {
		return s.done
	}
	if now >= s.max {
		return Rejected
	}
	return Pending
}

func (s *countBuildsBeforeState) Finalize() TriState { return s.finalizeDefaultRejected() }

// BuildCountEqualsBefore backs the per-Factory / per-Barracks composition
// buckets. Rejects early on the (n+1)-th build, but otherwise defers to the
// deadline: fewer than n is only knowable once time is up.
func BuildCountEqualsBefore(subject string, n, maxSecond int) Predicate {
	return func() PredicateState {
		return &countBuildsEqualsBeforeState{subject: subject, n: n, max: maxSecond}
	}
}

type countBuildsEqualsBeforeState struct {
	commitState
	subject string
	n, max  int
	count   int
}

func (s *countBuildsEqualsBeforeState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind != cmdenrich.KindMakeBuilding || f.Subject != s.subject || f.Second >= s.max {
		return
	}
	s.count++
	if s.count > s.n {
		s.done = Rejected
	}
}

func (s *countBuildsEqualsBeforeState) Decision(now int) TriState {
	if s.done != Pending {
		return s.done
	}
	if now >= s.max {
		if s.count == s.n {
			return Matched
		}
		return Rejected
	}
	return Pending
}

func (s *countBuildsEqualsBeforeState) Finalize() TriState {
	if s.done == Rejected {
		return Rejected
	}
	if s.count == s.n {
		return Matched
	}
	return Rejected
}

// Commits early once the threshold is reached; rejects at the deadline if not.
func ProduceCountAtLeastBefore(unit string, n, maxSecond int) Predicate {
	return func() PredicateState {
		return &produceCountAtLeastBeforeState{unit: unit, n: n, max: maxSecond}
	}
}

type produceCountAtLeastBeforeState struct {
	commitState
	unit   string
	n, max int
	count  int
}

func (s *produceCountAtLeastBeforeState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind != cmdenrich.KindMakeUnit || f.Subject != s.unit || f.Second >= s.max {
		return
	}
	s.count++
	if s.count >= s.n {
		s.done = Matched
	}
}

func (s *produceCountAtLeastBeforeState) Decision(now int) TriState {
	if s.done != Pending {
		return s.done
	}
	if now >= s.max {
		return Rejected
	}
	return Pending
}

func (s *produceCountAtLeastBeforeState) Finalize() TriState { return s.finalizeDefaultRejected() }

// ProduceCountAtMostBefore rejects early on the (n+1)-th unit but otherwise
// defaults to Matched: an upper bound is only confirmable once the window closes.
func ProduceCountAtMostBefore(unit string, n, maxSecond int) Predicate {
	return func() PredicateState {
		return &produceCountAtMostBeforeState{unit: unit, n: n, max: maxSecond}
	}
}

type produceCountAtMostBeforeState struct {
	commitState
	unit   string
	n, max int
	count  int
}

func (s *produceCountAtMostBeforeState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind != cmdenrich.KindMakeUnit || f.Subject != s.unit || f.Second >= s.max {
		return
	}
	s.count++
	if s.count > s.n {
		s.done = Rejected
	}
}

func (s *produceCountAtMostBeforeState) Decision(now int) TriState {
	if s.done != Pending {
		return s.done
	}
	if now >= s.max {
		return Matched
	}
	return Pending
}

func (s *produceCountAtMostBeforeState) Finalize() TriState {
	if s.done == Rejected {
		return Rejected
	}
	return Matched
}

// Predominant backs the bio-vs-mech composition split. Either side can still
// grow, so the verdict always defers to the deadline.
func Predominant(units, over []string, maxSecond int) Predicate {
	return func() PredicateState {
		inA := make(map[string]struct{}, len(units))
		for _, u := range units {
			inA[u] = struct{}{}
		}
		inB := make(map[string]struct{}, len(over))
		for _, u := range over {
			inB[u] = struct{}{}
		}
		return &predominantState{inA: inA, inB: inB, max: maxSecond}
	}
}

type predominantState struct {
	inA, inB   map[string]struct{}
	max        int
	aCnt, bCnt int
}

func (s *predominantState) Observe(f cmdenrich.EnrichedCommand) {
	if f.Kind != cmdenrich.KindMakeUnit || f.Second >= s.max {
		return
	}
	if _, ok := s.inA[f.Subject]; ok {
		s.aCnt++
	} else if _, ok := s.inB[f.Subject]; ok {
		s.bCnt++
	}
}

func (s *predominantState) verdict() TriState {
	if s.aCnt > s.bCnt {
		return Matched
	}
	return Rejected
}

func (s *predominantState) Decision(now int) TriState {
	if now >= s.max {
		return s.verdict()
	}
	return Pending
}

func (s *predominantState) Finalize() TriState { return s.verdict() }

// The n-th Build(subject) must exist and precede the first build of every
// member of `others`.
func NthBuildBeforeAll(subject string, n int, others []string) Predicate {
	return func() PredicateState {
		set := make(map[string]struct{}, len(others))
		for _, o := range others {
			set[o] = struct{}{}
		}
		return &nthBuildBeforeAllState{subject: subject, n: n, others: set}
	}
}

// NthDistinctBuildBeforeAll is NthBuildBeforeAll counting a build only minGap seconds or more after the last one
// counted: an order placed again right after the first, because the worker could not place it, is the same building.
func NthDistinctBuildBeforeAll(subject string, n, minGap int, others []string) Predicate {
	inner := NthBuildBeforeAll(subject, n, others)
	return func() PredicateState {
		s := inner().(*nthBuildBeforeAllState)
		s.minGap = minGap
		return s
	}
}

type nthBuildBeforeAllState struct {
	commitState
	subject     string
	n           int
	others      map[string]struct{}
	subjCount   int
	otherSeen   bool
	minGap      int
	lastCounted int
}

func (s *nthBuildBeforeAllState) Observe(f cmdenrich.EnrichedCommand) {
	if s.done != Pending {
		return
	}
	if f.Kind != cmdenrich.KindMakeBuilding {
		return
	}
	if _, isOther := s.others[f.Subject]; isOther {
		s.otherSeen = true
		return
	}
	if f.Subject != s.subject {
		return
	}
	if s.subjCount > 0 && f.Second-s.lastCounted < s.minGap {
		return
	}
	s.subjCount++
	s.lastCounted = f.Second
	if s.subjCount >= s.n {
		if s.otherSeen {
			s.done = Rejected
		} else {
			s.done = Matched
		}
	}
}

func (s *nthBuildBeforeAllState) Decision(int) TriState { return s.done }
func (s *nthBuildBeforeAllState) Finalize() TriState    { return s.finalizeDefaultRejected() }
