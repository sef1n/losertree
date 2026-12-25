package losertree

import (
	"math/bits"
)

// nextPowerOfTwo returns the smallest power of two not less than n.
func nextPowerOfTwo(n int) int {
	if n <= 1 {
		return 1
	}
	return 1 << bits.Len(uint(n-1))
}
