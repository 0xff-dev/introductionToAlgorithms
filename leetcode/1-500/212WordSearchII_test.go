package leetcode

import (
	"slices"
	"testing"
)

func TestFindWords212(t *testing.T) {
	got := findWords212([][]byte{[]byte("oaan"), []byte("etae"), []byte("ihkr"), []byte("iflv")}, []string{"oath", "pea", "eat", "rain"})
	want := []string{"eat", "oath"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("findWords212([][]byte{[]byte(\"oaan\"), []byte(\"etae\"), []byte(\"ihkr\"), []byte(\"iflv\")}, []string{\"oath\", \"pea\", \"eat\", \"rain\"}) = %v, want %v", got, want)
	}

	got = findWords212([][]byte{[]byte("aa")}, []string{"aa", "aaa"})
	want = []string{"aa"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("findWords212([][]byte{[]byte(\"aa\")}, []string{\"aa\", \"aaa\"}) = %v, want %v", got, want)
	}

}
