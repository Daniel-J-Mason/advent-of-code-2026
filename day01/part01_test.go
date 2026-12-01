package main

import (
	"slices"
	"testing"
)

func BenchmarkThreeMostFrequent(b *testing.B) {
	input := []string{
		"57",
		"57",
		"55",
		"57",
		"76",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76",
	}

	got := threeSortedFrequent(input, highestSortFunc)
	expected := []string{"76", "57", "43"}

	slices.Sort(got)
	slices.Sort(expected)

	if !slices.Equal(got, expected) {
		b.Errorf("got %v, expected %v", got, expected)
	}
}

func BenchmarkMultiplyThree(b *testing.B) {
	got := multiplyThree([]string{"76", "57", "43"})
	expected := 186276

	if got != expected {
		b.Errorf("got %v, expected %v", got, expected)
	}
}

func BenchmarkThreeLeastFrequent(b *testing.B) {
	input := []string{
		"57",
		"57",
		"55",
		"57",
		"76",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76",
	}

	got := threeSortedFrequent(input, lowestSortFunc)
	expected := []string{"78", "55", "45"}

	slices.Sort(got)
	slices.Sort(expected)

	if !slices.Equal(got, expected) {
		b.Errorf("got %v, expected %v", got, expected)
	}
}
