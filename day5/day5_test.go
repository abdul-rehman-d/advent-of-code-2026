package day5

import (
	"testing"
)

const (
	data = "[9] [*9] [/2] [1->9] [oct] [bksp]"
)

func TestPartA(t *testing.T) {
	expected := "4268"
	result := PartA(data)

	if expected != result {
		t.Fatalf("\nExpected = %s\nResult = %s\n", expected, result)
	}
}

func TestPartB(t *testing.T) {
	expected := "35332647"
	result := PartB(data)

	if expected != result {
		t.Fatalf("\nExpected = %s\nResult = %s\n", expected, result)
	}
}
