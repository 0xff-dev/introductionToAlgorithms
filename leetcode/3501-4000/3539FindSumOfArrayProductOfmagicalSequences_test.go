package leetcode

import (
	"testing"
)

func TestLC3539Examples(t *testing.T) {
	tests := []struct {
		m    int
		k    int
		nums []int
		want int
	}{
		{
			m:    5,
			k:    5,
			nums: []int{1, 10, 100, 10000, 1000000},
			want: 991600007,
		},
		{
			m:    2,
			k:    2,
			nums: []int{5, 4, 3, 2, 1},
			want: 170,
		},
		{
			m:    1,
			k:    1,
			nums: []int{28},
			want: 28,
		},
	}
	for i, test := range tests {
		got := magicalSum(test.m, test.k, test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
