package losertree

import (
	"math"
	"testing"
)

// std

// initCasesInt returns the Init cases for the generated int variant.
func initCasesInt() []initCase[int] {
	cases := testCasesCommonInit()
	return append(cases, initCase[int]{
		name: "MaxInt is a valid value",
		in:   []int{math.MaxInt},
		want: &wantTree[int]{
			leavesSlice: []leaf[int]{{v: math.MaxInt, alive: true}},
			nodesSlice:  []Index{0, 0},
			winner:      0,
		},
	})
}

// popCasesInt returns the merge-cycle cases for the generated int variant.
func popCasesInt() []popCase[int] {
	cases := testCasesCommonPop()
	return append(cases,
		popCase[int]{
			name:    "MaxInt is a valid value",
			streams: [][]int{{math.MaxInt, math.MaxInt}},
			want: []popStep[int]{
				{math.MaxInt, 0, true}, {math.MaxInt, 0, true}, {0, 0, false},
			},
		},
		popCase[int]{
			name:    "MaxInt among regular values",
			streams: [][]int{{math.MaxInt}, {1}, {2}},
			want: []popStep[int]{
				{1, 1, true}, {2, 2, true}, {math.MaxInt, 0, true}, {0, 0, false},
			},
		},
		popCase[int]{
			name:    "MinInt among regular values",
			streams: [][]int{{math.MinInt, 10}, {0, 20}},
			want: []popStep[int]{
				{math.MinInt, 0, true},
				{0, 1, true},
				{10, 0, true},
				{20, 1, true},
				{0, 0, false},
			},
		},
	)
}

// killCasesInt returns the Kill cases for the generated int variant.
func killCasesInt() []killCase[int] {
	cases := testCasesCommonKill()
	return append(cases, killCase[int]{
		name:     "MaxInt live leaf survives winner kill",
		in:       []int{1, math.MaxInt},
		wantDead: 0,
		wantNext: 1,
	})
}

// updCasesInt returns the Upd cases for the generated int variant.
func updCasesInt() []updCase[int] {
	cases := testCasesCommonUpd()
	return append(cases,
		updCase[int]{
			name:     "raise winner to MaxInt",
			in:       []int{1, 2, 3},
			wantUpd:  0,
			next:     math.MaxInt,
			wantNext: 1,
		},
		updCase[int]{
			name:     "lower winner to MinInt",
			in:       []int{1, 2, 3},
			wantUpd:  0,
			next:     math.MinInt,
			wantNext: 0,
		},
	)
}

func TestKillInt(t *testing.T) {
	runKillTests(t, variantInt(), killCasesInt())
}

func TestUpdInt(t *testing.T) {
	runUpdTests(t, variantInt(), updCasesInt())
}

func TestPopInt(t *testing.T) {
	runPopTests(t, variantInt(), popCasesInt())
}

func TestInitInt(t *testing.T) {
	runInitTests(t, variantInt(), initCasesInt())
}

func FuzzCycleInt(f *testing.F) {
	f.Add([]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07})

	s := variantInt()
	gen := func(v int) int { return v }
	f.Fuzz(func(t *testing.T, raw []byte) {
		fuzzCycle(t, s, gen, raw)
	})
}

// maxVal

// initCasesMaxValInt returns the Init cases for the generated MaxValInt variant.
func initCasesMaxValInt() []initCase[int] {
	cases := testCasesCommonInit()
	return append(cases,
		initCase[int]{
			name: "maxVal-1 is the largest live key",
			in:   []int{math.MaxInt - 1},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{{v: math.MaxInt - 1, alive: true}},
				nodesSlice:  []Index{0, 0},
				winner:      0,
			},
		},
		initCase[int]{
			name: "maxVal-1 padded tree",
			in:   []int{math.MaxInt - 1, 0, 1},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{
					{v: math.MaxInt - 1, alive: true},
					{v: 0, alive: true},
					{v: 1, alive: true},
					{v: math.MaxInt, alive: false},
				},
				nodesSlice: []Index{
					0, 2,
					0, 3,
					0, 1, 2, 3,
				},
				winner: 1,
			},
		},
	)
}

