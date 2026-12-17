package day3

import (
	"advent-of-code-2026/utils"
	"fmt"
	"strings"
)

func PartA(data string) string {
	grid := utils.NewGrid(data)
	l := len(strings.Split(data, "\n"))
	n := 0

	for r := range l - 1 {
		for c := range l - 1 {
			if x, _ := grid.Get(r, c); x == '.' {
				continue
			}
			for i := 1; i < l-r; i++ {
				if x, _ := grid.Get(r, c+i); x != '#' {
					continue
				}
				if x, _ := grid.Get(r+i, c); x != '#' {
					continue
				}
				if x, _ := grid.Get(r+i, c+i); x != '#' {
					continue
				}
				n += 1
			}
		}
	}

	return fmt.Sprintf("%d", n)
}
