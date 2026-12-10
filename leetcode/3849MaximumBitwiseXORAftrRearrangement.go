package leetcode

func maximumXor(s string, t string) string {
	one, zero := 0, 0
	for i := range t {
		if t[i] == '0' {
			zero++
			continue
		}
		one++
	}

	ret := make([]byte, len(s))
	for i := range s {
		ret[i] = '0'
		if s[i] == '0' && one > 0 {
			ret[i] = '1'
			one--
		}
		if s[i] == '1' && zero > 0 {
			ret[i] = '1'
			zero--
		}
	}
	return string(ret)
}
