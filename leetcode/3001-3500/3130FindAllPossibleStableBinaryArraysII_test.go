package leetcode

import (
	"testing"
)

func TestLC3130Examples(t *testing.T) {
	tests := []struct {
		zero  int
		one   int
		limit int
		want  int
	}{
		{
			zero:  1,
			one:   1,
			limit: 2,
			want:  2,
		},
		{
			zero:  1,
			one:   2,
			limit: 1,
			want:  1,
		},
		{
			zero:  3,
			one:   3,
			limit: 2,
			want:  14,
		},
	}
	for i, test := range tests {
		got := numberOfStableArrays3130(test.zero, test.one, test.limit)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
