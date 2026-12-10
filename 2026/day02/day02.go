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
	content, err := parse(r)
	if err != nil {
		return "", err
	}

	waypointNameToVal := make(map[rune]waypoint, len(waypoints))
	for _, w := range waypoints {
		waypointNameToVal[w.name] = w
	}

	current := waypoint{name: 'r', position: 0}
	var res int
	for i, r := range content {
		next, ok := waypointNameToVal[r]
		if !ok {
			return "", fmt.Errorf("invalid rune %v at position %d found in input", r, i)
		}
		distance := current.DistanceTo(next)
		res += distance
		current = next
	}

	return fmt.Sprint(res), nil
}

func part2(r io.Reader) (string, error) {
	content, err := parse(r)
	if err != nil {
		return "", err
	}

	waypointNameToVal := make(map[rune]waypoint, len(waypoints))
	for _, w := range waypoints {
		waypointNameToVal[w.name] = w
	}

	waypoints := make([]waypoint, 0, len(content))
	for i, r := range content {
		parsed, ok := waypointNameToVal[r]
		if !ok {
			return "", fmt.Errorf("invalid rune %v at position %d found in input", r, i)
		}
		waypoints = append(waypoints, parsed)
	}

	slices.SortFunc(waypoints, highestPositionSort)

	current := waypoint{name: 'r', position: 0}
	var res int
	for _, next := range waypoints {
		distance := current.DistanceTo(next)
		res += distance
		current = next
	}

	return fmt.Sprint(res), nil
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

func parse(r io.Reader) (string, error) {
	in, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("not able to read from r: %w", err)
	}
	content := strings.TrimSpace(string(in))

	return content, nil
}

// waypoint our robot has to move between.
type waypoint struct {
	// name of the waypoint like r, o, y g, b, v.
	name rune
	// position of the waypoint in the pattern
	position int
}

var waypoints = []waypoint{
	{name: 'r', position: 0},
	{name: 'o', position: 1},
	{name: 'y', position: 2},
	{name: 'g', position: 3},
	{name: 'b', position: 4},
	{name: 'v', position: 5},
}

func (w waypoint) DistanceTo(next waypoint) int {
	if next.position > w.position {
		// next is above w, no rollover necessary
		return next.position - w.position
	} else if next.position < w.position {
		// next is below w, a rollover will happen

		// How far to end of list?
		positionUntilRollOver := len(waypoints) - w.position
		// now just add position of next to rollover

		return positionUntilRollOver + next.position
	} else {
		return len(waypoints)
	}
}
