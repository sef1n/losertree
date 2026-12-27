package losertree

import "math"

// treeInt adapts *LoserTreeInt to treeInternals[int].
type treeInt struct{ *LoserTreeInt }

func (t treeInt) leaves() []leaf[int] { return t.leavesSlice }
func (t treeInt) nodes() []Index      { return t.nodesSlice }
func (t treeInt) winnerIndex() Index  { return t.winner }

// variantInt is the int instantiation of the shared test harness.
func variantInt() treeVariant[int] {
	return treeVariant[int]{
		Name: "Int",
		Dead: math.MaxInt,
		Init: func(values []int) (treeInternals[int], Index, bool) {
			tree, ind, ok := InitInt(values)
			if tree == nil {
				return nil, ind, ok
			}
			return treeInt{tree}, ind, ok
		},
	}
}

// treeMaxValInt adapts *LoserTreeMaxValInt to treeInternals[int].
type treeMaxValInt struct{ *LoserTreeMaxValInt }

func (t treeMaxValInt) leaves() []leaf[int] { return t.leavesSlice }
func (t treeMaxValInt) nodes() []Index      { return t.nodesSlice }
func (t treeMaxValInt) winnerIndex() Index  { return t.winner }

// variantMaxValInt is the MaxValInt instantiation of the shared test harness.
func variantMaxValInt() treeVariant[int] {
	return treeVariant[int]{
		Name: "MaxValInt",
		Dead: math.MaxInt,
		Init: func(values []int) (treeInternals[int], Index, bool) {
			tree, ind, ok := InitMaxValInt(values, math.MaxInt)
			if tree == nil {
				return nil, ind, ok
			}
			return treeMaxValInt{tree}, ind, ok
		},
	}
}
