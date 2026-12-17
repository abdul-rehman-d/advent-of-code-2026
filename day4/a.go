package day4

import (
	"advent-of-code-2026/utils"
	"fmt"
)

func verify(ins string, x int) bool {
	chunk := ins[:x]
	for cs := 1; cs <= len(ins)/x; cs++ { // chunk start = cs
		for j, chunkByte := range chunk {
			idx := (cs * x) + j
			if idx == len(ins) {
				break
			}

			insByte := ins[(cs*x)+j]
			if chunkByte == rune(insByte) || insByte == '?' {
				// valid
				continue
			}
			if chunkByte == '?' {
				chunk = chunk[:j] + string(insByte) + chunk[j+1:]
				continue
			}
			return false
		}
	}
	return true
}

func PartA(data string) string {
	loi := utils.GetLines(data)
	n := 0

	for _, instructions := range loi {
		l := len(instructions)
		for x := 1; x <= l; x++ {
			if verify(instructions, x) {
				n += x
				break
			}
		}
	}

	return fmt.Sprintf("%d", n)
}
