package leetcode

import "testing"

func TestLC3721Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 5, 4, 3},
			want: 4,
		},
		{
			nums: []int{3, 2, 2, 5, 4},
			want: 5,
		},
		{
			nums: []int{1, 2, 3, 2},
			want: 3,
		},
	} {
		got := longestBalanced3721(test.nums)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
