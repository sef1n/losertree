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

// maxVal

// belowMaxValFloat64 returns the largest float64 strictly below maxVal.
// It is the float64 analogue of maxVal-1 for integer bounds.
func belowMaxValFloat64(maxVal float64) float64 {
	return math.Nextafter(maxVal, math.Inf(-1))
}

// initCasesMaxValFloat64 returns the Init cases for the generated
// MaxValFloat64 variant with maxVal == +Inf.
func initCasesMaxValFloat64() []initCase[float64] {
	rn := func(v float64) leaf[float64] { return leaf[float64]{v: v, alive: true} }
	dead := func() leaf[float64] { return leaf[float64]{v: math.Inf(1), alive: false} }
	below := belowMaxValFloat64(math.Inf(1))

	return []initCase[float64]{
		{name: "nil input", in: nil, want: nil},
		{name: "empty slice", in: []float64{}, want: nil},
		{
			name: "largest below +Inf is largest live key",
			in:   []float64{below},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(below)},
				nodesSlice:  []Index{0, 0},
				winner:      0,
			},
		},
		{
			name: "largest below +Inf padded tree",
			in:   []float64{below, 0, 1},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{
					rn(below),
					rn(0),
					rn(1),
					dead(),
				},
				nodesSlice: []Index{
					0, 2,
					0, 3,
					0, 1, 2, 3,
				},
				winner: 1,
			},
		},
		{
			name: "k=3 fractional padded to 4",
			in:   []float64{3.5, 2.5, 1.5},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{rn(3.5), rn(2.5), rn(1.5), dead()},
				nodesSlice: []Index{
					0, 1,
					0, 3,
					0, 1, 2, 3,
				},
				winner: 2,
			},
		},
		{
			name: "k=5 padded to 8",
			in:   []float64{1, 2, 3, 4, 5},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{
					rn(1), rn(2), rn(3), rn(4), rn(5), dead(), dead(), dead(),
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
					rn(5), rn(3), rn(2), rn(1), rn(4), dead(), dead(), dead(),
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
	}
}

