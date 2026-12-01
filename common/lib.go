package common

import (
	"os"
	"path/filepath"
	"strings"
)

func ParseToText(inputFilename string) string {
	path := filepath.Join("inputs", inputFilename)
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func ParseToArray(inputFilename string) []string {
	path := filepath.Join("inputs", inputFilename)
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	return strings.Split(string(data), "\n")
}
