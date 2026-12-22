package losertree

import (
	"math"
	"testing"
)

// initCasesFloat64 returns the Init cases for the generated float64 variant.
func initCasesFloat64() []initCase[float64] {
	inf := func() leaf[float64] { return leaf[float64]{v: math.Inf(1), alive: false} }
	rn := func(v float64) leaf[float64] { return leaf[float64]{v: v, alive: true} }

	return []initCase[float64]{
		{name: "nil input", in: nil, want: nil},
		{name: "empty slice", in: []float64{}, want: nil},

		{
			name: "k=1 single leaf",
			in:   []float64{42},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(42)},
				nodesSlice:  []Index{0, 0},
				winner:      0,
			},
		},
		{
			name: "k=2 sorted",
			in:   []float64{1, 2},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(1), rn(2)},
				nodesSlice: []Index{
					0, 1,
					0, 1,
				},
				winner: 0,
			},
		},
		{
			name: "k=2 reversed",
			in:   []float64{2, 1},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(2), rn(1)},
				nodesSlice: []Index{
					0, 0,
					0, 1,
				},
				winner: 1,
			},
		},
		{
			name: "k=3 padded to 4",
			in:   []float64{3, 2, 1},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(3), rn(2), rn(1), inf()},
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
			in:   []float64{1, 1, 1},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(1), rn(1), rn(1), inf()},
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
			in:   []float64{4, 3, 2, 1},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(4), rn(3), rn(2), rn(1)},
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
			in:   []float64{5, 5, 5, 5},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(5), rn(5), rn(5), rn(5)},
				nodesSlice:  []Index{0, 2, 1, 3, 0, 1, 2, 3},
				winner:      0,
			},
		},
		{
			name: "k=5 padded to 8",
			in:   []float64{1, 2, 3, 4, 5},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{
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
			in:   []float64{5, 3, 2, 1, 4},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{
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
			name: "k=4 fractional and negative values",
			in:   []float64{-0.5, 2.5, -3.25, 1.75},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(-0.5), rn(2.5), rn(-3.25), rn(1.75)},
				nodesSlice: []Index{
					0, 0,
					1, 3,
					0, 1, 2, 3,
				},
				winner: 2,
			},
		},
		{
			name: "negative infinity is minimum",
			in:   []float64{math.Inf(-1), math.Inf(1), 0},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(math.Inf(-1)), rn(math.Inf(1)), rn(0), inf()},
				nodesSlice: []Index{
					0, 2,
					1, 3,
					0, 1, 2, 3,
				},
				winner: 0,
			},
		},
		{
			name: "dead sentinel +Inf is a valid live value",
			in:   []float64{math.Inf(1)},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(math.Inf(1))},
				nodesSlice:  []Index{0, 0},
				winner:      0,
			},
		},
	}
}

