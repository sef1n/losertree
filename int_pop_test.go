package losertree

import (
	"math"
	"testing"
)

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

func TestIntPop(t *testing.T) {
	runPopTests(t, intVariant(), intPopCases())
}
