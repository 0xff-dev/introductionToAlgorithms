package backtracking

// CountNQueens counts the ways to place n queens on an n-by-n board.
// A board of size zero has one arrangement, the empty board.
func CountNQueens(n int) int {
	if n < 0 {
		return 0
	}

	columns := make([]int, n)
	return placeQueens(columns, 0)
}

func placeQueens(columns []int, row int) int {
	if row == len(columns) {
		return 1
	}

	count := 0
	for column := range columns {
		safe := true
		for earlierRow, earlierColumn := range columns[:row] {
			if earlierColumn == column || earlierColumn-earlierRow == column-row ||
				earlierColumn+earlierRow == column+row {
				safe = false
				break
			}
		}
		if safe {
			columns[row] = column
			count += placeQueens(columns, row+1)
		}
	}
	return count
}
