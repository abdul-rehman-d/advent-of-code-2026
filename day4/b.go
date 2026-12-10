package day4

import (
	"strings"
)

func PartB(data string) int {
	ins := strings.ReplaceAll(data, "\n", "")

	l := len(ins)
	for x := 1; x <= l; x++ {
		if verify(ins, x) {
			return x
		}
	}

	return -1
}
