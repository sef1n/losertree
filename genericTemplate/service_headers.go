// IDE-only declarations for the genny templates in this directory.
package GPACKAGE

// GTYPE is a stand-in for the key type while editing templates in the IDE.
// genny replaces GTYPE with the concrete type during generation, so this
// alias is only for editor tooling and is not part of the generated code.
type GTYPE = int

// Index is an alias for int (common_types.go).
type Index = int

// leaf is the shared leaf type (common_types.go).
type leaf[V any] struct {
	v     V
	alive bool
}

// leafGTYPE is the generated leaf alias (safe/unsafe structs templates).
type leafGTYPE = leaf[GTYPE]

// LoserTreeGTYPE is a superset of the safe and unsafe tree structs.
type LoserTreeGTYPE struct {
	// unsafe variant only: cached pointers into the slices below.
	nodesPtr  *Index
	leavesPtr *leafGTYPE

	// both variants: slice headers keep the arrays alive.
	nodesSlice  []Index
	leavesSlice []leafGTYPE

	// winner is the current minimum.
	winner Index
}

// common_funcs.go
func nextPowerOfTwo(n int) int                   { panic("stub") }
func initNodes(ext int) []Index                  { panic("stub") }
func initWinners(nodes []Index, ext int) []Index { panic("stub") }

// common_unsafe_adapters.go
func sliceNodes(s []Index) *Index    { panic("stub") }
func indNode(s *Index, i int) *Index { panic("stub") }

// generic_core.tmpl
func InitGTYPE(values []GTYPE) (t *LoserTreeGTYPE, ind Index, ok bool) { panic("stub") }

func initTreeGTYPE(values []GTYPE, dead GTYPE) (t *LoserTreeGTYPE, ind Index, ok bool) {
	panic("stub")
}
func initLeavesGTYPE(values []GTYPE, ext int, dead GTYPE) []leafGTYPE { panic("stub") }
func (t *LoserTreeGTYPE) Upd(next GTYPE)                              { panic("stub") }
func (t *LoserTreeGTYPE) Kill()                                       { panic("stub") }
func (t *LoserTreeGTYPE) Pop() (ind Index, ok bool)                   { panic("stub") }
func (t *LoserTreeGTYPE) String() string                              { panic("stub") }

// generic_distinct_int.tmpl, generic_distinct_float64.tmpl
func deadValGTYPE() GTYPE { panic("stub") }

// generic_battle.tmpl
func initBattleGTYPE(i, j leafGTYPE, ii, ji Index) (winner, loser Index) { panic("stub") }
func popBattleGTYPE(i, j leafGTYPE, ii, ji Index) (winner, loser Index)  { panic("stub") }

// generic_unsafe_adapters.tmpl / generic_safe_adapters.tmpl
func sliceLeavesGTYPE(s []leafGTYPE) *leafGTYPE                 { panic("stub") }
func indLeafGTYPE(s *leafGTYPE, i int) *leafGTYPE               { panic("stub") }
func (t *LoserTreeGTYPE) adapter_pasteLeavesPtr(ptr *leafGTYPE) { panic("stub") }
func (t *LoserTreeGTYPE) adapter_pasteNodesPtr(ptr *Index)      { panic("stub") }
