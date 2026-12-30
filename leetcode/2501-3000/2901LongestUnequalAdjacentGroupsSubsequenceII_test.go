package leetcode

import "testing"

func TestLongestUnequalGroupsSubsequenceWithHamming(t *testing.T) {
	checkGroupSubsequence(t, []string{"bab", "dab", "cab"}, []int{1, 2, 2}, getWordsInLongestSubsequence, true)
	checkGroupSubsequence(t, []string{"a", "b", "abc", "adc", "aat"}, []int{1, 2, 3, 1, 2}, getWordsInLongestSubsequence, true)
	checkGroupSubsequence(t, []string{"xyz"}, []int{1}, getWordsInLongestSubsequence, true)
}
