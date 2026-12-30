package leetcode

import (
	"cmp"
	"testing"
)

func TestGuessNumber(t *testing.T) {
	for _, secret := range []int{1, 6, 10} {
		got := guessNumber(10, func(guess int) int { return cmp.Compare(secret, guess) })
		if got != secret {
			t.Errorf("guessNumber found %d, want %d", got, secret)
		}
	}
}
