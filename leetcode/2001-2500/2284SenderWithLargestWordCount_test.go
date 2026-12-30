package leetcode

import (
	"testing"
)

func TestLC2284Examples(t *testing.T) {
	tests := []struct {
		messages []string
		senders  []string
		want     string
	}{
		{
			messages: []string{"Hello userTwooo", "Hi userThree", "Wonderful day Alice", "Nice day userThree"},
			senders:  []string{"Alice", "userTwo", "userThree", "Alice"},
			want:     "Alice",
		},
		{
			messages: []string{"How is leetcode for everyone", "Leetcode is useful for practice"},
			senders:  []string{"Bob", "Charlie"},
			want:     "Charlie",
		},
	}
	for i, test := range tests {
		got := largestWordCount(test.messages, test.senders)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
