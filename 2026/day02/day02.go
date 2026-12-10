package day02

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/klaus112/advent_of_code/aoc"
)

var Solution = aoc.Solution{Year: 2026, Day: 2, Part1: part1, Part2: part2}

func part1(r io.Reader) (string, error) {
	waypoints, err := parse(r)
	if err != nil {
		return "", err
	}

	return fmt.Sprint(totalDistance(waypoints)), nil
}

func part2(r io.Reader) (string, error) {
	waypoints, err := parse(r)
	if err != nil {
		return "", err
	}

	slices.SortFunc(waypoints, highestPositionSort)

	return fmt.Sprint(totalDistance(waypoints)), nil
}

// highestPositionSort sorts the waypoint by it's highest position. Special case for 'r' which is always the highest position.
// Because the robot starts there.
func highestPositionSort(a, b waypoint) int {
	// special cases for r because it is our starting value
	if a.name == 'r' {
		return -1
	}
	if b.name == 'r' {
		return 1
	}

	// otherwise the highest remaining position needs to come first.
	return b.position - a.position
}

// parse the file content into a slice of waypoints.
func parse(r io.Reader) ([]waypoint, error) {
	in, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("not able to read from r: %w", err)
	}
	content := strings.TrimSpace(string(in))

	res := make([]waypoint, 0, len(content))
	for i, r := range content {
		parsed, ok := possibleWaypoints[r]
		if !ok {
			return nil, fmt.Errorf("invalid rune %v at position %d found in input", r, i)
		}
		res = append(res, parsed)
	}

	return res, nil
}

// waypoint our robot has to move between.
type waypoint struct {
	// name of the waypoint.
	name rune
	// position of the waypoint in the pattern
	position int
}

var possibleWaypoints = map[rune]waypoint{
	'r': {name: 'r', position: 0},
	'o': {name: 'o', position: 1},
	'y': {name: 'y', position: 2},
	'g': {name: 'g', position: 3},
	'b': {name: 'b', position: 4},
	'v': {name: 'v', position: 5},
}

// totalDistance of the waypoints in the current order.
func totalDistance(waypoints []waypoint) int {
	current := waypoint{name: 'r', position: 0}
	var res int
	for _, next := range waypoints {
		distance := current.distanceTo(next)
		res += distance
		current = next
	}

	return res
}

func (w waypoint) distanceTo(next waypoint) int {
	if next.position > w.position {
		// next is above w, no rollover necessary
		return next.position - w.position
	} else if next.position < w.position {
		// next is below w, a rollover will happen

		// How far to end of list?
		positionUntilRollOver := len(possibleWaypoints) - w.position
		// now just add position of next to rollover

		return positionUntilRollOver + next.position
	} else {
		return len(possibleWaypoints)
	}
}
