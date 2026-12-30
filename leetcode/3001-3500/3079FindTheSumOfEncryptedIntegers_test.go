package leetcode

import "testing"

func TestLC3079Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3},
			want: 6,
		},
		{
			nums: []int{10, 21, 31},
			want: 66,
		},
	} {
		got := sumOfEncryptedInt(test.nums)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