// popCasesMaxValInt returns the merge-cycle cases for the generated MaxValInt variant.
func popCasesMaxValInt() []popCase[int] {
	cases := testCasesCommonPop()
	return append(cases,
		popCase[int]{
			name:    "maxVal-1 is a valid value",
			streams: [][]int{{math.MaxInt - 1, math.MaxInt - 1}},
			want: []popStep[int]{
				{math.MaxInt - 1, 0, true},
				{math.MaxInt - 1, 0, true},
				{0, 0, false},
			},
		},
		popCase[int]{
			name:    "maxVal-1 among regular values",
			streams: [][]int{{math.MaxInt - 1}, {1}, {2}},
			want: []popStep[int]{
				{1, 1, true},
				{2, 2, true},
				{math.MaxInt - 1, 0, true},
				{0, 0, false},
			},
		},
		popCase[int]{
			name:    "MinInt among regular values",
			streams: [][]int{{math.MinInt, 10}, {0, 20}},
			want: []popStep[int]{
				{math.MinInt, 0, true},
				{0, 1, true},
				{10, 0, true},
				{20, 1, true},
				{0, 0, false},
			},
		},
	)
}

// killCasesMaxValInt returns the Kill cases for the generated MaxValInt variant.
func killCasesMaxValInt() []killCase[int] {
	cases := testCasesCommonKill()
	return append(cases,
		killCase[int]{
			name:     "maxVal-1 live leaf survives winner kill",
			in:       []int{1, math.MaxInt - 1},
			wantDead: 0,
			wantNext: 1,
		},
		killCase[int]{
			name:     "maxVal-1 wins after smaller leaf killed",
			in:       []int{math.MaxInt - 1, 1},
			wantDead: 1,
			wantNext: 0,
		},
	)
}

// updCasesMaxValInt returns the Upd cases for the generated MaxValInt variant.
func updCasesMaxValInt() []updCase[int] {
	cases := testCasesCommonUpd()
	return append(cases,
		updCase[int]{
			name:     "raise winner to maxVal-1",
			in:       []int{1, 2, 3},
			wantUpd:  0,
			next:     math.MaxInt - 1,
			wantNext: 1,
		},
		updCase[int]{
			name:     "lower winner to MinInt",
			in:       []int{1, 2, 3},
			wantUpd:  0,
			next:     math.MinInt,
			wantNext: 0,
		},
	)
}

// maxValBoundCase names one custom exclusive upper bound used by the
// MaxValInt custom-bound tests.
type maxValBoundCase struct {
	name   string
	maxVal int
}

// testCasesMaxValBounds returns several exclusive upper bounds; all live keys
// in the custom-bound cases stay strictly below maxVal.
func testCasesMaxValBounds() []maxValBoundCase {
	return []maxValBoundCase{
		{name: "maxVal=100", maxVal: 100},
		{name: "maxVal=10", maxVal: 10},
		{name: "maxVal=4", maxVal: 4},
	}
}

