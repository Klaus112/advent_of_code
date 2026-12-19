package day05

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_shiftOctFn(t *testing.T) {
	tests := []struct {
		in   int
		want int
	}{
		{in: 33, want: 41},
		{in: 125, want: 175},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			got := shiftToOctal(tt.in)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_cutLsbFn(t *testing.T) {
	tests := []struct {
		in   int
		want int
	}{
		{in: 9, want: 0},
		{in: 12, want: 1},
		{in: 122, want: 12},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.in), func(t *testing.T) {
			got := backspace(tt.in)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_replaceFn(t *testing.T) {
	tests := []struct {
		old  int
		new  int
		in   int
		want int
	}{
		{old: 5, new: 8, in: 528, want: 828},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d:%d->%d", tt.in, tt.old, tt.new), func(t *testing.T) {
			got := replaceDigits(tt.old, tt.new)(tt.in)
			assert.Equal(t, tt.want, got)
		})
	}
}
