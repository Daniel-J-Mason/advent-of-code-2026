package main

import (
	"advent-of-code-2026/common"
	"errors"
	"fmt"
	"strings"
)

func main() {
	input := common.ParseToArray("day04.txt")

	result1 := totalInstructions(input)

	fmt.Println(result1)

	result2 := totalConcatInstructions(input)

	fmt.Println(result2)

}

func totalConcatInstructions(inputArray []string) int {

	concat := strings.Join(inputArray, "")

	return minimumInstructions(concat)
}

func totalInstructions(inputArray []string) int {
	result := 0

	for _, inputString := range inputArray {
		result += minimumInstructions(inputString)
	}

	return result
}

func minimumInstructions(inputString string) int {
	size := 1
	subString := inputString[0:1]
	remainder := inputString[len(subString):]
OuterFor:
	for {
		increment := len(subString)

		for i := 0; i < len(remainder); i += increment {
			endCheck := min(increment, len(remainder)-i) //fix

			result, err := sliceMatch(subString, remainder[i:i+endCheck]) //fix
			if err != nil {
				size += 1
				subString = inputString[0:size]
				remainder = inputString[len(subString):]

				continue OuterFor
			}
			subString = result
		}
		break
	}

	return size
}

func sliceMatch(pattern, compareTo string) (string, error) {
	var result []rune
	patternRunes := []rune(pattern)

	for i, r := range []rune(compareTo) {
		p := patternRunes[i]
		if p == '?' || r == p {
			result = append(result, r)
		} else if r == '?' {
			result = append(result, p)

		} else {
			return pattern, errors.New("MismatchError")
		}
	}
	return string(result), nil
}
