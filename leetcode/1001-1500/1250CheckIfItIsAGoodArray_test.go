package leetcode

import "testing"

func TestLC1250Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		want bool
	}{
		{
			nums: []int{12, 5, 7, 23},
			want: true,
		},
		{
			nums: []int{29, 6, 10},
			want: true,
		},
		{
			nums: []int{3, 6},
			want: false,
		},
	} {
		got := isGoodArray(test.nums)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
