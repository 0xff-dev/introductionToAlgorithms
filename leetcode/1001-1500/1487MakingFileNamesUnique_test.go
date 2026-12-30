package leetcode

import (
	"slices"
	"testing"
)

func TestLC1487Examples(t *testing.T) {
	tests := []struct {
		names []string
		want  []string
	}{
		{
			names: []string{"pes", "fifa", "gta", "pes(2019)"},
			want:  []string{"pes", "fifa", "gta", "pes(2019)"},
		},
		{
			names: []string{"gta", "gta(1)", "gta", "avalon"},
			want:  []string{"gta", "gta(1)", "gta(2)", "avalon"},
		},
		{
			names: []string{"onepiece", "onepiece(1)", "onepiece(2)", "onepiece(3)", "onepiece"},
			want:  []string{"onepiece", "onepiece(1)", "onepiece(2)", "onepiece(3)", "onepiece(4)"},
		},
	}
	for i, test := range tests {
		got := getFolderNames(test.names)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
