package aoc

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// PartFunc computing a solution for the supplied input r.
// Returning an error if something is wrong with the supplied input, otherwise the result as a string.
type PartFunc func(r io.Reader) (string, error)

// Solution for advent of code of a single year and day.
// Contains both part1 and part2.
type Solution struct {
	Year  int
	Day   int
	Part1 PartFunc
	Part2 PartFunc
}

func (s Solution) Key() string {
	return fmt.Sprintf("%d/%02d", s.Year, s.Day)
}

// InputPath for a real puzzle input based on the solutions key.
// Example Output for "2026/01" -> "inputs/2026_01.txt“ on a unix system.
func InputPath(key string) string {
	// A key like 2026/01 turns into 2026_01.txt
	fileName := fmt.Sprintf("%s.txt", strings.Replace(key, "/", "_", 1))

	return filepath.Join("inputs", fileName)
}
