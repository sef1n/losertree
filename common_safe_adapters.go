//go:build safe

package losertree

// adapter_sliceNodes returns a pointer to the first element of s.
// Similar to unsafe.SliceData(s).
func adapter_sliceNodes(s []Index) []Index {
	return s
}

// adapter_indNode returns a pointer to the ith node, starting from s.
// It is equivalent to &s[i], but skips bounds checking.
func adapter_indNode(s []Index, i int) *Index {
	return &s[i]
}
