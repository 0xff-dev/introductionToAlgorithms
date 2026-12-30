package leetcode

import "testing"

func TestLC3309Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3},
			want: 30,
		},
		{
			nums: []int{2, 8, 16},
			want: 1296,
		},
	} {
		got := maxGoodNumber(test.nums)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
