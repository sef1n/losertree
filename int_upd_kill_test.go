package losertree

import "testing"

// intKillCases returns the Kill cases for the generated int variant.
func intKillCases() []killCase[int] {
	return []killCase[int]{
		{name: "k=3 winner leaf 0", in: []int{1, 2, 3}, wantDead: 0, wantNext: 1},
	}
}

// intUpdCases returns the Upd cases for the generated int variant.
func intUpdCases() []updCase[int] {
	return []updCase[int]{
		{name: "raise winner above next", in: []int{1, 2, 3}, wantUpd: 0, next: 100, wantNext: 1},
	}
}

func TestIntKill(t *testing.T) {
	runKillTests(t, intVariant(), intKillCases())
}

func TestIntUpd(t *testing.T) {
	runUpdTests(t, intVariant(), intUpdCases())
}
