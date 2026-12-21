package main

import (
	"advent-of-code-2026/common"
	"fmt"
	"slices"
)

type Point struct {
	x int
	y int
}

func main() {
	input := common.ParseToArray("day03.txt")

	result1 := squareCount(input)

	fmt.Println(result1)

	result2 := squareCountRotation(input)

	fmt.Println(result2)
}

func squareCount(inputArray []string) int {
	count := 0
	points := parseToPoints(inputArray)

	for i, point := range points {
		var nextCorners []Point
		row := point.y

		for _, nextPoint := range points[i+1:] {
			if nextPoint.y == row {
				nextCorners = append(nextCorners, nextPoint)
			}
		}

		for _, nextCorner := range nextCorners {
			length := nextCorner.x - point.x

			bottomLeft := Point{point.x, point.y + length}
			bottomRight := Point{point.x + length, point.y + length}

			if (slices.Contains(points, bottomLeft)) && (slices.Contains(points, bottomRight)) {
				//fmt.Printf("Found square: %v, %v, %v, %v\n", point, nextCorner, bottomLeft, bottomRight)
				count++
			}
		}
	}

	return count
}

func squareCountRotation(inputArray []string) int {
	count := 0
	points := parseToPoints(inputArray)

	for i, point := range points {
		var nextCorners []Point

		for _, nextPoint := range points[i+1:] {
			if nextPoint.x > point.x {
				nextCorners = append(nextCorners, nextPoint)
				//fmt.Printf("Found nextCorner: %v\n", nextPoint)
			}
		}

		for _, nextCorner := range nextCorners {
			deltax := nextCorner.x - point.x
			deltay := nextCorner.y - point.y

			bottomRight := Point{nextCorner.x - deltay, nextCorner.y + deltax}
			bottomLeft := Point{point.x - deltay, point.y + deltax}

			//fmt.Printf("Checking : %v, %v, %v, %v\n", point, nextCorner, bottomLeft, bottomRight)
			if (slices.Contains(points, bottomLeft)) && (slices.Contains(points, bottomRight)) {
				//fmt.Printf("Found square: %v, %v, %v, %v\n", point, nextCorner, bottomLeft, bottomRight)
				count++
			}
		}
	}

	return count
}

func parseToPoints(inputArray []string) []Point {
	var result []Point

	for rowNum, line := range inputArray {
		runes := []rune(line)
		for index, r := range runes {
			if r == '#' {
				result = append(result, Point{x: index, y: rowNum})
			}
		}
	}

	return result
}
