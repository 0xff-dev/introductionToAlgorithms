package leetcode

import "testing"

func TestLC3741Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 1, 1, 3},
			want: 6,
		},
		{
			nums: []int{1, 1, 2, 3, 2, 1, 2},
			want: 8,
		},
		{
			nums: []int{1},
			want: -1,
		},
	} {
		got := minimumDistance(test.nums)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
