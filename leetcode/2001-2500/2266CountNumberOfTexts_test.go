package leetcode

import (
	"testing"
)

func TestLC2266Examples(t *testing.T) {
	tests := []struct {
		pressedKeys string
		want        int
	}{
		{
			pressedKeys: "22233",
			want:        8,
		},
		{
			pressedKeys: "222222222222222222222222222222222222",
			want:        82876089,
		},
	}
	for i, test := range tests {
		got := countTexts(test.pressedKeys)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
