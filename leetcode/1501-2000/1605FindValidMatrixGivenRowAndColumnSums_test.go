package leetcode

import (
	"slices"
	"testing"
)

func TestRestoreMatrix(t *testing.T) {
	for _, test := range []struct{ rows, columns []int }{
		{[]int{3, 8}, []int{4, 7}},
		{[]int{5, 7, 10}, []int{8, 6, 8}},
		{[]int{0, 3}, []int{1, 0, 2}},
	} {
		matrix := restoreMatrix(slices.Clone(test.rows), slices.Clone(test.columns))
		if len(matrix) != len(test.rows) {
			t.Fatalf("matrix %v has %d rows, want %d", matrix, len(matrix), len(test.rows))
		}
		columns := make([]int, len(test.columns))
		for i, row := range matrix {
			if len(row) != len(columns) {
				t.Fatalf("row %d has %d columns, want %d", i, len(row), len(columns))
			}
			var sum int
			for j, value := range row {
				if value < 0 {
					t.Fatalf("negative entry at (%d, %d): %d", i, j, value)
				}
				sum += value
				columns[j] += value
			}
			if sum != test.rows[i] {
				t.Errorf("row %d sums to %d, want %d", i, sum, test.rows[i])
			}
		}
		if !slices.Equal(columns, test.columns) {
			t.Errorf("column sums = %v, want %v", columns, test.columns)
		}
	}
}
