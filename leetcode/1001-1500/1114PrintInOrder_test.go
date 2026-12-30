package leetcode

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func TestPrintInOrder(t *testing.T) {
	foo := NewFoo()
	output := make(chan int, 3)
	var workers sync.WaitGroup
	workers.Go(func() { foo.Third(func() { output <- 3 }) })
	workers.Go(func() { foo.Second(func() { output <- 2 }) })
	workers.Go(func() { foo.First(func() { output <- 1 }) })
	waitForProblemWorkers(t, &workers)

	if got, want := readProblemOutput(output), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Fatalf("calls ran in order %v, want %v", got, want)
	}
}

func waitForProblemWorkers(t *testing.T, workers *sync.WaitGroup) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		workers.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("goroutines did not finish")
	}
}

func readProblemOutput[T any](output chan T) []T {
	values := make([]T, 0, len(output))
	for len(output) != 0 {
		values = append(values, <-output)
	}
	return values
}
