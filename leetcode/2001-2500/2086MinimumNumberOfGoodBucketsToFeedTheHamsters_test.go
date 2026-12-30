package leetcode

import (
	"testing"
)

func TestLC2086Examples(t *testing.T) {
	tests := []struct {
		hamsters string
		want     int
	}{
		{
			hamsters: "H..H",
			want:     2,
		},
		{
			hamsters: ".H.H.",
			want:     1,
		},
		{
			hamsters: ".HHH.",
			want:     -1,
		},
	}
	for i, test := range tests {
		got := minimumBuckets(test.hamsters)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
