package day1

import (
	"testing"
)

const (
	data = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`
)

func TestPartA(t *testing.T) {
	expected := "186276"
	result := PartA(data)

	if expected != result {
		t.Fatalf("\nExpected = %s\nResult = %s\n", expected, result)
	}
}

func TestPartB(t *testing.T) {
	expected := "193050"
	result := PartB(data)

	if expected != result {
		t.Fatalf("\nExpected = %s\nResult = %s\n", expected, result)
	}
}
