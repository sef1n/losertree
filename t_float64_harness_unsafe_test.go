//go:build !safe

package losertree

// The unsafe build caches raw pointers into the tree slices, so its float64Tree
// adapter satisfies pointerTree and checkPointerInvariants can verify that the
// cache aliases the slices. The safe build has no such fields and therefore
// does not implement pointerTree; checkPointerInvariants becomes a no-op there.

func (t treeFloat64) nodesPointer() *Index          { return t.nodesPtr }
func (t treeFloat64) leavesPointer() *leaf[float64] { return t.leavesPtr }

func (t treeMaxValFloat64) nodesPointer() *Index          { return t.nodesPtr }
func (t treeMaxValFloat64) leavesPointer() *leaf[float64] { return t.leavesPtr }
