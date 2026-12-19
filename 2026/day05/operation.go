package day05

import (
	"fmt"
	"strconv"
	"strings"
)

type (
	// convertFn converts an input by applying a mathematical function.
	convertFn func(in int) int
	// matchFn returns true if the input matches the function and an additional argument
	matchFn func(in string) (arg string, ok bool)
	// buildFn returns a convert function with the arg for an operation.
	// Returns an error if the arg is an invalid input.
	buildFn func(arg string) (convertFn, error)
)

// operationDefintion contains a matcher and a builder function to get a convertFn
type operationDefinition struct {
	match matchFn
	build buildFn
}

var supportedOperations = []operationDefinition{
	{match: prefix("/"), build: intArg(divide)},
	{match: prefix("*"), build: intArg(multiply)},
	{match: prefix("oct"), build: noArg(shiftToOctal)},
	{match: prefix("bksp"), build: noArg(backspace)},
	{match: contains("->"), build: buildReplace},
	// needs to always be last, it matches everything
	{match: prefix(""), build: intArg(appendFn)},
}

//--------------------------------------------------------------------------------
// matcher functions

func prefix(pre string) matchFn {
	return func(in string) (arg string, ok bool) {
		return strings.CutPrefix(in, pre)
	}
}

// contains returns a matcher function matching the substring.
func contains(substring string) matchFn {
	return func(in string) (arg string, ok bool) {
		return in, strings.Contains(in, substring)
	}
}

//--------------------------------------------------------------------------------
// build functions

// appendFn returns a function which appends val to in.
func appendFn(val int) convertFn {
	return func(in int) int {
		// cant return an error, we are controlling the input
		res, _ := strconv.Atoi(fmt.Sprintf("%d%d", in, val))

		return res
	}
}

func multiply(val int) convertFn {
	return func(in int) int {
		return in * val
	}
}

func divide(val int) convertFn {
	return func(in int) int {
		return in / val
	}
}

func buildReplace(arg string) (convertFn, error) {
	oldStr, newStr, ok := strings.Cut(arg, "->")
	if !ok {
		return nil, fmt.Errorf("invalid replace: %s", arg)
	}
	old, err := strconv.Atoi(oldStr)
	if err != nil {
		return nil, fmt.Errorf("invalid replace %s: %w", arg, err)
	}
	new, err := strconv.Atoi(newStr)
	if err != nil {
		return nil, fmt.Errorf("invalid replace %s: %w", arg, err)
	}

	return replaceDigits(old, new), nil
}

func replaceDigits(old, new int) convertFn {
	return func(in int) int {
		oldStr := fmt.Sprint(old)
		newStr := fmt.Sprint(new)
		replaceStr := fmt.Sprint(in)

		res, _ := strconv.Atoi(strings.ReplaceAll(replaceStr, oldStr, newStr))

		return res
	}
}

// shiftToOctal shifts the input to the equivalent octal number and returns it.
func shiftToOctal(in int) int {
	base8Num := strconv.FormatInt(int64(in), 8)
	res, _ := strconv.Atoi(base8Num)

	return res
}

// backspace deletes the least significant number.
func backspace(in int) int {
	return in / 10
}

//--------------------------------------------------------------------------------
// helpers

// intArg takes a builder function for an integer input and covnerts it to the standard buildFn.
func intArg(fn func(int) convertFn) buildFn {
	return func(arg string) (convertFn, error) {
		v, err := strconv.Atoi(arg)
		if err != nil {
			return nil, fmt.Errorf("invalid argument %s: %w", arg, err)
		}

		return fn(v), nil
	}
}

// noArg takes any standard convertFn and wraps it into a no args buildFn.
func noArg(fn convertFn) buildFn {
	return func(arg string) (convertFn, error) {
		if arg != "" {
			return nil, fmt.Errorf("unexpected argument %q", arg)
		}

		return fn, nil
	}
}
