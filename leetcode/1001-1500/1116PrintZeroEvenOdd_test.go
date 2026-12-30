package leetcode

import (
	"slices"
	"sync"
	"testing"
)

func TestPrintZeroEvenOdd(t *testing.T) {
	for _, n := range []int{1, 2, 5, 12} {
		printer := NewZeroEvenOdd(n)
		output := make(chan int, 2*n)
		emit := func(value int) { output <- value }
		var workers sync.WaitGroup
		workers.Go(func() { printer.Odd(emit) })
		workers.Go(func() { printer.Even(emit) })
		workers.Go(func() { printer.Zero(emit) })
		waitForProblemWorkers(t, &workers)

		var want []int
		for value := 1; value <= n; value++ {
			want = append(want, 0, value)
		}
		if got := readProblemOutput(output); !slices.Equal(got, want) {
			t.Errorf("output for n=%d = %v, want %v", n, got, want)
		}
	}
}
