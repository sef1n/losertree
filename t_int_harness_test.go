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

// variantMaxValInt is the MaxValInt instantiation of the shared test harness
// with math.MaxInt as the exclusive upper bound.
func variantMaxValInt() treeVariant[int] {
	return variantMaxValIntWithMax(math.MaxInt)
}

// variantMaxValIntWithMax builds a MaxValInt harness with a custom exclusive
// upper bound. Init cases use padding value maxVal; tests must only use live
// keys strictly below maxVal.
func variantMaxValIntWithMax(maxVal int) treeVariant[int] {
	return treeVariant[int]{
		Name: "MaxValInt",
		Dead: maxVal,
		Init: func(values []int) (treeInternals[int], Index, bool) {
			tree, ind, ok := InitMaxValInt(values, maxVal)
			if tree == nil {
				return nil, ind, ok
			}
			return treeMaxValInt{tree}, ind, ok
		},
	}
}