// popCasesFloat64 returns the merge-cycle cases for the generated float64 variant.
func popCasesFloat64() []popCase[float64] {
	return []popCase[float64]{
		{name: "k=1 single element", streams: [][]float64{{42.5}}, want: []popStep[float64]{
			{42.5, 0, true}, {0, 0, false},
		}},
		{name: "k=1 two elements", streams: [][]float64{{1.5, 2.5}}, want: []popStep[float64]{
			{1.5, 0, true}, {2.5, 0, true}, {0, 0, false},
		}},
		{name: "k=2 merge", streams: [][]float64{{1, 2}, {3, 4}}, want: []popStep[float64]{
			{1, 0, true}, {2, 0, true}, {3, 1, true}, {4, 1, true}, {0, 0, false},
		}},
		{name: "k=2 unbalanced", streams: [][]float64{{1}, {2, 3, 4}}, want: []popStep[float64]{
			{1, 0, true}, {2, 1, true}, {3, 1, true}, {4, 1, true}, {0, 0, false},
		}},
		{name: "k=3 padded", streams: [][]float64{{1, 2}, {3, 4}, {5, 6}}, want: []popStep[float64]{
			{1, 0, true},
			{2, 0, true},
			{3, 1, true},
			{4, 1, true},
			{5, 2, true},
			{6, 2, true},
			{0, 0, false},
		}},
		{name: "k=5 with three levels", streams: [][]float64{
			{1, 10}, {2, 20}, {3, 30}, {4, 40}, {5, 50},
		}, want: []popStep[float64]{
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
		{name: "k=4 all equal", streams: [][]float64{{5}, {5}, {5}, {5}}, want: []popStep[float64]{
			{5, 0, true}, {5, 1, true}, {5, 2, true}, {5, 3, true}, {0, 0, false},
		}},
		{name: "fractional and negative merge", streams: [][]float64{
			{-0.5, 2.25}, {1.75, 3.5},
		}, want: []popStep[float64]{
			{-0.5, 0, true},
			{1.75, 1, true},
			{2.25, 0, true},
			{3.5, 1, true},
			{0, 0, false},
		}},
		{
			name: "negative infinity merges first",
			streams: [][]float64{
				{math.Inf(-1), 0.5, 2},
				{-1.5, 1.5, math.Inf(1)},
			},
			want: []popStep[float64]{
				{math.Inf(-1), 0, true},
				{-1.5, 1, true},
				{0.5, 0, true},
				{1.5, 1, true},
				{2, 0, true},
				{math.Inf(1), 1, true},
				{0, 0, false},
			},
		},
		{name: "+Inf is a valid value", streams: [][]float64{{math.Inf(1), math.Inf(1)}}, want: []popStep[float64]{
			{math.Inf(1), 0, true}, {math.Inf(1), 0, true}, {0, 0, false},
		}},
		{name: "+Inf among regular values", streams: [][]float64{{math.Inf(1)}, {1}, {2}}, want: []popStep[float64]{
			{1, 1, true}, {2, 2, true}, {math.Inf(1), 0, true}, {0, 0, false},
		}},
	}
}

// killCasesFloat64 returns the Kill cases for the generated float64 variant.
func killCasesFloat64() []killCase[float64] {
	return []killCase[float64]{
		{name: "k=3 winner leaf 0", in: []float64{1, 2, 3}, wantDead: 0, wantNext: 1},
		{name: "k=3 negative and fractional", in: []float64{3.5, 1.25, 2.75}, wantDead: 1, wantNext: 2},
		{name: "live +Inf beats killed +Inf", in: []float64{math.Inf(1), math.Inf(1)}, wantDead: 0, wantNext: 1},
	}
}

// updCasesFloat64 returns the Upd cases for the generated float64 variant.
func updCasesFloat64() []updCase[float64] {
	return []updCase[float64]{
		{name: "raise winner above next", in: []float64{1, 2, 3}, wantUpd: 0, next: 100, wantNext: 1},
		{name: "lower winner stays winner", in: []float64{1, 2, 3}, wantUpd: 0, next: -0.25, wantNext: 0},
		{name: "raise winner to +Inf", in: []float64{1, 2, 3}, wantUpd: 0, next: math.Inf(1), wantNext: 1},
	}
}

func TestKillFloat64(t *testing.T) {
	runKillTests(t, variantFloat64(), killCasesFloat64())
}

func TestUpdFloat64(t *testing.T) {
	runUpdTests(t, variantFloat64(), updCasesFloat64())
}

func TestPopFloat64(t *testing.T) {
	runPopTests(t, variantFloat64(), popCasesFloat64())
}

func TestInitFloat64(t *testing.T) {
	runInitTests(t, variantFloat64(), initCasesFloat64())
}

func FuzzCycleFloat64(f *testing.F) {
	f.Add([]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07})

	s := variantFloat64()
	// Explore arbitrary float64 bit patterns, including ±Inf, ±0, and
	// fractions. NaN is rejected explicitly by float64Variant.InvalidKey
	// before it can reach the tree (NaN is unsupported and may cause UB).
	gen := func(v int) float64 { return math.Float64frombits(uint64(v)) }
	f.Fuzz(func(t *testing.T, raw []byte) {
		fuzzCycle(t, s, gen, raw)
	})
}
