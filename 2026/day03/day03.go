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
				res += pi.countSquaresInRow(position{row: r, column: c}, r)
			}
		}
	}

	return fmt.Sprint(res), nil
}

func part2(r io.Reader) (string, error) {
	pi, err := parse(r)
	if err != nil {
		return "", fmt.Errorf("parsing input: %w", err)
	}

	var res int
	for r := range pi {
		for c := range pi[r] {
			if val := pi.get(r, c); val {
				res += pi.countSquaresWithRotation(position{row: r, column: c})
			}
		}
	}

	return fmt.Sprint(res), nil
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
	column, row int
}

func (p position) withOffset(offset position) position {
	return position{
		row:    p.row + offset.row,
		column: p.column + offset.column,
	}
}

type puzzleInput [][]bool

// get the val at the specific position, checks if the val is out of bounds and returns false for those cases.
func (pi puzzleInput) get(row, column int) (val bool) {
	if row >= len(pi) || row < 0 {
		return false
	}
	if column >= len(pi[row]) || column < 0 {
		return false
	}

	return pi[row][column]
}

func (pi puzzleInput) getPos(pos position) (val bool) {
	return pi.get(pos.row, pos.column)
}

// countSquaresWithRotation returns the amount of squares which can be build with this anchor position. Allowing for rotated squares.
func (pi puzzleInput) countSquaresWithRotation(anchor position) int {
	var res int
	// start at the anchors row until all rows are exhausted.
	for rowIdx := anchor.row; rowIdx < len(pi); rowIdx++ {
		res += pi.countSquaresInRow(anchor, rowIdx)
	}

	return res
}

// countSquaresInRow based on the anchor position and a possible rowIdx which does not match the anchors row.
func (pi puzzleInput) countSquaresInRow(anchor position, rowIdx int) int {
	var res int
	// check the row for other trees, always starting at the anchors columnIdx+1
	for columnIdx := anchor.column + 1; columnIdx < len(pi[rowIdx]); columnIdx++ {
		if pi.isSquare(anchor, position{row: rowIdx - anchor.row, column: columnIdx - anchor.column}) {
			res++
		}
	}

	return res
}

// isSquare returns true if the anchor and the three derived positions contain a match in the puzzleInput.
// Check isSquare.svg for a diagram explaining it better.
func (pi puzzleInput) isSquare(anchor, offset position) bool {
	vector1 := offset
	endPos1 := anchor.withOffset(vector1)
	// rotate vector1 by 90° clockwise
	vector2 := position{row: vector1.column, column: vector1.row * (-1)}
	endPos2 := anchor.withOffset(vector2)
	// add up vector1 + vector2 to get the final position (all the way south).
	vector3 := position{row: vector1.row + vector2.row, column: vector1.column + vector2.column}
	endPos3 := anchor.withOffset(vector3)

	return pi.getPos(endPos1) && pi.getPos(endPos2) && pi.getPos(endPos3)
}
