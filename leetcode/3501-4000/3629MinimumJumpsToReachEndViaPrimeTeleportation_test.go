package leetcode

import "testing"

func TestLC3629Examples(t *testing.T) {
	for i, test := range []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 4, 6},
			want: 2,
		},
		{
			nums: []int{2, 3, 4, 7, 9},
			want: 2,
		},
		{
			nums: []int{4, 6, 5, 8},
			want: 3,
		},
	} {
		got := minJumps3629(test.nums)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}

func TestPrimeTeleportationRejectsCompositeOrigins(t *testing.T) {
	if got := minJumps3629([]int{4, 1, 4}); got != 2 {
		t.Fatalf("minJumps3629([4 1 4]) = %d, want 2", got)
	}
}
