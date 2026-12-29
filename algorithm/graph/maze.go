package graph

import (
	"fmt"
)

const INF = 0xffff

type pair struct {
	X, Y int
}

// bfs
// 迷宫最短路径, 从起点开始，向四周发散，当发现可行路径的时候，计算到这里的距离，放入队列。等待下一次的计算。
func bfs(_map [][]byte, dist [][]int, x, y, rows, cols int) int {
	queue := []pair{{x, y}}
	dist[x][y] = 0
	for len(queue) > 0 {
		front := queue[0]
		queue = queue[1:]
		fmt.Println("nowX: ", front.X, " nowY: ", front.Y, " dist: ", dist[front.X][front.Y])
		// if export
		if _map[front.X][front.Y] == 'G' {
			return dist[front.X][front.Y]
		}

		for i := -1; i <= 1; i++ {
			for j := -1; j <= 1; j++ {
				if i == 0 || j == 0 {
					nextX, nextY := front.X+i, front.Y+j
					// condition
					if nextX < 0 || nextX >= rows || nextY < 0 || nextY >= cols || _map[nextX][nextY] == '#' || dist[nextX][nextY] != INF {
						continue
					}
					queue = append(queue, pair{nextX, nextY})
					dist[nextX][nextY] = dist[front.X][front.Y] + 1
				}
			}
		}
	}
	return -1
}
