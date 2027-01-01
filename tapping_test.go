package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShiftTwice(t *testing.T) {
	long := strings.Repeat("S", tapTicks+1)
	pause := strings.Repeat(".", tapTicks+1)
	// Each letter is a tick: S Shift is down, . it isn't, x another key is, X both are.
	for name, test := range map[string]struct {
		ticks string
		want  int
	}{
		"two quick taps":              {"..SS..SS.", 1},
		"one":                         {"SS......", 0},
		"three are one pair":          {"SS..SS..SS.", 1},
		"four are two":                {"SS..SS..SS..SS.", 2},
		"the first held":              {long + "..SS.", 0},
		"the second held":             {"SS.." + long + ".", 0},
		"too long between":            {"SS" + pause + "SS.", 0},
		"then a pair after all":       {"SS" + pause + "SS..SS.", 1},
		"another key between":         {"SS..xSS.", 0},
		"two capitals":                {"SXS..SXS.", 0},
		"a capital, and then one tap": {"SXS..SS.", 0},
		"a capital, and then two":     {"SXS..SS..SS.", 1},
	} {
		t.Run(name, func(t *testing.T) {
			var taps shiftTaps
			opened := 0
			for _, tick := range test.ticks {
				if taps.update(tick == 'S' || tick == 'X', tick == 'x' || tick == 'X') {
					opened++
				}
			}
			assert.Equal(t, test.want, opened)
		})
	}
}
