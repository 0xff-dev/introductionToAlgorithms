package leetcode

import (
	"strings"
	"sync"
	"testing"
)

func TestBuildH2O(t *testing.T) {
	for _, arrivals := range []string{"OHH", "HHOOHH", "OOOHHHHHH"} {
		water := NewH2O()
		output := make(chan byte, len(arrivals))
		var workers sync.WaitGroup
		for _, atom := range arrivals {
			if atom == 'H' {
				workers.Go(func() { water.Hydrogen(func() { output <- 'H' }) })
			} else {
				workers.Go(func() { water.Oxygen(func() { output <- 'O' }) })
			}
		}
		waitForProblemWorkers(t, &workers)

		got := string(readProblemOutput(output))
		if len(got) != len(arrivals) {
			t.Fatalf("for arrivals %q, released %q", arrivals, got)
		}
		for i := 0; i < len(got); i += 3 {
			molecule := got[i : i+3]
			if strings.Count(molecule, "H") != 2 || strings.Count(molecule, "O") != 1 {
				t.Fatalf("release order %q splits into an invalid molecule %q", got, molecule)
			}
		}
	}
}
