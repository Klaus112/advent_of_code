package day04

import (
	"testing"

	"github.com/klaus112/advent_of_code/aoc"
	"github.com/stretchr/testify/assert"
)

func TestSolution(t *testing.T) {
	aoc.RunTests(t, []aoc.TestCase{
		{Name: "part1/example", Input: `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`, Part: part1, Want: "16"},
		{Name: "part2/example", Input: `rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r`, Part: part2, Want: "16"},
	})
}

func Test_barcode_shortestInstructionCount(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		want string
	}{
		{
			name: "rgbrgbrgbr",
			want: "rgb",
		},
		{
			name: "?rv",
			want: "vr",
		},
		{
			name: "o??v???y",
			want: "o?yv?",
		},
		{
			name: "??bg?v??",
			want: "?vbg",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bc := make(barcode, 0, len(tt.name))
			for _, r := range tt.name {
				bc = append(bc, r)
			}

			got := bc.shortestInstruction()
			assert.Equal(t, tt.want, got)
		})
	}
}
