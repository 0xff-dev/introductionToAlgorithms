package leetcode

import (
	"math/rand"
	"slices"
	"testing"
)

func TestUpdateMatrix(t *testing.T) {
	for _, impl := range []struct {
		name string
		run  func([][]int) [][]int
	}{
		{"multi-source BFS", updateMatrix},
		{"BFS from each zero", updateMatrix1},
	} {
		t.Run(impl.name, func(t *testing.T) {
			checkMatrixDistances(t, impl.run, [][]int{{0, 0, 0}, {0, 1, 0}, {1, 1, 1}})
			random := rand.New(rand.NewSource(542))
			for range 100 {
				rows, cols := random.Intn(6)+1, random.Intn(6)+1
				matrix := make([][]int, rows)
				for i := range matrix {
					matrix[i] = make([]int, cols)
					for j := range matrix[i] {
						matrix[i][j] = random.Intn(2)
					}
				}
				matrix[random.Intn(rows)][random.Intn(cols)] = 0
				checkMatrixDistances(t, impl.run, matrix)
			}
		})
	}
}

func checkMatrixDistances(t *testing.T, run func([][]int) [][]int, matrix [][]int) {
	t.Helper()
	rows, cols := len(matrix), len(matrix[0])
	input, want := make([][]int, rows), make([][]int, rows)
	for i := range matrix {
		input[i] = slices.Clone(matrix[i])
		want[i] = make([]int, cols)
		for j := range matrix[i] {
			distance := rows + cols
			for r, row := range matrix {
				for c, cell := range row {
					if cell == 0 {
						dx, dy := i-r, j-c
						distance = min(distance, max(dx, -dx)+max(dy, -dy))
					}
				}
			}
			want[i][j] = distance
		}
	}
	got := run(input)
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Fatalf("updateMatrix(%v) = %v, want %v", matrix, got, want)
	}
}
