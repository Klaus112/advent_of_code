package day03

import (
	"bufio"
	"fmt"
	"io"

	"github.com/klaus112/advent_of_code/aoc"
)

var Solution = aoc.Solution{Year: 2026, Day: 3, Part1: part1, Part2: part2}

func part1(r io.Reader) (string, error) {
	pi, err := parse(r)
	if err != nil {
		return "", fmt.Errorf("parsing input: %w", err)
	}

	var res int
	for r := range pi {
		for c := range pi[r] {
			if val := pi.get(r, c); val {
				res += pi.matchesForAnchor(position{r, c})
			}
		}
	}

	return fmt.Sprint(res), nil
}

func part2(r io.Reader) (string, error) {
	return "", nil
}

func parse(r io.Reader) (puzzleInput, error) {
	res := make(puzzleInput, 0)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		text := scanner.Text()
		row := make([]bool, 0, len(text))
		for _, r := range text {
			if r == '#' {
				row = append(row, true)
			} else {
				row = append(row, false)
			}

		}
		res = append(res, row)
	}

	return res, scanner.Err()
}

// position in our puzzle input.
type position struct {
	row, column int
}

type puzzleInput [][]bool

// get the val at the specific position, checks if the val is out of bounds and returns false for those cases.
func (pi puzzleInput) get(row, column int) (val bool) {
	if row >= len(pi) {
		return false
	}
	if column >= len(pi[row]) {
		return false
	}

	return pi[row][column]
}

// matchesForAnchor returns the amount of squares which can be build with this anchor position
func (pi puzzleInput) matchesForAnchor(anchor position) int {
	var res int
	rowIdx := anchor.row
	row := pi[rowIdx]

	// check the row for other trees
	for columnIdx := anchor.column + 1; columnIdx < len(row); columnIdx++ {
		if pi.isSquare(anchor, columnIdx-anchor.column) {
			res++
		}
	}

	return res
}

// isSquare returns true if the anchor with the columnIdxOffset forms a perfect square of trees.
// Assumes the anchor is a known tree position.
func (pi puzzleInput) isSquare(anchor position, offset int) bool {
	// all of these positions need to be true, we actually don't even need the bound check,
	// because it returns false anyways.
	return pi.get(anchor.row, anchor.column+offset) &&
		pi.get(anchor.row+offset, anchor.column+offset) &&
		pi.get(anchor.row+offset, anchor.column)
}
