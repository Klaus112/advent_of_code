package day04

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/klaus112/advent_of_code/aoc"
)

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

/*
rgbrgbrgbr -> rgb
?rv -> vr
o??v???y -> ovyvo
??bg?v?? -> bvbg
??b????? -> b
*/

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

		return "?"
	}

	// minRuneCount is the minimum required runes to be a possible match for the barcode.
	// No need to match below because it is impossible.
	minRuneCount := len(distinctRunes)
	for rc := minRuneCount; rc <= len(bc); rc++ {
		paddedBarcode := bc.padToSearchLength(rc)

		// need to add all poosible combinations of the distinctRunes in all possible patterns.
		if match, found := paddedBarcode.hasMatchWithLength(distinctRunes, rc); found {
			return match
		}

	}

	// could not find a solution
	return ""
}

func (bc barcode) padToSearchLength(length int) barcode {
	if len(bc)%length == 0 {
		return bc
	}

	paddedBarcode := make(barcode, len(bc))
	copy(paddedBarcode, bc)
	for len(paddedBarcode)%length != 0 {
		paddedBarcode = append(paddedBarcode, wildcard)
	}

	return paddedBarcode
}

func (bc barcode) hasMatchWithLength(distinctRunes map[rune]bool, length int) (string, bool) {
	dr := slices.Collect(maps.Keys(distinctRunes))

	var matcher *regexp.Regexp

	for combination := range GenerateCombinations(string(dr), length) {
		var builder strings.Builder
		builder.WriteString("^(")
		for _, r := range combination {
			builder.WriteRune('[')
			builder.WriteRune(r)
			builder.WriteString("?]")
		}
		builder.WriteString(")+$")
		matcher = regexp.MustCompile(builder.String())
		if matcher.MatchString(string(bc)) {
			return combination, true
		}
	}

	return "", false
}
