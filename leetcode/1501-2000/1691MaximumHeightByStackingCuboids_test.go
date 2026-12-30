package leetcode

import "testing"

func TestLC1691Examples(t *testing.T) {
	for i, test := range []struct {
		cuboids [][]int
		want    int
	}{
		{
			cuboids: [][]int{{50, 45, 20}, {95, 37, 53}, {45, 23, 12}},
			want:    190,
		},
		{
			cuboids: [][]int{{38, 25, 45}, {76, 35, 3}},
			want:    76,
		},
		{
			cuboids: [][]int{{7, 11, 17}, {7, 17, 11}, {11, 7, 17}, {11, 17, 7}, {17, 7, 11}, {17, 11, 7}},
			want:    102,
		},
	} {
		got := maxHeight(test.cuboids)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
