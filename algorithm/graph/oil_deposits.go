package graph

// CountOilDeposits counts groups of '@' cells connected horizontally,
// vertically, or diagonally.
func CountOilDeposits(grid []string) int {
	visited := make([][]bool, len(grid))
	for row, cells := range grid {
		visited[row] = make([]bool, len(cells))
	}

	type cell struct{ row, col int }
	var stack []cell
	deposits := 0
	for row, cells := range grid {
		for col := 0; col < len(cells); col++ {
			if cells[col] != '@' || visited[row][col] {
				continue
			}
			deposits++
			visited[row][col] = true
			stack = append(stack, cell{row, col})
			for len(stack) > 0 {
				current := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for nextRow := max(0, current.row-1); nextRow <= min(len(grid)-1, current.row+1); nextRow++ {
					for nextCol := max(0, current.col-1); nextCol <= min(len(grid[nextRow])-1, current.col+1); nextCol++ {
						if grid[nextRow][nextCol] == '@' && !visited[nextRow][nextCol] {
							visited[nextRow][nextCol] = true
							stack = append(stack, cell{nextRow, nextCol})
						}
					}
				}
			}
		}
	}
	return deposits
}