// initCasesMaxValIntCustom returns Init cases with a custom exclusive bound.
// Padding leaves always carry maxVal, so their expected value is maxVal.
func initCasesMaxValIntCustom(maxVal int) []initCase[int] {
	return []initCase[int]{
		{
			name: "nil input custom bound",
			in:   nil,
			want: nil,
		},
		{
			name: "empty slice custom bound",
			in:   []int{},
			want: nil,
		},
		{
			name: "custom bound padded to 4",
			in:   []int{-7, 0, maxVal - 1},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{
					{v: -7, alive: true},
					{v: 0, alive: true},
					{v: maxVal - 1, alive: true},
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
			name: "custom bound maxVal-1 single leaf",
			in:   []int{maxVal - 1},
			want: &wantTree[int]{
				leavesSlice: []leaf[int]{{v: maxVal - 1, alive: true}},
				nodesSlice:  []Index{0, 0},
				winner:      0,
			},
		},
	}
}

// popCasesMaxValIntCustom returns merge-cycle cases with a custom bound.
func popCasesMaxValIntCustom(maxVal int) []popCase[int] {
	return []popCase[int]{
		{
			name:    "k=1 up to maxVal-1",
			streams: [][]int{{0, maxVal - 1}},
			want: []popStep[int]{
				{0, 0, true},
				{maxVal - 1, 0, true},
				{0, 0, false},
			},
		},
		{
			name:    "k=2 merge with maxVal-1",
			streams: [][]int{{1, maxVal - 1}, {2, 3}},
			want: []popStep[int]{
				{1, 0, true},
				{2, 1, true},
				{3, 1, true},
				{maxVal - 1, 0, true},
				{0, 0, false},
			},
		},
		{
			name:    "k=3 padded up to maxVal-1",
			streams: [][]int{{0}, {maxVal - 1}, {1}},
			want: []popStep[int]{
				{0, 0, true},
				{1, 2, true},
				{maxVal - 1, 1, true},
				{0, 0, false},
			},
		},
		{
			name:    "keys near maxVal",
			streams: [][]int{{maxVal - 3, maxVal - 1}, {maxVal - 2}},
			want: []popStep[int]{
				{maxVal - 3, 0, true},
				{maxVal - 2, 1, true},
				{maxVal - 1, 0, true},
				{0, 0, false},
			},
		},
	}
}

// killCasesMaxValIntCustom returns Kill cases with a custom exclusive bound.
func killCasesMaxValIntCustom(maxVal int) []killCase[int] {
	return []killCase[int]{
		{
			name:     "maxVal-1 survives smaller winner kill",
			in:       []int{0, maxVal - 1},
			wantDead: 0,
			wantNext: 1,
		},
		{
			name:     "maxVal-1 wins after smaller winner kill",
			in:       []int{maxVal - 1, 0},
			wantDead: 1,
			wantNext: 0,
		},
		{
			name:     "interior values",
			in:       []int{1, 2, 3},
			wantDead: 0,
			wantNext: 1,
		},
	}
}

// updCasesMaxValIntCustom returns Upd cases with a custom exclusive bound.
func updCasesMaxValIntCustom(maxVal int) []updCase[int] {
	return []updCase[int]{
		{
			name:     "raise winner to custom maxVal-1",
			in:       []int{1, 2, 3},
			wantUpd:  0,
			next:     maxVal - 1,
			wantNext: 1,
		},
		{
			name:     "lower winner stays winner with custom bound",
			in:       []int{1, 2, 3},
			wantUpd:  0,
			next:     -maxVal,
			wantNext: 0,
		},
	}
}

// TestInitMaxValIntCustomBound exercises several maxVal values different from
// math.MaxInt, checking that padding uses maxVal and that InitMaxValInt accepts
// keys up to maxVal-1.
func TestInitMaxValIntCustomBound(t *testing.T) {
	for _, bc := range testCasesMaxValBounds() {
		t.Run(bc.name, func(t *testing.T) {
			runInitTests(t,
				variantMaxValIntWithMax(bc.maxVal),
				initCasesMaxValIntCustom(bc.maxVal),
			)
		})
	}
}

// TestPopMaxValIntCustomBound checks merge cycles with custom bounds.
func TestPopMaxValIntCustomBound(t *testing.T) {
	for _, bc := range testCasesMaxValBounds() {
		t.Run(bc.name, func(t *testing.T) {
			runPopTests(t,
				variantMaxValIntWithMax(bc.maxVal),
				popCasesMaxValIntCustom(bc.maxVal),
			)
		})
	}
}

// TestKillMaxValIntCustomBound exercises Kill with custom maxVal bounds.
func TestKillMaxValIntCustomBound(t *testing.T) {
	for _, bc := range testCasesMaxValBounds() {
		t.Run(bc.name, func(t *testing.T) {
			runKillTests(t,
				variantMaxValIntWithMax(bc.maxVal),
				killCasesMaxValIntCustom(bc.maxVal),
			)
		})
	}
}

// TestUpdMaxValIntCustomBound checks Upd/Pop with custom exclusive bounds.
func TestUpdMaxValIntCustomBound(t *testing.T) {
	for _, bc := range testCasesMaxValBounds() {
		t.Run(bc.name, func(t *testing.T) {
			runUpdTests(t,
				variantMaxValIntWithMax(bc.maxVal),
				updCasesMaxValIntCustom(bc.maxVal),
			)
		})
	}
}

func TestKillMaxValInt(t *testing.T) {
	runKillTests(t, variantMaxValInt(), killCasesMaxValInt())
}

func TestUpdMaxValInt(t *testing.T) {
	runUpdTests(t, variantMaxValInt(), updCasesMaxValInt())
}

func TestPopMaxValInt(t *testing.T) {
	runPopTests(t, variantMaxValInt(), popCasesMaxValInt())
}

func TestInitMaxValInt(t *testing.T) {
	runInitTests(t, variantMaxValInt(), initCasesMaxValInt())
}

func FuzzCycleMaxValInt(f *testing.F) {
	f.Add([]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07})

	s := variantMaxValInt()
	// maxVal is math.MaxInt and is exclusive: map the one invalid generated
	// key (math.MaxInt itself) down to maxVal-1.
	gen := func(v int) int {
		if v == math.MaxInt {
			return math.MaxInt - 1
		}
		return v
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		fuzzCycle(t, s, gen, raw)
	})
}
