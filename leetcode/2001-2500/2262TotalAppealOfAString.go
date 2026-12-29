package leetcode

func appealSum(s string) int64 {
	lastIndex := [26]int{}
	for i := range 26 {
		lastIndex[i] = -1
	}

	var ret, cur int64
	for i := range s {
		prev := lastIndex[s[i]-'a']
		cur += int64(i - prev)
		ret += cur
		lastIndex[s[i]-'a'] = i
	}
	return ret
}
