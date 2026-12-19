package day05

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type operation struct {
	symbol string
}

var (
	appendOp   = operation{symbol: ""}
	multiplyOp = operation{symbol: "*"}
	divideOp   = operation{symbol: "/"}
	replaceOp  = operation{symbol: "->"}
	shiftOctOp = operation{symbol: "oct"}
	cutLsbOp   = operation{symbol: "bksp"}
)

var opWithSingleValueToFunc = map[operation]func(val int) convertFn{
	multiplyOp: multiplyFn,
	divideOp:   divideFn,
}

var opWithNoValueToFunc = map[operation]convertFn{
	shiftOctOp: shiftOctFn,
	cutLsbOp:   cutLsbFn,
}

// appendFn returns a function which appends val to in.
func appendFn(val int) convertFn {
	return func(in int) int {
		// cant return an error, we are controlling the input
		res, _ := strconv.Atoi(fmt.Sprintf("%d%d", in, val))

		return res
	}
}

func multiplyFn(val int) convertFn {
	return func(in int) int {
		return in * val
	}
}

func divideFn(val int) convertFn {
	return func(in int) int {
		return in / val
	}
}

func replaceFn(old, new int) convertFn {
	return func(in int) int {
		oldStr := fmt.Sprint(old)
		newStr := fmt.Sprint(new)
		replaceStr := fmt.Sprint(in)

		res, _ := strconv.Atoi(strings.ReplaceAll(replaceStr, oldStr, newStr))

		return res
	}
}

func shiftOctFn(in int) int {
	digits := make([]int, 0)
	for {
		quotient := in / 8
		remainder := in % 8
		digits = append(digits, remainder)
		in = quotient
		if in == 0 {
			break
		}
	}

	var octNum strings.Builder

	slices.Reverse(digits)
	for _, digit := range digits {
		fmt.Fprint(&octNum, digit)
	}

	res, _ := strconv.Atoi(octNum.String())

	return res
}

func cutLsbFn(in int) int {
	if 9 >= in {
		return 0
	}

	inStr := fmt.Sprint(in)
	inStr = inStr[0 : len(inStr)-1]

	res, _ := strconv.Atoi(inStr)

	return res
}
