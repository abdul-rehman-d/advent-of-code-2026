package day6

import (
	"advent-of-code-2026/utils"
	"fmt"
	"strconv"
	"strings"
)

type Neighbors map[int]bool
type Graph = map[int]Neighbors

func PartA(data string) string {
	graph := makeGraph(data)

	for len(graph) > 1 {
		toRemove := []int{}
		for a, neighbors := range graph {
			if len(neighbors) < 4 {
				toRemove = append(toRemove, a)
			}
		}
		for _, a := range toRemove {
			for neighbor := range graph {
				delete(graph[neighbor], a)
			}
			delete(graph, a)
		}
	}

	for k := range graph {
		return fmt.Sprintf("%d", k)
	}

	return fmt.Sprintf("%d", -1)
}

func print(g Graph) {
	for a, v := range g {
		fmt.Printf("%d->", a)
		for b := range v {
			fmt.Printf("%d,", b)
		}
		fmt.Println()
	}
}

func makeGraph(data string) Graph {
	lines := utils.GetLines(data)

	graph := make(Graph)

	for _, line := range lines {
		aStr, listOfNums, _ := strings.Cut(line, "-")
		a, _ := strconv.Atoi(aStr)
		for s := range strings.SplitSeq(listOfNums, ",") {
			b, _ := strconv.Atoi(s)

			if graph[a] == nil {
				graph[a] = make(Neighbors)
			}
			if graph[b] == nil {
				graph[b] = make(Neighbors)
			}

			graph[a][b] = true
			graph[b][a] = true
		}
	}

	return graph
}
