package day6

import (
	"testing"
)

const (
	data = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
)

func TestPartA(t *testing.T) {
	expected := 6
	result := PartA(data)

	if expected != result {
		t.Fatalf("\nExpected = %d\nResult = %d\n", expected, result)
	}
}

func TestPartB(t *testing.T) {
	expected := 0
	result := PartB(data)

	if expected != result {
		t.Fatalf("\nExpected = %d\nResult = %d\n", expected, result)
	}
}
