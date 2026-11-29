package losertree

import (
	"cmp"
	"reflect"
	"testing"
	"unsafe"
)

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

			// Pointer invariants: *Ptr must alias the slice header's data.
			if got.nodesPointer() != unsafe.SliceData(got.nodes()) {
				t.Errorf("nodesPtr = %p, want %p (== unsafe.SliceData(nodesSlice))",
					got.nodesPointer(), unsafe.SliceData(got.nodes()))
			}
			if got.leavesPointer() != unsafe.SliceData(got.leaves()) {
				t.Errorf("leavesPtr = %p, want %p (== unsafe.SliceData(leavesSlice))",
					got.leavesPointer(), unsafe.SliceData(got.leaves()))
			}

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
