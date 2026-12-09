package aoc

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type TestCase struct {
	Name  string
	Input string
	Part  PartFunc
	Want  string
}

// RunTests for each of the supplied cases, in a separate subtest.
func RunTests(t *testing.T, cases []TestCase) {
	t.Helper()

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			got, err := c.Part(strings.NewReader(c.Input))
			assert.NoError(t, err)
			assert.Equal(t, c.Want, got)
		})
	}
}
