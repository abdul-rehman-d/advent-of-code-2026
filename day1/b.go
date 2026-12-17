package day1

import (
	"fmt"
	"strconv"
	"strings"
)

func PartB(data string) string {
	lines := strings.Split(data, "\n")

	hashmap := map[int]int{}
	three := [][2]int{}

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
	}

	fmt.Println(hashmap)
	for k1, v1 := range hashmap {
		inserted := false
		fmt.Printf("## > %d:%d\n", k1, v1)
		for i, x := range three {
			_, v2 := x[0], x[1]
			if v1 < v2 {
				if len(three) != 3 {
					// grow
					three = append(three, [2]int{})
				}
				copy(three[i+1:], three[i:])
				three[i] = [2]int{k1, v1}
				inserted = true
				break
			}
		}
		if !inserted && len(three) != 3 {
			three = append(three, [2]int{k1, v1})
		}
		fmt.Println(three)
	}

	ans := 1
	for _, x := range three {
		ans *= x[0]
	}

	return fmt.Sprintf("%d", ans)
}
