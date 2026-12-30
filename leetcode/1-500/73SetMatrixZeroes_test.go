package leetcode

import (
	"reflect"
	"testing"
)

func TestSetZeroes(t *testing.T) {
	for _, test := range []struct{ input, want [][]int }{
		{[][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}, [][]int{{1, 0, 1}, {0, 0, 0}, {1, 0, 1}}},
		{[][]int{{0, 1, 2, 0}, {3, 4, 5, 2}, {1, 3, 1, 5}}, [][]int{{0, 0, 0, 0}, {0, 4, 5, 0}, {0, 3, 1, 0}}},
	} {
		setZeroes(test.input)
		if !reflect.DeepEqual(test.input, test.want) {
			t.Errorf("matrix after setZeroes = %v, want %v", test.input, test.want)
		}
	}
}
