package leetcode

import (
	"testing"
)

func TestLC2517Examples(t *testing.T) {
	tests := []struct {
		price []int
		k     int
		want  int
	}{
		{
			price: []int{13, 5, 1, 8, 21, 2},
			k:     3,
			want:  8,
		},
		{
			price: []int{1, 3, 1},
			k:     2,
			want:  2,
		},
		{
			price: []int{7, 7, 7, 7},
			k:     2,
			want:  0,
		},
	}
	for i, test := range tests {
		got := maximumTastiness(test.price, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
