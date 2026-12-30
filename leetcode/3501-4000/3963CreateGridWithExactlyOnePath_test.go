package leetcode

import "testing"

func TestCreateGrid(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {1, 7}, {7, 1}, {2, 3}, {3, 2}, {6, 7}} {
		m, n := size[0], size[1]
		grid := createGrid(m, n)
		if len(grid) != m {
			t.Fatalf("createGrid(%d, %d) returned %d rows", m, n, len(grid))
		}
		paths := make([]int, n+1)
		paths[1] = 1
		for _, row := range grid {
			if len(row) != n {
				t.Fatalf("row %q has length %d, want %d", row, len(row), n)
			}
			for col := range n {
				switch row[col] {
				case '.':
					paths[col+1] += paths[col]
				case '#':
					paths[col+1] = 0
				default:
					t.Fatalf("unexpected cell %q", row[col])
				}
			}
		}
		if paths[n] != 1 {
			t.Errorf("grid %q has %d paths, want 1", grid, paths[n])
		}
	}
}
