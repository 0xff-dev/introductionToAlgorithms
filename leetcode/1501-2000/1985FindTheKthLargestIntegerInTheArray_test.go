package leetcode

import (
	"testing"
)

func TestLC1985Examples(t *testing.T) {
	tests := []struct {
		nums []string
		k    int
		want string
	}{
		{
			nums: []string{"3", "6", "7", "10"},
			k:    4,
			want: "3",
		},
		{
			nums: []string{"2", "21", "12", "1"},
			k:    3,
			want: "2",
		},
		{
			nums: []string{"0", "0"},
			k:    2,
			want: "0",
		},
	}
	for i, test := range tests {
		got := kthLargestNumber(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
