package losertree

import "math"

// treeFloat64 adapts *LoserTreeFloat64 to treeInternals[float64].
type treeFloat64 struct{ *LoserTreeFloat64 }

func (t treeFloat64) leaves() []leaf[float64] { return t.leavesSlice }
func (t treeFloat64) nodes() []Index          { return t.nodesSlice }
func (t treeFloat64) winnerIndex() Index      { return t.winner }

// variantFloat64 is the float64 instantiation of the shared test harness.
func variantFloat64() treeVariant[float64] {
	return treeVariant[float64]{
		Name: "Float64",
		Dead: math.Inf(1),
		Init: func(values []float64) (treeInternals[float64], Index, bool) {
			tree, ind, ok := InitFloat64(values)
			if tree == nil {
				return nil, ind, ok
			}
			return treeFloat64{tree}, ind, ok
		},
		InvalidKey: func(v float64) string {
			if math.IsNaN(v) {
				return "NaN is unsupported and may cause UB"
			}
			return ""
		},
	}
}
