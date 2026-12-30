package leetcode

import (
	"testing"
)

func TestLC2053Examples(t *testing.T) {
	tests := []struct {
		arr  []string
		k    int
		want string
	}{
		{
			arr:  []string{"d", "b", "c", "b", "c", "a"},
			k:    2,
			want: "a",
		},
		{
			arr:  []string{"aaa", "aa", "a"},
			k:    1,
			want: "aaa",
		},
		{
			arr:  []string{"a", "b", "a"},
			k:    3,
			want: "",
		},
	}
	for i, test := range tests {
		got := kthDistinct(test.arr, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
