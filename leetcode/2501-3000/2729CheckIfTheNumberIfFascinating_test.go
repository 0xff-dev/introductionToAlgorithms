package leetcode

import "testing"

func TestLC2729Examples(t *testing.T) {
	for i, test := range []struct {
		n    int
		want bool
	}{
		{
			n:    192,
			want: true,
		},
		{
			n:    100,
			want: false,
		},
	} {
		got := isFascinating(test.n)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
