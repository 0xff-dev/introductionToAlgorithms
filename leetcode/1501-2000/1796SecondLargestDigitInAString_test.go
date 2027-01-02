package leetcode

import "testing"

func TestSecondHighest(t *testing.T) {
	s, want := "dfa12321afd", 2
	if r := secondHighest(s); r != want {
		t.Fatalf("expect %d get %d", want, r)
	}

	s, want = "abc1111", -1
	if r := secondHighest(s); r != want {
		t.Fatalf("expect %d get %d", want, r)
	}
}
