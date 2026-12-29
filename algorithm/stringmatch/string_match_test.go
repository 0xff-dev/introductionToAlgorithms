package stringmatch

import (
	"slices"
	"testing"
)

func TestStringMatch(t *testing.T) {
	algorithms := []struct {
		name  string
		match func(string, string) []int
	}{
		{"native", NativeMatch},
		{"rabin-karp", RabinKarp},
		{"kmp", KMP},
	}
	for _, algorithm := range algorithms {
		t.Run(algorithm.name, func(t *testing.T) {
			for _, test := range []struct {
				pattern, text string
				want          []int
			}{
				{"ab", "zab", []int{1}},
				{"aa", "aaaa", []int{0, 1, 2}},
				{"ababc", "abaeababc", []int{4}},
				{"123", "1", nil},
				{"z", "abc", nil},
				{"", "abc", []int{0, 1, 2, 3}},
				{"猫", "a猫猫", []int{1, 4}},
			} {
				if got := algorithm.match(test.pattern, test.text); !slices.Equal(got, test.want) {
					t.Errorf("match %q in %q = %v, want %v", test.pattern, test.text, got, test.want)
				}
			}
		})
	}
}
