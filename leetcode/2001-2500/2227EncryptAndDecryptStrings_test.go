package leetcode

import "testing"

func TestLC2227Examples(t *testing.T) {
	state := Constructor2227([]byte{'a', 'b', 'c', 'd'}, []string{"ei", "zf", "ei", "am"}, []string{"abcd", "acbd", "adbc", "badc", "dacb", "cadb", "cbda", "abad"})
	{
		got := state.Encrypt("abcd")
		var want string = "eizfeiam"
		if got != want {
			t.Fatalf("step 2 (encrypt): got %v, want %v", got, want)
		}
	}
	{
		got := state.Decrypt("eizfeiam")
		var want int = 2
		if got != want {
			t.Fatalf("step 3 (decrypt): got %v, want %v", got, want)
		}
	}
}
