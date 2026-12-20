package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/klaus112/advent_of_code/2026/day01"
	"github.com/klaus112/advent_of_code/2026/day02"
	"github.com/klaus112/advent_of_code/2026/day03"
	"github.com/klaus112/advent_of_code/2026/day04"
	"github.com/klaus112/advent_of_code/2026/day05"
	"github.com/klaus112/advent_of_code/2026/day06"
	"github.com/klaus112/advent_of_code/aoc"
)

var solutions = []aoc.Solution{
	day01.Solution,
	day02.Solution,
	day03.Solution,
	day04.Solution,
	day05.Solution,
	day06.Solution,
}

func main() {
	input, err := parseInput()
	if err != nil {
		fmt.Println(err.Error())

		return
	}

	day := input.yearDay
	solution, ok := get(day)
	if !ok {
		fmt.Printf("no solution for day %s'\n", day)

		return
	}

	fileName := aoc.InputPath(day)
	f, err := os.Open(fileName)
	if err != nil {
		fmt.Println(fmt.Errorf("could not open file %s: %w", fileName, err).Error())

		return
	}
	defer f.Close()

	var res string

	part := input.part
	switch part {
	case 1:
		res, err = solution.Part1(f)
	case 2:
		res, err = solution.Part2(f)
	default:
		fmt.Println("There are only two parts for advent of code")

		return
	}

	if err != nil {
		fmt.Println(fmt.Errorf("failed to compute solution: %s", err))

		return
	}

	fmt.Printf("The solution is: %s\n", res)
}

func get(key string) (aoc.Solution, bool) {
	for _, s := range solutions {
		if key == s.Key() {
			return s, true
		}
	}

	return aoc.Solution{}, false
}

type commandLineInput struct {
	yearDay  string
	part     int
	filePath string
}

func parseInput() (commandLineInput, error) {
	args := os.Args
	binaryName := filepath.Base(os.Args[0])

	if len(args) != 3 {
		return commandLineInput{}, fmt.Errorf("Expected input of '%s yyyy/dd partNum', e.g.: '%s 2026/01 1'", binaryName, binaryName)
	}

	key := args[1]

	partNum, err := strconv.Atoi(args[2])
	if err != nil {
		return commandLineInput{}, fmt.Errorf("Invalid part num supplied (should be 1 or 2 but was '%s'): %w", args[2], err)
	}
	if partNum != 1 && partNum != 2 {
		return commandLineInput{}, fmt.Errorf("Invalid part num supplied, should be 1 or 2 but was: '%d'", partNum)
	}

	return commandLineInput{yearDay: key, part: partNum}, nil
}
