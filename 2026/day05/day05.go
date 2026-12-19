package day05

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/klaus112/advent_of_code/aoc"
)

var Solution = aoc.Solution{Year: 2026, Day: 5, Part1: part1, Part2: part2}

func part1(r io.Reader) (string, error) {
	const maxButtonPresses = 3

	return run(r, func(instructions []instruction) <-chan int {
		return generateInstructionResults(instructions, maxButtonPresses)
	})
}

func part2(r io.Reader) (string, error) {
	const resultLimit = 9999

	return run(r, func(instructions []instruction) <-chan int {
		return generateInstructionsWithResultLimt(instructions, resultLimit)
	})
}

// run the parser with the supplied generateFn, returning the computed result.
func run(r io.Reader, generateFn func(instructions []instruction) <-chan int) (string, error) {
	instructions, err := parse(r)
	if err != nil {
		return "", err
	}

	uniqueResults := make(map[int]struct{})
	for res := range generateFn(instructions) {
		uniqueResults[res] = struct{}{}
	}

	var res int
	for _, k := range slices.Sorted(maps.Keys(uniqueResults)) {
		res += k
	}

	return fmt.Sprint(res), nil
}

// instruction for our microwave input, some operations won't contain a value.
type instruction struct {
	raw string
	op  convertFn
}

// parseInstruction based on the bracket input e.g.: '[*9]'
func parseInstruction(in string) (instruction, error) {
	// cut the brackets
	str := strings.Trim(in, "[]")

	for _, op := range supportedOperations {
		if arg, ok := op.match(str); ok {
			convertFn, err := op.build(arg)
			if err != nil {
				return instruction{}, err
			}

			return instruction{
				raw: in,
				op:  convertFn,
			}, nil
		}
	}

	return instruction{}, fmt.Errorf("unknown instruction: %s", in)
}

func parse(r io.Reader) ([]instruction, error) {
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}

	rawInstructions := strings.Split(strings.Trim(string(content), " "), " ")

	res := make([]instruction, 0, len(rawInstructions))
	for _, rawInstruction := range rawInstructions {
		op, err := parseInstruction(rawInstruction)
		if err != nil {
			return nil, err
		}

		res = append(res, op)
	}

	return res, nil
}

// generateInstructionResults return the results of all possible ways to combine and compute the availableInstructions.
func generateInstructionResults(availableInstructions []instruction, buttonPresses int) <-chan int {
	c := make(chan int)

	// Starting a separate goroutine that will create all the combinations,
	// feeding them to the channel c
	go func(c chan int) {
		defer close(c) // Once the iteration function is finished, we close the channel

		addInstructionRecursive(c, 0, availableInstructions, buttonPresses) // We start by feeding it a 0 result.
	}(c)

	return c // Return the channel to the calling function
}

func generateInstructionsWithResultLimt(availableInstructions []instruction, resultLimt int) <-chan int {
	c := make(chan int)

	// Starting a separate goroutine that will create all the combinations,
	// feeding them to the channel c
	go func(c chan int) {
		defer close(c) // Once the iteration function is finished, we close the channel

		addInstructionWithMaxResult(c, 0, availableInstructions, resultLimt) // We start by feeding it a 0 result.
	}(c)

	return c // Return the channel to the calling function
}

// addInstructionRecursive adds an instruction to the result to create a new result.
// This new result is passed on to the channel.
func addInstructionRecursive(c chan<- int, result int, availableInstructions []instruction, length int) {
	// An empty alphabet can't have any patterns.
	if len(availableInstructions) == 0 {
		return
	}

	c <- result

	// Check if we reached the length limit
	// If so, we have reached the end of the recursion.
	if length <= 0 {
		return
	}

	for _, ins := range availableInstructions {
		addInstructionRecursive(c, ins.op(result), availableInstructions, length-1)
	}
}

func addInstructionWithMaxResult(c chan<- int, result int, availableInstructions []instruction, resultLimit int) {
	// An empty alphabet can't have any patterns.
	if len(availableInstructions) == 0 {
		return
	}

	stack := newStack()
	stack.Push(result)

	var val int
	for stack.Len() > 0 {
		// pop the next value from the stack
		val = stack.Pop()
		c <- val
		for _, ins := range availableInstructions {
			newVal := ins.op(val)

			// push the newVal on our stack if it doesn't exceed the defined limit.
			if newVal <= resultLimit {
				stack.Push(newVal)
			}
		}

	}
}

func newStack() stack {
	return stack{
		visited: make(map[int]struct{}),
		data:    make([]int, 0),
	}
}

// stack is a lifo stack only allowing to push values which where never added to it before.
type stack struct {
	visited map[int]struct{}
	data    []int
}

func (s *stack) Push(x int) {
	if _, ok := s.visited[x]; !ok {
		s.data = append(s.data, x)
		s.visited[x] = struct{}{}
	}

}

// Pop the last added value from the stack. Return -1 if no value is left
func (s *stack) Pop() int {
	if len(s.data) == 0 {
		return -1
	}
	item := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]

	return item
}

func (s *stack) Len() int {
	return len(s.data)
}
