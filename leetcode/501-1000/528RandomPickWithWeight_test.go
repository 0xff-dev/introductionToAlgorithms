package leetcode

import (
	"math/rand"
	"testing"
)

func TestRandomPickWithWeight(t *testing.T) {
	single := Constructor528([]int{1})
	if got := single.PickIndex(); got != 0 {
		t.Fatalf("PickIndex with one weight = %d, want 0", got)
	}

	solution := Constructor528([]int{1, 4, 2})
	solution.r = rand.New(rand.NewSource(528))
	reference := rand.New(rand.NewSource(528))
	for range 50 {
		bucket := reference.Intn(7)
		want := 0
		switch {
		case bucket >= 5:
			want = 2
		case bucket >= 1:
			want = 1
		}
		if got := solution.PickIndex(); got != want {
			t.Fatalf("PickIndex for draw %d = %d, want %d", bucket, got, want)
		}
	}
}
