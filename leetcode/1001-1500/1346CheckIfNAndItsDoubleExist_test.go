package leetcode

import (
	"testing"
)

func TestLC1346Examples(t *testing.T) {
	tests := []struct {
		arr  []int
		want bool
	}{
		{
			arr:  []int{10, 2, 5, 3},
			want: true,
		},
		{
			arr:  []int{3, 1, 7, 11},
			want: false,
		},
	}
	for i, test := range tests {
		got := checkIfExist(test.arr)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
