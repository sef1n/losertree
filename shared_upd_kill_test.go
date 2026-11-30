package losertree

import (
	"cmp"
	"testing"
)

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
