package leetcode

import (
	"testing"
)

func TestLC1711Examples(t *testing.T) {
	tests := []struct {
		deliciousness []int
		want          int
	}{
		{
			deliciousness: []int{1, 3, 5, 7, 9},
			want:          4,
		},
		{
			deliciousness: []int{1, 1, 1, 3, 3, 3, 7},
			want:          15,
		},
	}
	for i, test := range tests {
		got := countPairs1711(test.deliciousness)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
