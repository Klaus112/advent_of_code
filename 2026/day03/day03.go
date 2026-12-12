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
				res += pi.matchesForAnchor(position{row: r, column: c})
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
				res += pi.matchesForAnchorWithRotation(position{row: r, column: c})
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

// matchesForAnchorWithRotation returns the amount of squares which can be build with this anchor position. Allowing for rotated squares.
func (pi puzzleInput) matchesForAnchorWithRotation(anchor position) int {
	var res int

	for rowIdx := anchor.row; rowIdx < len(pi); rowIdx++ {
		for columnIdx := anchor.column + 1; columnIdx < len(pi[rowIdx]); columnIdx++ {
			if pi.isSquareWithRotation(anchor, position{row: rowIdx - anchor.row, column: columnIdx - anchor.column}) {
				res++
			}
		}
	}

	return res
}

func (pi puzzleInput) isSquareWithRotation(anchor, offset position) bool {
	vector1 := offset
	endPos1 := anchor.withOffset(vector1)
	vector2 := position{row: vector1.column, column: vector1.row * (-1)}
	endPos2 := anchor.withOffset(vector2)
	vector3 := position{row: vector1.row + vector2.row, column: vector1.column + vector2.column}
	endPos3 := anchor.withOffset(vector3)

	if anchor.row == 0 && anchor.column == 2 && offset.row == 2 && offset.column == 4 {
		fmt.Printf("Anchor: %+v\n", anchor)
		fmt.Printf("Offset: %+v\n", offset)
		fmt.Printf("Vector1: %+v, endPos1: %+v\nVector2: %+v, endPos2: %+v\nVector3: %+v, endPos3: %+v\n", vector1, endPos1, vector2, endPos2, vector3, endPos3)
	}

	if pi.getPos(endPos1) && pi.getPos(endPos2) && pi.getPos(endPos3) {

		return true
	}

	return false
}
