package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/klaus112/advent_of_code/2026/day01"
)

type solutionFn func(ctx context.Context, file io.Reader) error

var solutionMap map[string]solutionFn

func init() {
	solutionMap = map[string]solutionFn{
		"2026-01/1": day01.Part1,
	}
}

func main() {
	fileName := "2026/day01/input.txt"
	f, err := os.Open(fileName)
	if err != nil {
		panic(fmt.Errorf("could not open file %s: %w", fileName, err))
	}
	defer f.Close()

	err = solutionMap["2026-01/1"](context.Background(), f)
	if err != nil {
		panic(fmt.Errorf("failed to compute solution: %w", err))
	}
}