// popCasesMaxValFloat64 returns the merge-cycle cases for the generated
// MaxValFloat64 variant with maxVal == +Inf.
func popCasesMaxValFloat64() []popCase[float64] {
	below := belowMaxValFloat64(math.Inf(1))
	return []popCase[float64]{
		{name: "k=1 single element", streams: [][]float64{{42.5}}, want: []popStep[float64]{
			{42.5, 0, true}, {0, 0, false},
		}},
		{name: "k=2 merge", streams: [][]float64{{1, 2}, {3, 4}}, want: []popStep[float64]{
			{1, 0, true}, {2, 0, true}, {3, 1, true}, {4, 1, true}, {0, 0, false},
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
			name:    "largest below +Inf is a valid value",
			streams: [][]float64{{below, below}},
			want: []popStep[float64]{
				{below, 0, true},
				{below, 0, true},
				{0, 0, false},
			},
		},
		{
			name:    "largest below +Inf among regular values",
			streams: [][]float64{{below}, {1}, {2}},
			want: []popStep[float64]{
				{1, 1, true},
				{2, 2, true},
				{below, 0, true},
				{0, 0, false},
			},
		},
		{
			name: "negative infinity among regular values",
			streams: [][]float64{
				{math.Inf(-1), 10},
				{0, 20},
			},
			want: []popStep[float64]{
				{math.Inf(-1), 0, true},
				{0, 1, true},
				{10, 0, true},
				{20, 1, true},
				{0, 0, false},
			},
		},
	}
}

// killCasesMaxValFloat64 returns the Kill cases for the generated
// MaxValFloat64 variant with maxVal == +Inf.
func killCasesMaxValFloat64() []killCase[float64] {
	below := belowMaxValFloat64(math.Inf(1))
	return []killCase[float64]{
		{name: "k=3 winner leaf 0", in: []float64{1, 2, 3}, wantDead: 0, wantNext: 1},
		{name: "k=3 negative and fractional", in: []float64{3.5, 1.25, 2.75}, wantDead: 1, wantNext: 2},
		{
			name:     "largest below +Inf live leaf survives winner kill",
			in:       []float64{1, below},
			wantDead: 0,
			wantNext: 1,
		},
		{
			name:     "largest below +Inf wins after smaller leaf killed",
			in:       []float64{below, 1},
			wantDead: 1,
			wantNext: 0,
		},
		{name: "k=5 winner at padded tree leaf 3", in: []float64{5, 3, 2, 1, 4}, wantDead: 3, wantNext: 2},
	}
}

// updCasesMaxValFloat64 returns the Upd cases for the generated
// MaxValFloat64 variant with maxVal == +Inf.
func updCasesMaxValFloat64() []updCase[float64] {
	below := belowMaxValFloat64(math.Inf(1))
	return []updCase[float64]{
		{name: "raise winner above next", in: []float64{1, 2, 3}, wantUpd: 0, next: 100, wantNext: 1},
		{name: "lower winner stays winner", in: []float64{1, 2, 3}, wantUpd: 0, next: -0.25, wantNext: 0},
		{
			name:     "raise winner to largest below +Inf",
			in:       []float64{1, 2, 3},
			wantUpd:  0,
			next:     below,
			wantNext: 1,
		},
		{
			name:     "lower winner to -Inf",
			in:       []float64{1, 2, 3},
			wantUpd:  0,
			next:     math.Inf(-1),
			wantNext: 0,
		},
		{name: "single leaf lower value", in: []float64{42}, wantUpd: 0, next: -5, wantNext: 0},
	}
}

// maxValBoundCaseFloat64 names one custom exclusive upper bound used by the
// MaxValFloat64 custom-bound tests.
type maxValBoundCaseFloat64 struct {
	name   string
	maxVal float64
}

// testCasesMaxValBoundsFloat64 returns several exclusive upper bounds; all
// live keys in the custom-bound cases stay strictly below maxVal.
func testCasesMaxValBoundsFloat64() []maxValBoundCaseFloat64 {
	return []maxValBoundCaseFloat64{
		{name: "maxVal=100.5", maxVal: 100.5},
		{name: "maxVal=10.5", maxVal: 10.5},
		{name: "maxVal=4.5", maxVal: 4.5},
	}
}

// initCasesMaxValFloat64Custom returns Init cases with a custom exclusive bound.
// Padding leaves always carry maxVal, so their expected value is maxVal.
func initCasesMaxValFloat64Custom(maxVal float64) []initCase[float64] {
	below := belowMaxValFloat64(maxVal)
	return []initCase[float64]{
		{
			name: "nil input custom bound",
			in:   nil,
			want: nil,
		},
		{
			name: "empty slice custom bound",
			in:   []float64{},
			want: nil,
		},
		{
			name: "custom bound padded to 4",
			in:   []float64{-7, 0, below},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{
					{v: -7, alive: true},
					{v: 0, alive: true},
					{v: below, alive: true},
					{v: maxVal, alive: false},
				},
				nodesSlice: []Index{
					0, 2,
					1, 3,
					0, 1, 2, 3,
				},
				winner: 0,
			},
		},
		{
			name: "custom bound largest live single leaf",
			in:   []float64{below},
			want: &wantTree[float64]{
				leavesSlice: []leaf[float64]{{v: below, alive: true}},
				nodesSlice:  []Index{0, 0},
				winner:      0,
			},
		},
	}
}

// popCasesMaxValFloat64Custom returns merge-cycle cases with a custom bound.
func popCasesMaxValFloat64Custom(maxVal float64) []popCase[float64] {
	below := belowMaxValFloat64(maxVal)
	return []popCase[float64]{
		{
			name:    "k=1 up to largest below maxVal",
			streams: [][]float64{{0, below}},
			want: []popStep[float64]{
				{0, 0, true},
				{below, 0, true},
				{0, 0, false},
			},
		},
		{
			name:    "k=2 merge with largest below maxVal",
			streams: [][]float64{{1, below}, {2, 3}},
			want: []popStep[float64]{
				{1, 0, true},
				{2, 1, true},
				{3, 1, true},
				{below, 0, true},
				{0, 0, false},
			},
		},
		{
			name:    "k=3 padded up to largest below maxVal",
			streams: [][]float64{{0}, {below}, {1}},
			want: []popStep[float64]{
				{0, 0, true},
				{1, 2, true},
				{below, 1, true},
				{0, 0, false},
			},
		},
		{
			name:    "keys near maxVal",
			streams: [][]float64{{maxVal - 3, below}, {maxVal - 2}},
			want: []popStep[float64]{
				{maxVal - 3, 0, true},
				{maxVal - 2, 1, true},
				{below, 0, true},
				{0, 0, false},
			},
		},
	}
}

