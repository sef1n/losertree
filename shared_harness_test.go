package losertree

import (
	"cmp"
	"testing"
	"unsafe"
)

// streamTree is the public streaming API shared by every generated tree variant.
type streamTree[V cmp.Ordered] interface {
	Upd(next V)
	Kill()
	Pop() (Index, bool)
}

// treeInternals adds white-box access to the internals needed by checkInvariants.
// Every generated variant needs a tiny adapter implementing this interface.
type treeInternals[V cmp.Ordered] interface {
	streamTree[V]

	leaves() []leaf[V]
	nodes() []Index
	winnerIndex() Index
	nodesPointer() *Index
	leavesPointer() *leaf[V]
}

// treeVariant describes one generated tree variant for the shared, type-agnostic
// test runners. Test cases themselves live in <type>_*_test.go files.
type treeVariant[V cmp.Ordered] struct {
	// Name is the variant name, e.g. "Int".
	Name string

	// Dead is the value used by the generated deadVal<Variant> sentinel.
	// Invariants rely on it: a dead leaf must always carry exactly this value.
	Dead V

	// Init builds a tree and returns it as a treeInternals.
	Init func(values []V) (treeInternals[V], Index, bool)
}

// checkInvariants verifies every property that unsafe pointer arithmetic
// in Pop, Upd, and Kill relies on. O(k). Test/fuzz only.
//
// If any of these break, the tree may read or write foreign memory:
// indLeaf / indNode do no bounds checking.
func checkInvariants[V cmp.Ordered](t *testing.T, s treeVariant[V], tree treeInternals[V]) {
	t.Helper()

	leaves := tree.leaves()
	nodes := tree.nodes()
	ll := len(leaves)
	nl := len(nodes)

	// (1) Slice && pointer aliasing.
	// Pop reads/writes through *Ptr but
	// GC keeps the array alive only via the Slice header.
	// Divergence here means a silent use-after-free.
	if tree.nodesPointer() != unsafe.SliceData(nodes) {
		t.Fatalf("nodesPtr != unsafe.SliceData(nodesSlice)")
	}
	if tree.leavesPointer() != unsafe.SliceData(leaves) {
		t.Fatalf("leavesPtr != unsafe.SliceData(leavesSlice)")
	}

	// (2) Layout.
	// Pop computes the walk start as (winner + nl) >> 1;
	// this requires len(nodes) == 2*len(leaves).
	if nl != 2*ll {
		t.Fatalf("len(nodes)=%d, want 2*len(leaves)=%d", nl, 2*ll)
	}

	// (3) Every node value is a valid leaf index.
	// popBattle returns one of its inputs,
	// so this holds iff winner stays in range (see (4)).
	for i, n := range nodes {
		if n < 0 || int(n) >= ll {
			t.Fatalf("nodes[%d]=%d out of [0,%d)", i, n, ll)
		}
	}

	// (4) Winner is a valid leaf index.
	if w := tree.winnerIndex(); w < 0 || int(w) >= ll {
		t.Fatalf("winner=%d out of [0,%d)", w, ll)
	}

	// (5) Sentinel invariant used by popBattle: dead implies the dead value.
	//    popBattle lets j win on j.v < i.v without checking j.alive;
	//    that is only sound while no dead leaf carries a smaller value.
	//    Violated only by Upd after Kill (contract violation).
	for i, l := range leaves {
		if !l.alive && l.v != s.Dead {
			t.Fatalf("leaves[%d]: dead but v=%v, want %v", i, l.v, s.Dead)
		}
	}
}
