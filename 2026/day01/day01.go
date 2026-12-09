package day01

import (
	"bufio"
	"fmt"
	"io"
	"slices"

	"github.com/klaus112/advent_of_code/aoc"
	parser "github.com/klaus112/advent_of_code/parse"
)

var Solution = aoc.Solution{Year: 2026, Day: 1, Part1: part1, Part2: part2}

func part1(file io.Reader) (string, error) {
	ids := parse(file)
	idCounts := getIdCounts(ids)
	slices.SortFunc(idCounts, idSortFunc)
	slices.Reverse(idCounts)

	res := idCounts[0].id * idCounts[1].id * idCounts[2].id

	return fmt.Sprintf("%d", res), nil
}

func part2(file io.Reader) (string, error) {
	ids := parse(file)
	idCounts := getIdCounts(ids)
	slices.SortFunc(idCounts, idSortFunc)

	res := idCounts[0].id * idCounts[1].id * idCounts[2].id

	return fmt.Sprintf("%d", res), nil
}

func parse(r io.Reader) []int {
	scanner := bufio.NewScanner(r)

	res := make([]int, 0)
	for scanner.Scan() {
		res = append(res, parser.MustParseInt(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		panic(fmt.Errorf("scanning file: %w", err))
	}

	return res
}

func idSortFunc(a, b idCount) int {
	return a.count - b.count
}

type idCount struct {
	id    int
	count int
}

func getIdCounts(ids []int) []idCount {
	idsToCount := make(map[int]int, len(ids))

	for _, id := range ids {
		idsToCount[id]++
	}

	res := make([]idCount, 0, len(idsToCount))
	for k, v := range idsToCount {
		res = append(res, idCount{id: k, count: v})
	}

	return res
}