// killCasesMaxValFloat64Custom returns Kill cases with a custom exclusive bound.
func killCasesMaxValFloat64Custom(maxVal float64) []killCase[float64] {
	below := belowMaxValFloat64(maxVal)
	return []killCase[float64]{
		{
			name:     "largest live survives smaller winner kill",
			in:       []float64{0, below},
			wantDead: 0,
			wantNext: 1,
		},
		{
			name:     "largest live wins after smaller winner kill",
			in:       []float64{below, 0},
			wantDead: 1,
			wantNext: 0,
		},
		{
			name:     "interior values",
			in:       []float64{1, 2, 3},
			wantDead: 0,
			wantNext: 1,
		},
	}
}

// updCasesMaxValFloat64Custom returns Upd cases with a custom exclusive bound.
func updCasesMaxValFloat64Custom(maxVal float64) []updCase[float64] {
	below := belowMaxValFloat64(maxVal)
	return []updCase[float64]{
		{
			name:     "raise winner to custom largest below maxVal",
			in:       []float64{1, 2, 3},
			wantUpd:  0,
			next:     below,
			wantNext: 1,
		},
		{
			name:     "lower winner stays winner with custom bound",
			in:       []float64{1, 2, 3},
			wantUpd:  0,
			next:     -maxVal,
			wantNext: 0,
		},
	}
}

// TestInitMaxValFloat64CustomBound exercises several maxVal values different
// from +Inf, checking that padding uses maxVal and that InitMaxValFloat64
// accepts keys strictly below maxVal.
func TestInitMaxValFloat64CustomBound(t *testing.T) {
	for _, bc := range testCasesMaxValBoundsFloat64() {
		t.Run(bc.name, func(t *testing.T) {
			runInitTests(t,
				variantMaxValFloat64WithMax(bc.maxVal),
				initCasesMaxValFloat64Custom(bc.maxVal),
			)
		})
	}
}

// TestPopMaxValFloat64CustomBound checks merge cycles with custom bounds.
func TestPopMaxValFloat64CustomBound(t *testing.T) {
	for _, bc := range testCasesMaxValBoundsFloat64() {
		t.Run(bc.name, func(t *testing.T) {
			runPopTests(t,
				variantMaxValFloat64WithMax(bc.maxVal),
				popCasesMaxValFloat64Custom(bc.maxVal),
			)
		})
	}
}

// TestKillMaxValFloat64CustomBound exercises Kill with custom maxVal bounds.
func TestKillMaxValFloat64CustomBound(t *testing.T) {
	for _, bc := range testCasesMaxValBoundsFloat64() {
		t.Run(bc.name, func(t *testing.T) {
			runKillTests(t,
				variantMaxValFloat64WithMax(bc.maxVal),
				killCasesMaxValFloat64Custom(bc.maxVal),
			)
		})
	}
}

// TestUpdMaxValFloat64CustomBound checks Upd/Pop with custom exclusive bounds.
func TestUpdMaxValFloat64CustomBound(t *testing.T) {
	for _, bc := range testCasesMaxValBoundsFloat64() {
		t.Run(bc.name, func(t *testing.T) {
			runUpdTests(t,
				variantMaxValFloat64WithMax(bc.maxVal),
				updCasesMaxValFloat64Custom(bc.maxVal),
			)
		})
	}
}

func TestKillMaxValFloat64(t *testing.T) {
	runKillTests(t, variantMaxValFloat64(), killCasesMaxValFloat64())
}

func TestUpdMaxValFloat64(t *testing.T) {
	runUpdTests(t, variantMaxValFloat64(), updCasesMaxValFloat64())
}

func TestPopMaxValFloat64(t *testing.T) {
	runPopTests(t, variantMaxValFloat64(), popCasesMaxValFloat64())
}

func TestInitMaxValFloat64(t *testing.T) {
	runInitTests(t, variantMaxValFloat64(), initCasesMaxValFloat64())
}

func FuzzCycleMaxValFloat64(f *testing.F) {
	f.Add([]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07})

	s := variantMaxValFloat64()
	// maxVal is +Inf and is exclusive: map the one invalid live key (+Inf)
	// to the largest finite key. NaN is rejected via InvalidKey.
	gen := func(v int) float64 {
		key := math.Float64frombits(uint64(v))
		if key == math.Inf(1) {
			return math.MaxFloat64
		}
		return key
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		fuzzCycle(t, s, gen, raw)
	})
}
