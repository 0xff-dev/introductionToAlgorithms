package leetcode

import "testing"

func TestAlphabetBoardPath(t *testing.T) {
	board := []string{"abcde", "fghij", "klmno", "pqrst", "uvwxy", "z"}
	for _, target := range []string{"leet", "code", "zaz", "zz", "a"} {
		steps := alphabetBoardPath(target)
		row, col := 0, 0
		var visited []byte
		for _, step := range steps {
			switch step {
			case 'U':
				row--
			case 'D':
				row++
			case 'L':
				col--
			case 'R':
				col++
			case '!':
				visited = append(visited, board[row][col])
			default:
				t.Fatalf("unknown instruction %q for %q", step, target)
			}
			if row < 0 || row >= len(board) || col < 0 || col >= len(board[row]) {
				t.Fatalf("path %q for %q walks off the board", steps, target)
			}
		}
		if string(visited) != target {
			t.Errorf("path %q spells %q, want %q", steps, visited, target)
		}
		minMoves, prev := 0, 0
		for _, letter := range []byte(target) {
			position := int(letter - 'a')
			dy, dx := position/5-prev/5, position%5-prev%5
			minMoves += max(dy, -dy) + max(dx, -dx)
			prev = position
		}
		if len(steps) != minMoves+len(target) {
			t.Errorf("path %q for %q has %d instructions, want %d", steps, target, len(steps), minMoves+len(target))
		}
	}
}
