package leetcode

import "sort"

func minDeletion(s string, k int) int {
	cnt := [26]int{}
	for i := range s {
		cnt[s[i]-'a']++
	}
	keys := make([]int, 0, 26)
	for i := range cnt {
		if cnt[i] == 0 {
			continue
		}
		keys = append(keys, cnt[i])
	}
	n := len(keys)
	if n <= k {
		return 0
	}
	sort.Ints(keys)
	var ret int
	for i := range keys {
		if i >= n-k {
			break
		}
		ret += keys[i]
	}

	return ret
}
