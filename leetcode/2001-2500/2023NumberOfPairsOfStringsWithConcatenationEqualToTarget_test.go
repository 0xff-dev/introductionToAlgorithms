package leetcode

import (
	"testing"
)

func TestLC2023Examples(t *testing.T) {
	tests := []struct {
		nums   []string
		target string
		want   int
	}{
		{
			nums:   []string{"777", "7", "77", "77"},
			target: "7777",
			want:   4,
		},
		{
			nums:   []string{"123", "4", "12", "34"},
			target: "1234",
			want:   2,
		},
		{
			nums:   []string{"1", "1", "1"},
			target: "11",
			want:   6,
		},
	}
	for i, test := range tests {
		got := numOfPairs(test.nums, test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
