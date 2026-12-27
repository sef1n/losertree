//go:build !safe

package losertree

// The unsafe build caches raw pointers into the tree slices, so its intTree
// adapter satisfies pointerTree and checkPointerInvariants can verify that the
// cache aliases the slices. The safe build has no such fields and therefore
// does not implement pointerTree; checkPointerInvariants becomes a no-op there.

func (t treeInt) nodesPointer() *Index      { return t.nodesPtr }
func (t treeInt) leavesPointer() *leaf[int] { return t.leavesPtr }

func (t treeMaxValInt) nodesPointer() *Index      { return t.nodesPtr }
func (t treeMaxValInt) leavesPointer() *leaf[int] { return t.leavesPtr }
