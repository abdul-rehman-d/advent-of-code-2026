package day6

import (
	"testing"
)

const (
	data1 = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	data2 = `23-15
4-25,17,22
19-13,1
8-3,23
17-6
15-5,24
2-16,19
25-8,6,11
14-20,8
10-18,7
22-11,9
3-21,15
16-23,24,1
9-2,13
6-14
21-12,5
11-23,2
24-18,7
20-12,3
1-7
5-18`
)

func TestPartA(t *testing.T) {
	expected1 := "6"
	result1 := PartA(data1)

	expected2 := "23"
	result2 := PartA(data2)

	if expected1 != result1 {
		t.Fatalf("\nExpected = %s\nResult = %s\n", expected1, result1)
	}

	if expected2 != result2 {
		t.Fatalf("\nExpected = %s\nResult = %s\n", expected2, result2)
	}
}

func TestPartB(t *testing.T) {
	expected := "12,22"
	result := solvePartB(data1, 7, 3, []Coord{{11, 20}, {10, 22}, {12, 20}})

	if expected != result {
		t.Fatalf("\nExpected = %s\nResult = %s\n", expected, result)
	}
}
