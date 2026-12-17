package day6

import (
	"fmt"
)

type DistanceMatrix = map[int]int
type Coord = [2]int
type OrientFunc = func(int, int) (int, int)

const (
	// TARGET = 7 // TEST
	// ROWS   = 3 // TEST
	TARGET = 2026 // MAIN CHALLENGE
	ROWS   = 41   // MAIN CHALLENGE
)

func PartB(data string) int {
	graph := makeGraph(data)

	a, b := findTwoAdjacentCorner(graph)

	// 1,2,3
	distances := make([]Coord, 3)
	// shouldBe := []Coord{{11, 20}, {10, 22}, {12, 20}} // TEST
	shouldBe := []Coord{{47, 30}, {29, 59}, {56, 35}} // MAIN CHALLENGE

	for i := range 3 {
		target := i + 1
		x, y := getCoord(a, b, target, graph)
		distances[i] = [2]int{x, y}
	}

	offset, transform := getCorrectOrientation(distances, shouldBe)

	if transform == nil {
		panic("transform is nil for some reason")
	}

	x, y := transform(getCoord(a, b, TARGET, graph))

	fmt.Println("Printing here because it's a coordinate and changing the function signature will mess everything up.")
	fmt.Printf("Part B Answer => %d,%d\n", x+offset[0], y+offset[1])

	return 0 // printing it above
}

func getCorrectOrientation(distances, shouldBe []Coord) (Coord, OrientFunc) {
	orientations := []OrientFunc{
		func(x, y int) (int, int) { return x, y },
		func(x, y int) (int, int) { return -x, y },
		func(x, y int) (int, int) { return x, -y },
		func(x, y int) (int, int) { return -x, -y },
		func(x, y int) (int, int) { return y, x },
		func(x, y int) (int, int) { return -y, x },
		func(x, y int) (int, int) { return y, -x },
		func(x, y int) (int, int) { return -y, -x },
	}

outer:
	for _, o := range orientations {
		oneX, oneY := o(distances[0][0], distances[0][1])
		baseLine := Coord{
			shouldBe[0][0] - oneX,
			shouldBe[0][1] - oneY,
		}
		for i := 1; i < 3; i++ {
			x, y := distances[i][0], distances[i][1]
			x, y = o(x, y)
			if shouldBe[i][0] != baseLine[0]+x || shouldBe[i][1] != baseLine[1]+y {
				continue outer
			}
		}
		return baseLine, o
	}
	return Coord{}, nil
}

func getCoord(a, b, target int, graph Graph) (int, int) {
	distanceFromA := bfs(a, target, graph)
	distanceFromB := bfs(b, target, graph)

	// x+y = distanceFromA
	// rows-1-x+y = distanceFromB
	x := (ROWS - 1 + distanceFromA - distanceFromB) / 2
	y := distanceFromA - x

	return x, y

}

func bfs(a, b int, graph Graph) int {
	type Node struct {
		value int
		dist  int
	}

	queue := []Node{{a, 0}}
	visited := map[int]bool{a: true}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if curr.value == b {
			return curr.dist
		}

		for next := range graph[curr.value] {
			if visited[next] {
				continue
			}

			visited[next] = true
			queue = append(queue, Node{next, curr.dist + 1})
		}
	}

	return -1
}

func findTwoAdjacentCorner(g Graph) (int, int) {
	corners := make([]int, 4)
	i := 0
	for a, neighbors := range g {
		if len(neighbors) == 2 {
			corners[i] = a
			i++
		}
	}
	a := corners[0]
	var b int
	for _, x := range corners {
		if a == x {
			continue
		}
		d := bfs(a, x, g)
		if d == ROWS-1 {
			b = x
			break
		}
	}

	return a, b
}
