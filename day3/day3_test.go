package day3

import (
	"testing"
)

type testCase struct {
	I string
	O string
}

func TestPartA(t *testing.T) {
	testCases := []testCase{
		{I: `#...#
.....
.....
.....
#...#`, O: "1"},
		{I: `.#..#
.....
.....
.#..#
.....`, O: "1"},
		{I: `.....
.....
.##..
.##..
.....`, O: "1"},
		{I: `#.###
.##.#
##.##
.#.#.
.##.#`, O: "1"},
		{I: `#..#
.##.
.##.
#..#`, O: "2"},
		{I: `#...#
.....
..#.#
.....
#.#.#`, O: "2"},
		{I: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, O: "2"},
		{I: `.##..
.##.#
.....
#.##.
..##.`, O: "2"},
		{I: `#.#.#
.....
#.#.#
.....
#.#.#`, O: "5"},
		{I: `#####
#####
#####
#####
#####`, O: "30"},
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
		{I: `#...#
.....
.....
.....
#...#`, O: "1"},
		{I: `.#...
....#
.....
#....
...#.`, O: "1"},
		{I: `..#..
.....
#...#
.....
..#..`, O: "1"},
		{I: `....#..
.......
#......
.......
......#
.......
..#....`, O: "1"},
		{I: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, O: "6"},
		{I: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, O: "6"},
		{I: `#.###
.##.#
##.##
.#.#.
.##.#`, O: "5"},
		{I: `#######
#######
#######
#######
#######
#######
#######`, O: "196"},
	}
	for _, tc := range testCases {
		expected := tc.O
		result := PartB(tc.I)

		if expected != result {
			t.Fatalf("\nExpected = %s\nResult = %s\n", expected, result)
		}
	}
}
