package losertree

import (
	"cmp"
	"testing"
)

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
