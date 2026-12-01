package main

import (
	"advent-of-code-2026/common"
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

type KeyValue struct {
	Key   string
	Value int
}

func main() {
	input := common.ParseToArray("day01.txt")

	result := threeSortedFrequent(input, highestSortFunc)

	fmt.Println(multiplyThree(result))

	result2 := threeSortedFrequent(input, lowestSortFunc)

	fmt.Println(multiplyThree(result2))
}

func threeSortedFrequent(input []string, sortFunc func(a, b KeyValue) int) []string {
	numStringAndCount := make(map[string]int)
	var result []string

	for _, num := range input {
		numStringAndCount[num]++
	}

	keyValues := make([]KeyValue, 0, len(numStringAndCount))

	for k, v := range numStringAndCount {
		keyValues = append(keyValues, KeyValue{k, v})
	}

	slices.SortFunc(keyValues, sortFunc)

	for i := range 3 {
		result = append(result, keyValues[i].Key)
	}

	return result
}

func lowestSortFunc(a, b KeyValue) int {
	return cmp.Compare(a.Value, b.Value)
}

func highestSortFunc(a, b KeyValue) int {
	return cmp.Compare(b.Value, a.Value)
}

func multiplyThree(topThree []string) int {
	cumulative := 1

	for _, v := range topThree {
		num, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}

		cumulative *= num
	}

	return cumulative
}
