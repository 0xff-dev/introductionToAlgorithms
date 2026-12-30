package leetcode

import "testing"

func TestCountBattleships(t *testing.T) {
	if got := countBattleships([][]byte{[]byte("X..X"), []byte("...X"), []byte("...X")}); got != 2 {
		t.Errorf("countBattleships([][]byte{[]byte(\"X..X\"), []byte(\"...X\"), []byte(\"...X\")}) = %v, want %v", got, 2)
	}
	if got := countBattleships([][]byte{[]byte("...")}); got != 0 {
		t.Errorf("countBattleships([][]byte{[]byte(\"...\")}) = %v, want %v", got, 0)
	}
}
