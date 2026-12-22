package losertree

import (
	"math"
	"testing"
)

// intInitCases returns the Init cases for the generated int variant.
func intInitCases() []initCase[int] {
	inf := func() leaf[int] { return leaf[int]{v: math.MaxInt, alive: false} }
	rn := func(v int) leaf[int] { return leaf[int]{v: v, alive: true} }

	return []initCase[int]{
		{name: "nil input", in: nil, want: nil},
		{name: "empty slice", in: []int{}, want: nil},

		{
			name: "k=1 single leaf",
			in:   []int{42},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{rn(42)},
				nodesSlice:  []Index{0, 0},
				winner:      0,
			},
		},
		{
			name: "k=2 sorted",
			in:   []int{1, 2},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{rn(1), rn(2)},
				nodesSlice: []Index{
					0, 1,
					0, 1,
				},
				winner: 0,
			},
		},
		{
			name: "k=2 reversed",
			in:   []int{2, 1},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{rn(2), rn(1)},
				nodesSlice: []Index{
					0, 0,
					0, 1,
				},
				winner: 1,
			},
		},
		{
			name: "k=3 padded to 4",
			in:   []int{3, 2, 1},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{rn(3), rn(2), rn(1), inf()},
				nodesSlice: []Index{
					0, 1,
					0, 3,
					0, 1, 2, 3,
				},
				winner: 2,
			},
		},
		{
			name: "k=3 equal vals",
			in:   []int{1, 1, 1},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{rn(1), rn(1), rn(1), inf()},
				nodesSlice: []Index{
					0, 2,
					1, 3,
					0, 1, 2, 3,
				},
				winner: 0,
			},
		},
		{
			name: "k=4 descending",
			in:   []int{4, 3, 2, 1},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{rn(4), rn(3), rn(2), rn(1)},
				nodesSlice: []Index{
					0, 1,
					0, 2,
					0, 1, 2, 3,
				},
				winner: 3,
			},
		},
		{
			name: "k=4 all equal, stable tie-break",
			in:   []int{5, 5, 5, 5},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{rn(5), rn(5), rn(5), rn(5)},
				nodesSlice:  []Index{0, 2, 1, 3, 0, 1, 2, 3},
				winner:      0,
			},
		},
		{
			name: "k=5 padded to 8",
			in:   []int{1, 2, 3, 4, 5},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{
					rn(1), rn(2), rn(3), rn(4), rn(5), inf(), inf(), inf(),
				},
				nodesSlice: []Index{
					0, 4,
					2, 6,
					1, 3, 5, 7,
					0, 1, 2, 3, 4, 5, 6, 7,
				},
				winner: 0,
			},
		},
		{
			name: "k=5 winner at leaf 3, nodes[3] is padding loser",
			in:   []int{5, 3, 2, 1, 4},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{
					rn(5), rn(3), rn(2), rn(1), rn(4), inf(), inf(), inf(),
				},
				nodesSlice: []Index{
					0, 4,
					1, 6,
					0, 2, 5, 7,
					0, 1, 2, 3, 4, 5, 6, 7,
				},
				winner: 3,
			},
		},
		{
			name: "MaxInt is a valid value",
			in:   []int{math.MaxInt},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{rn(math.MaxInt)},
				nodesSlice:  []Index{0, 0},
				winner:      0,
			},
		},
	}
}

// intPopCases returns the merge-cycle cases for the generated int variant.
func intPopCases() []popCase[int] {
	return []popCase[int]{
		{name: "k=1 single element", streams: [][]int{{42}}, want: []popStep[int]{
			{42, 0, true}, {0, 0, false},
		}},
		{name: "k=1 two elements", streams: [][]int{{1, 2}}, want: []popStep[int]{
			{1, 0, true}, {2, 0, true}, {0, 0, false},
		}},
		{name: "k=2 merge", streams: [][]int{{1, 2}, {3, 4}}, want: []popStep[int]{
			{1, 0, true}, {2, 0, true}, {3, 1, true}, {4, 1, true}, {0, 0, false},
		}},
		{name: "k=2 unbalanced", streams: [][]int{{1}, {2, 3, 4}}, want: []popStep[int]{
			{1, 0, true}, {2, 1, true}, {3, 1, true}, {4, 1, true}, {0, 0, false},
		}},
		{name: "k=3 padded", streams: [][]int{{1, 2}, {3, 4}, {5, 6}}, want: []popStep[int]{
			{1, 0, true},
			{2, 0, true},
			{3, 1, true},
			{4, 1, true},
			{5, 2, true},
			{6, 2, true},
			{0, 0, false},
		}},
		{name: "k=5 with three levels", streams: [][]int{
			{1, 10}, {2, 20}, {3, 30}, {4, 40}, {5, 50},
		}, want: []popStep[int]{
			{1, 0, true},
			{2, 1, true},
			{3, 2, true},
			{4, 3, true},
			{5, 4, true},
			{10, 0, true},
			{20, 1, true},
			{30, 2, true},
			{40, 3, true},
			{50, 4, true},
			{0, 0, false},
		}},
		{name: "k=4 all equal", streams: [][]int{{5}, {5}, {5}, {5}}, want: []popStep[int]{
			{5, 0, true}, {5, 1, true}, {5, 2, true}, {5, 3, true}, {0, 0, false},
		}},
		{name: "MaxInt is a valid value", streams: [][]int{{math.MaxInt, math.MaxInt}}, want: []popStep[int]{
			{math.MaxInt, 0, true}, {math.MaxInt, 0, true}, {0, 0, false},
		}},
		{name: "MaxInt among regular values", streams: [][]int{{math.MaxInt}, {1}, {2}}, want: []popStep[int]{
			{1, 1, true}, {2, 2, true}, {math.MaxInt, 0, true}, {0, 0, false},
		}},
	}
}

// intKillCases returns the Kill cases for the generated int variant.
func intKillCases() []killCase[int] {
	return []killCase[int]{
		{name: "k=3 winner leaf 0", in: []int{1, 2, 3}, wantDead: 0, wantNext: 1},
	}
}

// intUpdCases returns the Upd cases for the generated int variant.
func intUpdCases() []updCase[int] {
	return []updCase[int]{
		{name: "raise winner above next", in: []int{1, 2, 3}, wantUpd: 0, next: 100, wantNext: 1},
	}
}

func TestIntKill(t *testing.T) {
	runKillTests(t, intVariant(), intKillCases())
}

func TestIntUpd(t *testing.T) {
	runUpdTests(t, intVariant(), intUpdCases())
}

func TestIntPop(t *testing.T) {
	runPopTests(t, intVariant(), intPopCases())
}

func TestIntInit(t *testing.T) {
	runInitTests(t, intVariant(), intInitCases())
}

func FuzzCycleInt(f *testing.F) {
	f.Add([]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07})

	s := intVariant()
	gen := func(v int) int { return v }
	f.Fuzz(func(t *testing.T, raw []byte) {
		fuzzCycle(t, s, gen, raw)
	})
}
