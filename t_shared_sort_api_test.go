package losertree

import (
	"cmp"
	"reflect"
	"testing"
)

// --- Init ---
//
// wantTree is the expected internal state of a tree after Init.
type wantTree[V cmp.Ordered] struct {
	leavesSlice []leaf[V]
	nodesSlice  []Index
	winner      Index
}

// initCase is one Init test case. Concrete values are supplied by the
// per-type <type>_init_test.go files.
type initCase[V cmp.Ordered] struct {
	name string
	in   []V
	want *wantTree[V]
}

// runInitTests executes Init cases for one generated variant.
func runInitTests[V cmp.Ordered](t *testing.T, s treeVariant[V], cases []initCase[V]) {
	t.Helper()

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, wI, wV := s.Init(test.in)

			if test.want == nil {
				if got != nil {
					t.Errorf("Init() = %+v, want nil", got)
				}
				if wI != 0 || wV != false {
					t.Errorf("Init() = (%d, %v), want (0, false)", wI, wV)
				}
				return
			}

			if got == nil {
				t.Fatal("Init() = nil, want non-nil")
			}

			checkInvariants(t, s, got)

			if !reflect.DeepEqual(got.leaves(), test.want.leavesSlice) {
				t.Errorf("leaves mismatch\n got: %+v\nwant: %+v",
					got.leaves(), test.want.leavesSlice)
			}
			if !reflect.DeepEqual(got.nodes(), test.want.nodesSlice) {
				t.Errorf("nodes mismatch\n got: %+v\nwant: %+v",
					got.nodes(), test.want.nodesSlice)
			}
			if got.winnerIndex() != test.want.winner {
				t.Errorf("winner = %d, want %d", got.winnerIndex(), test.want.winner)
			}

			// Pointer invariants (unsafe build only). Under -tags safe this
			// call does nothing: the safe tree has no cached pointers.
			checkPointerInvariants(t, got)

			// Return values must match internal state.
			if wI != got.winnerIndex() {
				t.Errorf("Init returned ind=%d, tree.winner=%d", wI, got.winnerIndex())
			}
			if !wV {
				t.Error("Init returned ok=false for non-nil tree")
			}
		})
	}
}

// --- Pop ---
//
// popStep is one expected step of a merge cycle.
type popStep[V cmp.Ordered] struct {
	cur V
	ind Index
	ok  bool
}

// popCase is one Pop/Upd/Kill merge-cycle test case. Concrete streams are
// supplied by the per-type <type>_pop_test.go files.
type popCase[V cmp.Ordered] struct {
	name    string
	streams [][]V
	want    []popStep[V]
}

// runPopTests executes merge-cycle cases for one generated variant.
func runPopTests[V cmp.Ordered](t *testing.T, s treeVariant[V], cases []popCase[V]) {
	t.Helper()

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			initial := make([]V, len(test.streams))
			rest := make([][]V, len(test.streams))
			for i, stream := range test.streams {
				initial[i] = stream[0]
				rest[i] = stream[1:]
			}
			tree, ind, ok := s.Init(initial)

			for i, want := range test.want {
				if ok != want.ok {
					t.Fatalf("step %d: ok=%v want %v", i, ok, want.ok)
				}
				if !ok {
					continue
				}
				if ind != want.ind {
					t.Errorf("step %d: ind=%d want %d", i, ind, want.ind)
				}
				if got := tree.leaves()[ind].v; got != want.cur {
					t.Errorf("step %d: val=%v want %v", i, got, want.cur)
				}

				if len(rest[ind]) > 0 {
					tree.Upd(rest[ind][0])
					rest[ind] = rest[ind][1:]
				} else {
					tree.Kill()
				}
				ind, ok = tree.Pop()

				checkInvariants(t, s, tree)
			}

			// Calling Pop on an exhausted tree must be a no-op (0, false),
			// not a panic and not a stale winner.
			if _, ok := tree.Pop(); ok {
				t.Error("Pop on exhausted tree should return ok=false")
			}
		})
	}
}

// --- Kill ---
//
// killCase is one Kill test case.
type killCase[V cmp.Ordered] struct {
	name string
	in   []V
	// wantDead is the winner index before Kill.
	wantDead Index
	// wantNext is the winner index after Pop.
	wantNext Index
}

// runKillTests verifies that Kill marks the winner dead,
// sets its value to the dead sentinel, leaves other leaves untouched, and
// that Pop advances to the next live winner.
func runKillTests[V cmp.Ordered](t *testing.T, s treeVariant[V], cases []killCase[V]) {
	t.Helper()

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			tree, ind, ok := s.Init(test.in)
			if !ok {
				t.Fatal("Init returned ok=false")
			}
			if ind != test.wantDead {
				t.Fatalf("winner ind = %d, want %d", ind, test.wantDead)
			}

			tree.Kill()

			if tree.leaves()[test.wantDead].alive {
				t.Errorf("leaf %d still alive after Kill", test.wantDead)
			}
			if tree.leaves()[test.wantDead].v != s.Dead {
				t.Errorf("leaf %d v = %v, want %v",
					test.wantDead, tree.leaves()[test.wantDead].v, s.Dead)
			}
			for i := range test.in {
				if i == test.wantDead {
					continue
				}
				if !tree.leaves()[i].alive {
					t.Errorf("Kill affected leaf %d", i)
				}
			}

			// After Kill, Pop must re-sort the tree and return the next live winner.
			next, ok := tree.Pop()
			if !ok {
				t.Fatal("Pop after Kill returned ok=false, want a new winner")
			}
			if next != test.wantNext {
				t.Errorf("winner ind = %d, want %d", next, test.wantNext)
			}

			checkInvariants(t, s, tree)
		})
	}
}

// --- Upd ---
//
// updCase is one Upd test case.
type updCase[V cmp.Ordered] struct {
	name string
	in   []V
	// wantUpd is the winner index before Upd.
	wantUpd Index
	next    V
	// wantNext is the winner index after Pop.
	wantNext Index
}

// runUpdTests verifies that Upd replaces the winner's value without touching
// its alive flag, and that the change propagates to the tree on the next Pop.
func runUpdTests[V cmp.Ordered](t *testing.T, s treeVariant[V], cases []updCase[V]) {
	t.Helper()

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			tree, ind, ok := s.Init(test.in)
			if !ok {
				t.Fatal("Init returned ok=false")
			}
			if ind != test.wantUpd {
				t.Fatalf("winner ind = %d, want %d", ind, test.wantUpd)
			}

			tree.Upd(test.next)
			if tree.leaves()[test.wantUpd].v != test.next {
				t.Errorf("leaf %d v = %v, want %v",
					test.wantUpd, tree.leaves()[test.wantUpd].v, test.next)
			}
			if !tree.leaves()[test.wantUpd].alive {
				t.Error("Upd marked the leaf dead")
			}

			next, ok := tree.Pop()
			if !ok || next != test.wantNext {
				t.Errorf("Pop = (%d, %v), want (%d, true)", next, ok, test.wantNext)
			}

			checkInvariants(t, s, tree)
		})
	}
}
