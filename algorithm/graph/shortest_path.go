package graph

// 终点不可达或起点可达负环时返回 false。
func BellmanFord(edges []Edge, start, end byte) (bool, int) {
	vertices := map[byte]struct{}{start: {}, end: {}}
	for _, edge := range edges {
		vertices[edge.From] = struct{}{}
		vertices[edge.To] = struct{}{}
	}

	distances := map[byte]int{start: 0}
	for range len(vertices) - 1 {
		changed := false
		for _, edge := range edges {
			if distance, improves := shorterDistance(distances, edge); improves {
				distances[edge.To] = distance
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	for _, edge := range edges {
		if _, improves := shorterDistance(distances, edge); improves {
			return false, -1
		}
	}
	distance, reachable := distances[end]
	if !reachable {
		return false, -1
	}
	return true, distance
}

func shorterDistance(distances map[byte]int, edge Edge) (int, bool) {
	from, reachable := distances[edge.From]
	if !reachable {
		return 0, false
	}

	distance := from + edge.Weight
	current, known := distances[edge.To]
	return distance, !known || distance < current
}

// 边权非负。
func Dijkstra(edges []Edge, start byte) map[byte]int {
	adjacent := make(map[byte][]Edge)
	for _, edge := range edges {
		adjacent[edge.From] = append(adjacent[edge.From], edge)
	}

	distances := map[byte]int{start: 0}
	visited := make(map[byte]bool)
	for {
		var nearest byte
		found := false
		for vertex, distance := range distances {
			if !visited[vertex] && (!found || distance < distances[nearest]) {
				nearest = vertex
				found = true
			}
		}
		if !found {
			return distances
		}

		visited[nearest] = true
		for _, edge := range adjacent[nearest] {
			if distance, improves := shorterDistance(distances, edge); improves {
				distances[edge.To] = distance
			}
		}
	}
}
