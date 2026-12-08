// IDE-only declarations for the genny templates in this directory.
package losertree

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
func nextPowerOfTwo(n int) int
func initNodes(ext int) []Index
func initWinners(nodes []Index, ext int) []Index

// common_unsafe.go
func sliceNodes(s []Index) *Index
func indNode(s *Index, i int) *Index

// generic_common.tmpl
func InitGTYPE(values []GTYPE) (t *LoserTreeGTYPE, ind Index, ok bool)
func initLeavesGTYPE(values []GTYPE, ext int) []leafGTYPE
func (t *LoserTreeGTYPE) Upd(next GTYPE)
func (t *LoserTreeGTYPE) Kill()
func (t *LoserTreeGTYPE) Pop() (ind Index, ok bool)
func (t *LoserTreeGTYPE) String() string

// generic_unsafe_int.tmpl (type-specific sentinel and battle functions)
func deadValGTYPE() GTYPE
func initBattleGTYPE(i, j leafGTYPE, ii, ji Index) (winner, loser Index)
func popBattleGTYPE(i, j leafGTYPE, ii, ji Index) (winner, loser Index)

// generic_unsafe_adapters.tmpl / generic_safe_adapters.tmpl
func sliceLeavesGTYPE(s []leafGTYPE) *leafGTYPE
func indLeafGTYPE(s *leafGTYPE, i int) *leafGTYPE
func (t *LoserTreeGTYPE) adapter_pasteLeavesPtr(ptr *leafGTYPE)
func (t *LoserTreeGTYPE) adapter_pasteNodesPtr(ptr *Index)
