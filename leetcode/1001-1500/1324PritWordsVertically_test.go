package leetcode

import (
	"slices"
	"testing"
)

func TestLC1324Examples(t *testing.T) {
	tests := []struct {
		s    string
		want []string
	}{
		{
			s:    "HOW ARE YOU",
			want: []string{"HAY", "ORO", "WEU"},
		},
		{
			s:    "TO BE OR NOT TO BE",
			want: []string{"TBONTB", "OEROOE", "   T"},
		},
		{
			s:    "CONTEST IS COMING",
			want: []string{"CIC", "OSO", "N M", "T I", "E N", "S G", "T"},
		},
	}
	for i, test := range tests {
		got := printVertically(test.s)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
