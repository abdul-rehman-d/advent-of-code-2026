package day4

import (
	"fmt"
	"strings"
)

func PartB(data string) string {
	ins := strings.ReplaceAll(data, "\n", "")

	l := len(ins)
	for x := 1; x <= l; x++ {
		if verify(ins, x) {
			return fmt.Sprintf("%d", x)
		}
	}

	return fmt.Sprintf("%d", -1)
}
