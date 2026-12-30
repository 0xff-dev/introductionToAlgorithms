package leetcode

import (
	"testing"
)

func TestLC1295Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{12, 345, 2, 6, 7896},
			want: 2,
		},
		{
			nums: []int{555, 901, 482, 1771},
			want: 1,
		},
	}
	for i, test := range tests {
		got := findNumbers(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
