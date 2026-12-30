package dp

func LCSLength(a, b string) int {
	lengths := make([][]int, len(a)+1)
	for i := range lengths {
		lengths[i] = make([]int, len(b)+1)
	}

	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				lengths[i][j] = lengths[i-1][j-1] + 1
			} else {
				lengths[i][j] = max(lengths[i-1][j], lengths[i][j-1])
			}
		}
	}
	return lengths[len(a)][len(b)]
}

func LCSLengthRolling(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	row := make([]int, len(b)+1)
	var diag, above int
	for i := 0; i < len(a); i++ {
		diag = 0
		for j := 1; j <= len(b); j++ {
			above = row[j]
			if a[i] == b[j-1] {
				row[j] = diag + 1
			} else {
				row[j] = max(above, row[j-1])
			}
			// 下一格的左上角。
			diag = above
		}
	}
	return row[len(b)]
}
