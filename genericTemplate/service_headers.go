// IDE-only declarations for the genny templates in this directory.
package _G_PACKAGE_

// _G_TYPE_ is a stand-in for the key type while editing templates in the IDE.
// genny replaces _G_TYPE_ with the concrete type during generation, so this
// alias is only for editor tooling and is not part of the generated code.
type _G_TYPE_ = int

// Index is an alias for int (common_types.go).
type Index = int

// leaf is the shared leaf type (common_types.go).
type leaf[V any] struct {
	v     V
	alive bool
}

// leaf_G_TYPE_ is the generated leaf alias (safe/unsafe structs templates).
type leaf_G_TYPE_ = leaf[_G_TYPE_]

// LoserTree_G_TYPE_ is a superset of the safe and unsafe tree structs.
type LoserTree_G_TYPE_ struct {
	// unsafe variant only: cached pointers into the slices below.
	nodesPtr  *Index
	leavesPtr *leaf_G_TYPE_

	// both variants: slice headers keep the arrays alive.
	nodesSlice  []Index
	leavesSlice []leaf_G_TYPE_

	// winner is the current minimum.
	winner Index
}

// LoserTreeMaxVal_G_TYPE_ is the MaxVal variant wrapper around the base tree
// (generic_common.tmpl).
type LoserTreeMaxVal_G_TYPE_ struct {
	LoserTree_G_TYPE_
	dead _G_TYPE_
}

// common_funcs.go
func nextPowerOfTwo(n int) int { panic("stub") }

// common_unsafe_adapters.go
func sliceNodes(s []Index) *Index    { panic("stub") }
func indNode(s *Index, i int) *Index { panic("stub") }

// generic_standart.tmpl / generic_core.tmpl
func Init_G_TYPE_(values []_G_TYPE_) (t *LoserTree_G_TYPE_, ind Index, ok bool) { panic("stub") }

func initTree_G_TYPE_(values []_G_TYPE_, dead _G_TYPE_) (t *LoserTree_G_TYPE_, ind Index, ok bool) {
	panic("stub")
}

func (t *LoserTree_G_TYPE_) initLeaves_G_TYPE_(values []_G_TYPE_, ext int, dead _G_TYPE_) []leaf_G_TYPE_ {
	panic("stub")
}
func (t *LoserTree_G_TYPE_) initNodes(ext int) []Index  { panic("stub") }
func (t *LoserTree_G_TYPE_) getWinners(ext int) []Index { panic("stub") }
func (t *LoserTree_G_TYPE_) String() string             { panic("stub") }
func (t *LoserTree_G_TYPE_) Upd(next _G_TYPE_)          { panic("stub") }
func (t *LoserTree_G_TYPE_) Kill()                      { panic("stub") }
func (t *LoserTree_G_TYPE_) Pop() (ind Index, ok bool)  { panic("stub") }

// generic_maxVal.tmpl
func InitMaxVal_G_TYPE_(values []_G_TYPE_, maxVal _G_TYPE_) (t *LoserTreeMaxVal_G_TYPE_, ind Index, ok bool) {
	panic("stub")
}

func initTreeMaxVal_G_TYPE_(values []_G_TYPE_, dead _G_TYPE_) (t *LoserTreeMaxVal_G_TYPE_, ind Index, ok bool) {
	panic("stub")
}

func (t *LoserTreeMaxVal_G_TYPE_) initLeaves_G_TYPE_(values []_G_TYPE_, ext int, dead _G_TYPE_) []leaf_G_TYPE_ {
	panic("stub")
}

func popBattleMaxVal_G_TYPE_(i, j leaf_G_TYPE_, ii, ji Index) (winner, loser Index) {
	panic("stub")
}

// generic_distinct_int.tmpl, generic_distinct_float64.tmpl
func deadVal_G_TYPE_() _G_TYPE_ { panic("stub") }

// generic_common.tmpl
func initBattle_G_TYPE_(i, j leaf_G_TYPE_, ii, ji Index) (winner, loser Index) { panic("stub") }

// generic_standart.tmpl / generic_maxVal.tmpl
func popBattle_G_TYPE_(i, j leaf_G_TYPE_, ii, ji Index) (winner, loser Index) { panic("stub") }

// generic_unsafe_adapters.tmpl / generic_safe_adapters.tmpl
func sliceLeaves_G_TYPE_(s []leaf_G_TYPE_) *leaf_G_TYPE_              { panic("stub") }
func indLeaf_G_TYPE_(s *leaf_G_TYPE_, i int) *leaf_G_TYPE_            { panic("stub") }
func (t *LoserTree_G_TYPE_) adapter_pasteLeavesPtr(ptr *leaf_G_TYPE_) { panic("stub") }
func (t *LoserTree_G_TYPE_) adapter_pasteNodesPtr(ptr *Index)         { panic("stub") }
