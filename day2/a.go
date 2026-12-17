package day2

import (
	"fmt"
	"strings"
)

// roygbv... repeating
const pattern = "roygbv"

func getIdx(x rune) int {
	for i, y := range pattern {
		if x == y {
			return i
		}
	}
	return -1
}

func PartA(data string) string {
	program, _, _ := strings.Cut(data, "\n")
	totalDistance := 0 // distance
	currIdx := 0

	for _, next := range program {
		nextIdx := getIdx(next)
		distance := nextIdx - currIdx
		if distance <= 0 {
			distance += len(pattern)
		}
		totalDistance += distance
		currIdx = nextIdx
	}

	return fmt.Sprintf("%d", totalDistance)
}
