package losertree

import "math"

// float64Tree adapts *LoserTreeFloat64 to treeInternals[float64].
type float64Tree struct{ *LoserTreeFloat64 }

func (t float64Tree) leaves() []leaf[float64] { return t.leavesSlice }
func (t float64Tree) nodes() []Index          { return t.nodesSlice }
func (t float64Tree) winnerIndex() Index      { return t.winner }

// float64Variant is the float64 instantiation of the shared test harness.
func float64Variant() treeVariant[float64] {
	return treeVariant[float64]{
		Name: "Float64",
		Dead: math.Inf(1),
		Init: func(values []float64) (treeInternals[float64], Index, bool) {
			tree, ind, ok := InitFloat64(values)
			if tree == nil {
				return nil, ind, ok
			}
			return float64Tree{tree}, ind, ok
		},
		InvalidKey: func(v float64) string {
			if math.IsNaN(v) {
				return "NaN is unsupported and may cause UB"
			}
			return ""
		},
	}
}
