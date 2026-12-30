package leetcode

import (
	"slices"
	"testing"
)

func TestRotateTheBox(t *testing.T) {
	for _, test := range []struct {
		box  [][]byte
		want []string
	}{
		{[][]byte{[]byte("#.#")}, []string{".", "#", "#"}},
		{[][]byte{[]byte("#.*.")}, []string{".", "#", "*", "."}},
		{[][]byte{[]byte("#.#"), []byte("#*.")}, []string{"#.", "*#", ".#"}},
	} {
		rotated := rotateTheBox(test.box)
		got := make([]string, len(rotated))
		for i, row := range rotated {
			got[i] = string(row)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("rotated box = %q, want %q", got, test.want)
		}
	}
}
