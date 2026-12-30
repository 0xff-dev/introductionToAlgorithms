package leetcode

import (
	"testing"
)

func TestLC2409Examples(t *testing.T) {
	tests := []struct {
		arriveAlice string
		leaveAlice  string
		arriveBob   string
		leaveBob    string
		want        int
	}{
		{
			arriveAlice: "08-15",
			leaveAlice:  "08-18",
			arriveBob:   "08-16",
			leaveBob:    "08-19",
			want:        3,
		},
		{
			arriveAlice: "10-01",
			leaveAlice:  "10-31",
			arriveBob:   "11-01",
			leaveBob:    "12-31",
			want:        0,
		},
	}
	for i, test := range tests {
		got := countDaysTogether(test.arriveAlice, test.leaveAlice, test.arriveBob, test.leaveBob)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
