package leetcode

import "testing"

func TestLC2333Examples(t *testing.T) {
	for i, test := range []struct {
		nums1 []int
		nums2 []int
		k1    int
		k2    int
		want  int64
	}{
		{
			nums1: []int{1, 2, 3, 4},
			nums2: []int{2, 10, 20, 19},
			k1:    0,
			k2:    0,
			want:  579,
		},
		{
			nums1: []int{1, 4, 10, 12},
			nums2: []int{5, 8, 6, 9},
			k1:    1,
			k2:    1,
			want:  43,
		},
	} {
		got := minSumSquareDiff(test.nums1, test.nums2, test.k1, test.k2)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
