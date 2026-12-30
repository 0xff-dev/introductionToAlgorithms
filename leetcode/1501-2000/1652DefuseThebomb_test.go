package leetcode

import (
	"slices"
	"testing"
)

func TestLC1652Examples(t *testing.T) {
	tests := []struct {
		code []int
		k    int
		want []int
	}{
		{
			code: []int{5, 7, 1, 4},
			k:    3,
			want: []int{12, 10, 16, 13},
		},
		{
			code: []int{1, 2, 3, 4},
			k:    0,
			want: []int{0, 0, 0, 0},
		},
		{
			code: []int{2, 4, 9, 3},
			k:    -2,
			want: []int{12, 5, 6, 13},
		},
	}
	for i, test := range tests {
		got := decrypt(test.code, test.k)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
