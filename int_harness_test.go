package losertree

import "math"

// intTree adapts *LoserTreeInt to treeInternals[int].
type intTree struct{ *LoserTreeInt }

func (t intTree) leaves() []leaf[int]       { return t.leavesSlice }
func (t intTree) nodes() []Index            { return t.nodesSlice }
func (t intTree) winnerIndex() Index        { return t.winner }
func (t intTree) nodesPointer() *Index      { return t.nodesPtr }
func (t intTree) leavesPointer() *leaf[int] { return t.leavesPtr }

// intVariant is the int instantiation of the shared test harness.
func intVariant() treeVariant[int] {
	return treeVariant[int]{
		Name: "Int",
		Dead: math.MaxInt,
		Init: func(values []int) (treeInternals[int], Index, bool) {
			tree, ind, ok := InitInt(values)
			if tree == nil {
				return nil, ind, ok
			}
			return intTree{tree}, ind, ok
		},
	}
}
