package day5

import (
	"fmt"
	"strings"
)

func PartB(data string) string {
	data, _, _ = strings.Cut(data, "\n")
	ops := parseOps(data)

	lastnumbers := map[int]bool{}
	lastnumbers[0] = true

	for range 50 {
		newNumbers := map[int]bool{}
		for x := range lastnumbers {
			for _, op := range ops {
				b := op.call(x)
				if len(fmt.Sprintf("%d", b)) > 4 {
					newNumbers[x] = true
				} else {
					newNumbers[b] = true
				}
			}
		}
		lastnumbers = newNumbers
	}

	n := 0
	for x := range lastnumbers {
		n += x
	}

	return fmt.Sprintf("%d", n)
}
