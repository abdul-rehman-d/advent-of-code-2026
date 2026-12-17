package day3

import (
	"advent-of-code-2026/utils"
	"fmt"
	"strings"
)

func PartB(data string) string {
	grid := utils.NewGrid(data)
	l := len(strings.Split(data, "\n"))
	n := 0

	for r := range l - 1 {
		for c := range l - 1 {
			if x, _ := grid.Get(r, c); x == '.' {
				continue
			}
			for dr := 1; dr < l-r; dr++ {
				for dc := 0; dc < l-c; dc++ {
					if x, _ := grid.Get(r+dr, c+dc); x != '#' {
						continue
					}
					if x, _ := grid.Get(r-dc, c+dr); x != '#' {
						continue
					}
					if x, _ := grid.Get(r+dr-dc, c+dc+dr); x != '#' {
						continue
					}
					n += 1
				}
			}
		}
	}

	return fmt.Sprintf("%d", n)
}
