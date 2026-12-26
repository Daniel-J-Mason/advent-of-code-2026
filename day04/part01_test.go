package main

import (
	"testing"
)

func TestMinimumCount(t *testing.T) {

	tests := []struct {
		input  string
		output int
	}{
		{
			"?rv",
			2,
		},
		{
			"rgbrgbrgbr",
			3,
		},
		{
			"o??v???y",
			5,
		},
		{
			"??bg?v??",
			4,
		},
		{
			"??b?????",
			1,
		},
		{
			"???",
			1,
		},
	}

	for _, test := range tests {

		got := minimumInstructions(test.input)
		expected := test.output

		if got != expected {
			t.Errorf("got %v, expected %v", got, expected)
		}
	}
}

func TestMinimumConcat(t *testing.T) {

	tests := []struct {
		input  []string
		output int
	}{
		{
			[]string{
				"rro??",
				"?g",
				"?g???",
				"??r?????",
				"??g?",
				"??",
				"yy?v?o",
				"???v",
				"b?g??",
				"?y??v?or",
				"????r?o",
				"??",
				"?????",
				"?r??v?r",
			},
			16,
		},
	}

	for _, test := range tests {

		got := totalConcatInstructions(test.input)
		expected := test.output

		if got != expected {
			t.Errorf("got %v, expected %v", got, expected)
		}
	}
}
