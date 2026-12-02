package day2

import (
	"testing"
)

const (
	data = `roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv`
)

func TestPartA(t *testing.T) {
	expected := 16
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
