package parser

import (
	"fmt"
	"strconv"
)

func MustParseInt(s string) int {
	res, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		panic(fmt.Errorf("'%s' can't be parsed to integer: %w", s, err))
	}

	return int(res)
}
