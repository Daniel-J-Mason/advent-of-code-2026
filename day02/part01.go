package main

import (
	"advent-of-code-2026/common"
	"cmp"
	"fmt"
	"slices"
	"strings"
)

func main() {
	input := common.ParseToText("day02.txt")

	result1 := travelDistance(input)

	fmt.Println(result1)

	result2 := travelDistance(preSort(input))

	fmt.Println(result2)
}

func travelDistance(instructions string) int {
	distance := 0
	previous := 'r'
	repeatingPattern := "roygbvroygbv"

	for _, r := range instructions {
		startIdx := strings.IndexRune(repeatingPattern, previous) + 1

		substring := repeatingPattern[startIdx:]

		endIdx := strings.IndexRune(substring, r)

		distance += endIdx + 1

		previous = r
	}

	return distance
}

func preSort(instructions string) string {
	order := map[rune]int{
		'r': 0,
		'v': 1,
		'b': 2,
		'g': 3,
		'y': 4,
		'o': 5,
	}

	runes := []rune(instructions)
	slices.SortFunc(runes, func(a, b rune) int {
		return cmp.Compare(order[a], order[b])
	})

	return string(runes)
}
