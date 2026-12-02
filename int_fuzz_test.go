package losertree

import "testing"

func FuzzCycle(f *testing.F) {
	f.Add([]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07})

	s := intVariant()
	gen := func(v int) int { return v }
	f.Fuzz(func(t *testing.T, raw []byte) {
		fuzzCycle(t, s, gen, raw)
	})
}
