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

func PartA(data string) int {
	data, _, _ = strings.Cut(data, "\n")
	ops := parseOps(data)
	n := 0
	seen := map[int]bool{}

	var explore func(int, Op, int) int
	explore = func(value int, op Op, pressesLeft int) int {
		value = op.call(value)
		if pressesLeft == 1 {
			if seen[value] {
				return 0
			}
			seen[value] = true
			return value
		}
		n := 0
		for _, op := range ops {
			n += explore(value, op, pressesLeft-1)
		}
		return n
	}

	for _, op := range ops {
		if op.kind == "append" || op.kind == "replace" {
			v := explore(0, op, 3)
			n += v
		}
	}

	return n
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
