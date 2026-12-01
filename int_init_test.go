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

func TestIntInit(t *testing.T) {
	runInitTests(t, intVariant(), intInitCases())
}
