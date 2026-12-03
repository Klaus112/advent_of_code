package day01

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"slices"

	parser "github.com/klaus112/advent_of_code/parse"
)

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

func Part1(ctx context.Context, file io.Reader) error {
	ids := parse(file)
	idCounts := getIdCounts(ids)
	slices.SortFunc(idCounts, func(a idCount, b idCount) int {
		return a.count - b.count
	})
	slices.Reverse(idCounts)

	res := idCounts[0].id * idCounts[1].id * idCounts[2].id

	fmt.Printf("Res is: %d\n", res)

	return nil
}

type idCount struct {
	id    int
	count int
}

func getIdCounts(ids []int) []idCount {
	idsToCount := make(map[int]int, len(ids))

	for _, id := range ids {
		if _, ok := idsToCount[id]; ok {
			idsToCount[id]++
		} else {
			idsToCount[id] = 1
		}
	}

	res := make([]idCount, 0, len(idsToCount))
	for k, v := range idsToCount {
		res = append(res, idCount{id: k, count: v})
	}

	return res
}
