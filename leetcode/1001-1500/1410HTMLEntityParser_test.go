package leetcode

import "testing"

func TestLC1410Examples(t *testing.T) {
	for i, test := range []struct {
		text string
		want string
	}{
		{
			text: "&amp; is an HTML entity but &ambassador; is not.",
			want: "& is an HTML entity but &ambassador; is not.",
		},
		{
			text: "and I quote: &quot;...&quot;",
			want: "and I quote: \"...\"",
		},
	} {
		got := entityParser(test.text)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
