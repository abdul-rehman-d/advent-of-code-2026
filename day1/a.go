package day1

import (
	"fmt"
	"strconv"
	"strings"
)

func PartA(data string) string {
	lines := strings.Split(data, "\n")

	hashmap := map[int]int{}
	three := []int{}

	for _, idStr := range lines {
		if len(idStr) == 0 {
			continue // empty line at end probs
		}
		id, _ := strconv.Atoi(idStr)

		newVal := 1
		if v, ok := hashmap[id]; ok {
			newVal += v
		}
		hashmap[id] = newVal

		isAlready := false
		for i, k := range three {
			if k == id {
				isAlready = true
				break
			}
			if newVal > hashmap[k] {
				copy(three[i+1:], three[i:])
				three[i] = id
				break
			}
		}
		if len(three) != 3 && !isAlready {
			three = append(three, id)
		}
	}

	return fmt.Sprintf("%d", three[0]*three[1]*three[2])
}
