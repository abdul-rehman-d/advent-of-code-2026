package day2

import (
	"slices"
	"strings"
)

// what it should be sorted into
// to get the max distance
const pattern2 = "rvbgyo"

func getIdx2(x rune) int {
	for i, y := range pattern2 {
		if x == y {
			return i
		}
	}
	return -1
}

func PartB(data string) string {
	p, _, _ := strings.Cut(data, "\n")
	program := []rune(p)

	slices.SortFunc(program, func(a, b rune) int {
		return getIdx2(a) - getIdx2(b)
	})

	return PartA(string(program))
}
