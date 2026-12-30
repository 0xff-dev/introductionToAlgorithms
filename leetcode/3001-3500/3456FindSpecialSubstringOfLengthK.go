package leetcode

func hasSpecialSubstring(s string, k int) bool {
	prev := byte(' ')
	cnt := 0
	for i := range s {
		if s[i] != prev {
			prev = s[i]
			cnt = 0
		}
		cnt++
		if cnt >= k {
			// 0, 1, 2
			lok := i < k || s[i-k] != prev
			rok := i+1 >= len(s) || s[i+1] != prev
			if lok && rok {
				return true
			}
		}
	}
	return false
}
