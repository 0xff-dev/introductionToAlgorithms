package leetcode

import (
	"testing"
)

func TestLC1419Examples(t *testing.T) {
	tests := []struct {
		croakOfFrogs string
		want         int
	}{
		{
			croakOfFrogs: "croakcroak",
			want:         1,
		},
		{
			croakOfFrogs: "crcoakroak",
			want:         2,
		},
		{
			croakOfFrogs: "croakcrook",
			want:         -1,
		},
	}
	for i, test := range tests {
		got := minNumberOfFrogs(test.croakOfFrogs)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
