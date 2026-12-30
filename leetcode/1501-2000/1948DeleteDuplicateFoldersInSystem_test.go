package leetcode

import (
	"slices"
	"testing"
)

func TestLC1948Examples(t *testing.T) {
	for i, test := range []struct {
		paths [][]string
		want  [][]string
	}{
		{
			paths: [][]string{{"a"}, {"c"}, {"d"}, {"a", "b"}, {"c", "b"}, {"d", "a"}},
			want:  [][]string{{"d"}, {"d", "a"}},
		},
		{
			paths: [][]string{{"a"}, {"c"}, {"a", "b"}, {"c", "b"}, {"a", "b", "x"}, {"a", "b", "x", "y"}, {"w"}, {"w", "y"}},
			want:  [][]string{{"c"}, {"c", "b"}, {"a"}, {"a", "b"}},
		},
		{
			paths: [][]string{{"a", "b"}, {"c", "d"}, {"c"}, {"a"}},
			want:  [][]string{{"c"}, {"c", "d"}, {"a"}, {"a", "b"}},
		},
	} {
		got := deleteDuplicateFolder(test.paths)
		want := test.want
		slices.SortFunc(got, slices.Compare[[]string])
		slices.SortFunc(want, slices.Compare[[]string])
		if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
