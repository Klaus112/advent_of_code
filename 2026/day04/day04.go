package day04

import (
	"bufio"
	"fmt"
	"io"

	"github.com/klaus112/advent_of_code/aoc"
)

/*
Matching topics to research: https://en.wikipedia.org/wiki/Modular_arithmetic
and specifically congruence where 'a = b (mod m)'.
Sorting into modulus buckets with length of the required search string is just the easiest and fastest way to do this.
*/

var Solution = aoc.Solution{Year: 2026, Day: 4, Part1: part1, Part2: part2}

func part1(r io.Reader) (string, error) {
	barcodes, err := parse(r)
	if err != nil {
		return "", err
	}

	var res int
	for _, bc := range barcodes {
		res += len(bc.shortestInstruction())
	}

	return fmt.Sprint(res), nil
}

func part2(r io.Reader) (string, error) {
	bc, err := parsePartTwo(r)
	if err != nil {
		return "", err
	}

	res := len(bc.shortestInstruction())

	return fmt.Sprint(res), nil
}

func parse(r io.Reader) ([]barcode, error) {
	res := make([]barcode, 0)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		res = append(res, []rune(scanner.Text()))
	}

	return res, scanner.Err()
}

func parsePartTwo(r io.Reader) (barcode, error) {
	res := make(barcode, 0)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		res = append(res, []rune(scanner.Text())...)
	}

	return res, scanner.Err()
}

type barcode []rune

const wildcard rune = '?'

func (bc barcode) shortestInstruction() string {
	distinctRunes := make(map[rune]bool)
	for _, r := range bc {
		if r != wildcard {
			distinctRunes[r] = true
		}
	}

	if len(distinctRunes) == 0 {
		// anything with a length of one matches.

		return string(wildcard)
	}

	// minRuneCount is the minimum required runes to be a possible match for the barcode.
	minRuneCount := len(distinctRunes)

	for length := minRuneCount; length <= len(bc); length++ {
		// positionBuckets saves the rune at each modulus position,
		// if a position with the same modulus does not match, it can not be a valid series of that modulus length.
		positionBuckets := make(map[int]rune, length)

		isMatch := true
		for i, r := range bc {
			if r == wildcard {
				continue // can be anything, so we can skip it
			}

			savedRune, ok := positionBuckets[i%length]
			if !ok {
				// first time save the current rune
				positionBuckets[i%length] = r
			} else if savedRune != r {
				isMatch = false

				break // not possible with current modulus
			}
		}

		if isMatch {
			// reached the end and every bucket matched -> this is our final string
			result := make([]rune, length)
			for i := range result {
				if savedRune, ok := positionBuckets[i]; ok {
					result[i] = savedRune
				} else {
					result[i] = wildcard
				}
			}

			return string(result)
		}
	}

	// could not find a solution
	return ""
}
