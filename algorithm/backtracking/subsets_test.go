package backtracking

import "testing"

func TestSubSetDfs(t *testing.T) {
	str := []byte{'a', 'b', 'c', 'd'}
	subSetDfs(str)
}

func TestDfs(t *testing.T) {
	input := []int{1, 2, 4, 7}
	if !dfs(0, 0, 13, input) {
		t.Fatalf("13=2+4+7")
	}
}
