package losertree

import (
	"cmp"
	"slices"
	"testing"

	fuzz "github.com/AdaLogics/go-fuzz-headers"
)

// fuzzCycle checks that a merge cycle emits every stream value in sorted
// order and keeps the tree invariants intact. gen turns an arbitrary fuzz
// int into a key of the variant's type.
func fuzzCycle[V cmp.Ordered](t *testing.T, s treeVariant[V], gen func(int) V, raw []byte) {
	t.Helper()

	const maxStreams = 16
	const maxStreamVals = 50

	// Pre-bind the key validator to avoid nil checks in the hot loop.
	// If InvalidKey is nil, use a no-op stub that always returns "".
	invalidKey := func(v V) string { return "" }
	if s.InvalidKey != nil {
		invalidKey = s.InvalidKey
	}

	c := fuzz.NewConsumer(raw)
	k, _ := c.GetInt()
	k = 1 + int(uint(k))%maxStreams

	streams := make([][]V, k)
	all := make([]V, 0, k)

	// should use arena for streams' values
	for si := range streams {
		l, _ := c.GetInt()
		stream := make([]V, 1+int(uint(l))%maxStreamVals)
		for i := range stream {
			v, _ := c.GetInt()
			key := gen(v)
			if reason := invalidKey(key); reason != "" {
				// Reject unsupported keys before they reach the tree:
				// e.g. NaN is unsupported and may cause UB.
				t.Skipf("unsupported %s key %v: %s", s.Name, key, reason)
			}
			stream[i] = key
		}
		slices.Sort(stream)
		streams[si] = stream
		all = append(all, stream...)
	}

	initial := make([]V, k)
	for i := range k {
		initial[i] = streams[i][0]
	}

	slices.Sort(all)

	tree, treeInd, ok := s.Init(initial)
	if !ok {
		t.SkipNow()
	}
	defer func() {
		checkInvariants(t, s, tree)
	}()

	for i := range all {
		if all[i] != streams[treeInd][0] {
			t.Fatalf("i=%d ind=%d: want %v got %v (data=%v)", i, treeInd, all[i], streams[treeInd][0], all)
		}
		if len(streams[treeInd]) > 1 {
			streams[treeInd] = streams[treeInd][1:]
			tree.Upd(streams[treeInd][0])
		} else {
			streams[treeInd] = nil
			tree.Kill()
		}
		treeInd, ok = tree.Pop()
		if i < len(all)-1 && !ok {
			t.Fatalf("Pop returned ok=false early at i=%d", i)
		}
	}

	if _, ok := tree.Pop(); ok {
		t.Fatal("Pop returned ok=true after all leaves killed")
	}
}
