package rti

import (
	"testing"
)

func TestRomanToInt(t *testing.T) {
	testCases := map[string]int{
		"III":     3,
		"LVIII":   58,
		"MCMXCIV": 1994,
	}

	for roman, integer := range testCases {
		res := romanToInt(roman)

		if res != integer {
			t.Error("For roman ", roman, "expected ", integer, "but got ", res)
		} else {
			t.Logf("PASS: %s -> %d", roman, res)
		}
	}

}
