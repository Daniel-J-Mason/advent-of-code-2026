package main

import (
	"testing"
)

func BenchmarkTravelDistance(b *testing.B) {
	tests := []struct {
		input  string
		output int
	}{
		{
			"obbvb",
			16,
		},
		{
			"roygbv",
			11,
		},
		{
			"vbgyor",
			30,
		},
		{
			"vvvvvv",
			35,
		},
	}

	for _, v := range tests {
		got := travelDistance(v.input)
		expected := v.output

		if got != expected {
			b.Errorf("got %v, expected %v", got, expected)
		}
	}
}

func BenchmarkPreSort(b *testing.B) {
	tests := []struct {
		input  string
		output string
	}{
		{
			"rybryb",
			"rrbbyy",
		},
		{
			"vrvbvg",
			"rvvvbg",
		},
	}

	for _, v := range tests {
		got := preSort(v.input)
		expected := v.output

		if got != expected {
			b.Errorf("got %v, expected %v", got, expected)
		}
	}
}

func BenchmarkComposite(b *testing.B) {
	tests := []struct {
		input  string
		output int
	}{
		{
			"groovyyoyo",
			55,
		},
		{
			"roygbvroygbvroygbv",
			103,
		},
	}

	for _, v := range tests {
		got := travelDistance(preSort(v.input))
		expected := v.output

		if got != expected {
			b.Errorf("got %v, expected %v", got, expected)
		}
	}
}
