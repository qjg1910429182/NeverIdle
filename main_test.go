package main

import (
	"math"
	"testing"
)

func TestValidate(t *testing.T) {
	for _, c := range []struct {
		cpu               float64
		mem               int
		periodic, net, ok bool
	}{
		{0.15, 3, false, false, true}, {0, 1, false, false, true}, {0.1, 0, false, false, true},
		{0, 0, false, false, false}, {-1, 3, false, false, false}, {0.6, 3, false, false, false},
		{0.15, -1, false, false, false}, {0.15, 4, false, false, false},
		{0.15, 3, true, false, false}, {0.15, 3, false, true, false},
		{math.NaN(), 3, false, false, false}, {math.Inf(1), 3, false, false, false},
	} {
		if (validate(c.cpu, c.mem, c.periodic, c.net) == nil) != c.ok {
			t.Fatalf("unexpected result: %+v", c)
		}
	}
}
