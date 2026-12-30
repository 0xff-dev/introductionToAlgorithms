package leetcode

func minimumBuckets(hamsters string) int {
	n := len(hamsters)
	ret := 0
	for i := 0; i < n; i++ {
		if hamsters[i] == 'H' {
			if i < n-1 && hamsters[i+1] == '.' {
				// 放一个
				ret++
				i += 2 // 即使i+2是H, i+1页满足了，所以配合i++,直接到 i+3的位置
				continue
			}
			if i >= 1 && hamsters[i-1] == '.' {
				//只能自己吃
				ret++
				continue
			}
			return -1
		}
	}

	return ret
}
