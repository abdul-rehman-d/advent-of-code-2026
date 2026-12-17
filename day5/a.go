package day5

import (
	"fmt"
	"strconv"
	"strings"
)

type Op struct {
	kind string
	call func(int) int
}

func PartA(data string) string {
	data, _, _ = strings.Cut(data, "\n")
	ops := parseOps(data)

	lastnumbers := map[int]bool{}
	lastnumbers[0] = true

	for range 3 {
		newNumbers := map[int]bool{}
		for x := range lastnumbers {
			for _, op := range ops {
				newNumbers[op.call(x)] = true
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

func parseOps(data string) []Op {
	instructions := strings.SplitSeq(data, " ")

	ops := []Op{}

	for ins := range instructions {
		// cut []
		ins = ins[1 : len(ins)-1]

		if ins == "oct" {
			ops = append(ops, Op{
				kind: "oct",
				call: func(value int) int {
					return oct(value)
				}})
			continue
		}

		if ins == "bksp" {
			ops = append(ops, Op{
				kind: "bksp",
				call: func(value int) int {
					return bksp(value)
				}})
			continue
		}

		if ins[0] == '*' {
			a, _ := strconv.Atoi(ins[1:])
			ops = append(ops, Op{
				kind: "multiply",
				call: func(value int) int {
					return multiply(value, a)
				}})
			continue
		}

		if ins[0] == '/' {
			a, _ := strconv.Atoi(ins[1:])
			ops = append(ops, Op{
				kind: "divide",
				call: func(value int) int {
					return divide(value, a)
				}})
			continue
		}

		if aStr, bStr, has := strings.Cut(ins, "->"); has {
			ops = append(ops, Op{
				kind: "replace",
				call: func(value int) int {
					return replace(value, aStr, bStr)
				}})
		} else {
			a, _ := strconv.Atoi(aStr)
			ops = append(ops, Op{
				kind: "append",
				call: func(value int) int {
					return appendF(value, a)
				}})
		}
	}

	return ops
}

func appendF(value, a int) int {
	if value == 0 {
		return a
	}

	valueStr := fmt.Sprintf("%d%d", value, a)
	value, _ = strconv.Atoi(valueStr)
	return value
}

func multiply(value, a int) int {
	value *= a
	return value
}

func divide(value, a int) int {
	if value == 0 || a == 0 {
		return 0
	}
	value /= a
	return value
}

func replace(value int, a, b string) int {
	valueStr := strings.ReplaceAll(
		fmt.Sprintf("%d", value), a, b,
	)
	value, _ = strconv.Atoi(valueStr)
	return value
}

func oct(value int) int {
	valueStr := fmt.Sprintf("%o", value)
	value, _ = strconv.Atoi(valueStr)
	return value
}

func bksp(value int) int {
	valueStr := fmt.Sprintf("%d", value)
	valueStr = valueStr[:len(valueStr)-1]
	if len(valueStr) == 0 {
		return 0
	}
	value, _ = strconv.Atoi(valueStr)
	return value
}
