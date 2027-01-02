package leetcode

func secondHighest(s string) int {
	digit := [10]bool{}
	for i := range s {
		if s[i] >= '0' && s[i] <= '9' {
			digit[s[i]-'0'] = true
		}
	}
	cnt := 0
	for i := 9; i >= 0; i-- {
		if digit[i] {
			cnt++
			if cnt == 2 {
				return i
			}
		}
	}
	return -1
}
