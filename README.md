# losertree

Loser tree (tournament tree) for k-way merge in Go.

- Zero runtime dependencies (standard library only).
- `int` keys.
- No generics in the public API, no callbacks, no interface dispatch in the hot path.
- `unsafe`-based, bounds-check-free indexing by default; an optional
  bounds-checked `safe` build is available via `-tags safe`
  (see [Build variants](#build-variants)).
- One tree per goroutine; not safe for concurrent use.

## Why

`k`-way merge is the bottleneck of every external merge sort:
for each emitted record the tree does `log₂ k` comparisons.
`losertree` is a minimal loser tree with an allocation-free merge loop,
tuned exactly for that workload — `int` keys, two contiguous slices, tiny
inlined comparison helpers. The default `unsafe` build is 13–76% faster than `go-loser`
in the merge loop (43% geomean) and 10–14× faster than `container/heap`
(see [Benchmarks](#benchmarks)); the `safe` build is about 40% slower than
the `unsafe` build on the geomean and roughly on par with `go-loser`.

## Features

- **Heap-ordered layout.**
`nodes[1]` is the root, leaves occupy `nodes[ext..2·ext-1]`.
The path from any leaf to the root is just `i >> 1` -
no level arithmetic in the hot loop.

- **Two flat slices.**
  `leaves []leaf` and `nodes []Index`. No pointer-based nodes, no per-node
  allocations, no per-node pointer graph for the GC to scan. `leaf` is an
  internal generic type; the public tree is a generated concrete `int`
  variant.

- **`int` keys, no abstractions in the hot path.**
  `initBattle*` / `popBattle*` are tiny inlined comparison helpers.
  No `Sequence` interface, no function-pointer callback, no type switch.

- **Streaming API.**
  `InitInt` returns the first winner; then the caller reads the winning
  source, advances it, calls `Upd`/`Kill`, and calls `Pop` for the next
  winner. The caller owns the sequences (files, readers, in-memory slices)
  and advances them by index.

- **`math.MaxInt` is a valid key.**
  Liveness is an `alive` flag on each leaf, so a live `math.MaxInt` beats
  a dead leaf. Dead leaves carry `math.MaxInt` as the sentinel.

- **Deterministic tie-break.**
On equal keys the left leaf wins, so the merge preserves source order.

- **Optional bounds-checked build.**
  The default build is `unsafe`-based. Build with `-tags safe` for a pure-Go,
  bounds-checked variant with the same API: it keeps only the slice headers,
  indexes them directly, and does not import `unsafe`. It trades about 40%
  merge-loop throughput on the geomean for bounds checking; the tests cover
  both variants.

- **Not goroutine-safe.**
  One tree per goroutine; no locks, no atomics.

## Benchmarks

Merge of `k` sorted `int` streams of `n` values against
[`go-loser`](https://github.com/bboreham/go-loser) and the standard
library's [`container/heap`](https://pkg.go.dev/container/heap).
Only the merge loop is timed — exactly `k·n` steps per iteration,
construction is outside the measured region. All benchmarks share the
same names and shapes; see [`benchmarks/`](benchmarks/) for the full
fairness contract. Both `losertree` builds (unsafe by default and safe
via `-tags safe`) are measured.

Environment: `linux/amd64`, Intel Core i5-11400F,
15 runs per benchmark, `BTime=1s`, `benchstat` medians.

| `k` | `n` | `losertree` (unsafe) | `losertree` (safe) | `go-loser` | `container/heap` |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 4 | 100 | **2.03 µs** | 3.07 µs (+51%) | 3.58 µs (+76%) | 21.1 µs (+939%) |
| 4 | 1 000 | **19.2 µs** | 30.1 µs (+57%) | 32.7 µs (+71%) | 207 µs (+982%) |
| 16 | 100 | **10.2 µs** | 15.4 µs (+52%) | 15.2 µs (+50%) | 106 µs (+940%) |
| 16 | 1 000 | **104 µs** | 153 µs (+47%) | 147 µs (+42%) | 1.07 ms (+934%) |
| 64 | 100 | **51.8 µs** | 71.7 µs (+38%) | 69.7 µs (+34%) | 553 µs (+968%) |
| 64 | 1 000 | **594 µs** | 698 µs (+17%) | 674 µs (+13%) | 6.83 ms (+1 049%) |
| 256 | 100 | **247 µs** | 330 µs (+33%) | 312 µs (+26%) | 3.00 ms (+1 114%) |
| 256 | 1 000 | **2.26 ms** | 2.94 ms (+30%) | 3.24 ms (+43%) | 32.6 ms (+1 342%) |
| **geomean** | | **71.8 µs** | **101 µs (+40%)** | **103 µs (+43%)** | **809 µs (+1 027%)** |

Values in parentheses are slowdown relative to the unsafe `losertree`
build. `losertree` (both builds) and `go-loser` do `0 allocs/op` in the
merge loop. The safe build is roughly on par with `go-loser`: that is the
measured cost of bounds checking in the hot loop.

`container/heap` is measured with the straightforward `heap.Interface`
implementation from [`benchmarks/heap`](benchmarks/heap): values are
pushed and popped through `any`, so interface boxing dominates its
allocations. Treat it as a common baseline, not a tuned heap.

Reproduce the `losertree` columns:

```sh
go test -bench=Merge -benchtime=1s -count=15 ./benchmarks/losertree/ | tee losertreeUnsafe.bench
go test -tags safe -bench=Merge -benchtime=1s -count=15 ./benchmarks/losertree/ | tee losertreeSafe.bench
```

Reproduce the `go-loser` and `container/heap` columns:

```sh
go test -bench=Merge -benchtime=1s -count=15 ./benchmarks/goloser/ | tee goloser.bench
go test -bench=Merge -benchtime=1s -count=15 ./benchmarks/heap/ | tee heap.bench
```

## Install

```sh
go get github.com/sef1n/losertree
```

Requires Go 1.27.1 or newer (see [`go.mod`](go.mod)). The module has no
runtime dependencies; the other modules in `go.mod` are used only by
tests and benchmarks.

## Build variants

The default build uses `unsafe` for bounds-check-free indexing:

```sh
go build ./...
go test ./...
```

For a pure-Go, bounds-checked build (no `unsafe` import):

```sh
go build -tags safe ./...
go test -tags safe ./...
```

Both variants share the same public API and algorithm. They differ only in
the tree struct: the unsafe build caches `nodesPtr`/`leavesPtr`, the safe
build keeps just the two slice headers and indexes them with normal bounds
checking. The safe build trades merge-loop throughput for bounds checking
(about 40% slower on the geomean); the benchmarks below report both builds.

## Quick Start

```go
package main

import (
 "fmt"

 "github.com/sef1n/losertree"
)

// streams is k sorted int slices.
func merge(streams [][]int) []int {
 k := len(streams)
 initial := make([]int, k)
 for i := range streams {
  initial[i] = streams[i][0]
  streams[i] = streams[i][1:]
 }

 tree, ind, ok := losertree.InitInt(initial)
 if !ok {
  return nil
 }

 out := make([]int, 0)
 for ok {
  out = append(out, initial[ind]) // or track per-source values

  if len(streams[ind]) == 0 {
   tree.Kill()
  } else {
   initial[ind] = streams[ind][0]
   tree.Upd(initial[ind])
   streams[ind] = streams[ind][1:]
  }
  ind, ok = tree.Pop()
 }
 return out
}

func main() {
 fmt.Println(merge([][]int{{1, 4, 7}, {2, 5}, {3, 6, 8, 9}}))
 // [1 2 3 4 5 6 7 8 9]
}
```

`InitInt` copies the initial keys; the caller still owns and advances the
streams.
