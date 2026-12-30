package leetcode

import "testing"

func TestLongestUnequalGroupsSubsequence(t *testing.T) {
	checkGroupSubsequence(t, []string{"e", "a", "b"}, []int{0, 0, 1}, getLongestSubsequence, false)
	checkGroupSubsequence(t, []string{"a", "b", "c", "d"}, []int{1, 0, 1, 1}, getLongestSubsequence, false)
	checkGroupSubsequence(t, []string{"xyz"}, []int{0}, getLongestSubsequence, false)
}

func checkGroupSubsequence(t *testing.T, words []string, groups []int, solve func([]string, []int) []string, checkHamming bool) {
	t.Helper()
	canFollow := func(prev, next int) bool {
		if groups[prev] == groups[next] {
			return false
		}
		if !checkHamming {
			return true
		}
		a, b := words[prev], words[next]
		if len(a) != len(b) {
			return false
		}
		diff := 0
		for i := range len(a) {
			if a[i] != b[i] {
				diff++
			}
		}
		return diff == 1
	}

	best := 0
	for mask := 1; mask < 1<<len(words); mask++ {
		length, prev := 0, -1
		for i := range words {
			if mask&(1<<i) == 0 {
				continue
			}
			if prev >= 0 && !canFollow(prev, i) {
				length = 0
				break
			}
			prev = i
			length++
		}
		best = max(best, length)
	}

	got := solve(words, groups)
	index := make(map[string]int, len(words))
	for i, word := range words {
		index[word] = i
	}
	prev := -1
	for _, word := range got {
		next, ok := index[word]
		if !ok || next <= prev || (prev >= 0 && !canFollow(prev, next)) {
			t.Fatalf("%v is not a valid subsequence of %v with groups %v", got, words, groups)
		}
		prev = next
	}
	if len(got) != best {
		t.Errorf("length of %v is %d, want %d", got, len(got), best)
	}
}
