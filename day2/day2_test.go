package day2

import (
	"testing"
)

const (
	data = `obbvb`
)

type testCase struct {
	I string
	O string
}

func TestPartA(t *testing.T) {
	testCases := []testCase{
		{I: "obbvb", O: "16"},
		{I: "roygbv", O: "11"},
		{I: "vbgyor", O: "30"},
		{I: "vvvvvv", O: "35"},
	}
	for _, tc := range testCases {
		expected := tc.O
		result := PartA(tc.I)

		if expected != result {
			t.Fatalf("\nExpected = %s\nResult = %s\n", expected, result)
		}
	}
}

func TestPartB(t *testing.T) {
	testCases := []testCase{
		{I: "rybryb", O: "32"},
		{I: "vrvbvg", O: "33"},
		{I: "groovyyoyo", O: "55"},
		{I: "roygbvroygbvroygbv", O: "103"},
	}
	for _, tc := range testCases {
		expected := tc.O
		result := PartB(tc.I)

		if expected != result {
			t.Fatalf("\nExpected = %s\nResult = %s\n", expected, result)
		}
	}
}
