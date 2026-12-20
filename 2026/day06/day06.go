package day06

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/klaus112/advent_of_code/aoc"
)

var Solution = aoc.Solution{Year: 2026, Day: 5, Part1: part1, Part2: part2}

func part1(r io.Reader) (string, error) {
	conMap, err := parse(r)
	if err != nil {
		return "", err
	}
	fmt.Print(conMap)

	return "", nil
}

func part2(r io.Reader) (string, error) {
	return "", nil
}

// connectionMap contains a map of key(id) and it's connections to other lights.
type connectionMap map[int][]int

func parse(r io.Reader) (connectionMap, error) {
	res := make(connectionMap)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		beforeStr, afterStr, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("invalid line: %s", line)
		}
		key, err := strconv.Atoi(beforeStr)
		if err != nil {
			return nil, fmt.Errorf("invalid left side id (%s): %w", beforeStr, err)
		}
		for _, valStr := range strings.Split(afterStr, ",") {
			val, err := strconv.Atoi(valStr)
			if err != nil {
				return nil, fmt.Errorf("invalid right side id (%s): %w", valStr, err)
			}
			res[key] = append(res[key], val)
		}
	}

	return res, scanner.Err()
}
