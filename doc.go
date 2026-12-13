// Package losertree implements a loser tree algorithm for efficient k-way merging.
//
// By default it uses unsafe to avoid bounds checking during slice indexing
// (the fastest build). A bounds-checked variant is available behind the
// `safe` build tag:
//
//	go build -tags safe
//
// Both variants share the same algorithm and public API (InitInt, Upd, Kill,
// Pop) but differ in their tree struct: the unsafe one caches nodesPtr and
// leavesPtr, while the safe one keeps only the slice headers and indexes
// them directly. The safe build does not import unsafe at all.
//
// Both variants are covered by the test suite:
//
//	go test ./...
//	go test -tags safe ./...
//
// The unsafe build is additionally guarded by
// `go test -gcflags=all=-d=checkptr=2` and a fuzz test against slices.Sort.
package losertree
