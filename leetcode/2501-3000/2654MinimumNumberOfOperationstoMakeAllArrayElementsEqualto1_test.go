package leetcode

import "testing"

func TestLC2654Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 6, 3, 4},
			want: 4,
		},
		{
			nums: []int{2, 10, 6, 14},
			want: -1,
		},
	} {
		got := minOperations2654(test.nums)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
