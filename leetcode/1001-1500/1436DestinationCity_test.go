package leetcode

import (
	"testing"
)

func TestLC1436Examples(t *testing.T) {
	tests := []struct {
		paths [][]string
		want  string
	}{
		{
			paths: [][]string{{"London", "New York"}, {"New York", "Lima"}, {"Lima", "Sao Paulo"}},
			want:  "Sao Paulo",
		},
		{
			paths: [][]string{{"B", "C"}, {"D", "B"}, {"C", "A"}},
			want:  "A",
		},
		{
			paths: [][]string{{"A", "Z"}},
			want:  "Z",
		},
	}
	for i, test := range tests {
		got := destCity(test.paths)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
