package lcp

import (
	"reflect"
	"testing"
)

type longestCommonPrefixCase struct {
	input    []string
	expected string
}

func TestTotalMoney(t *testing.T) {
	testCases := []longestCommonPrefixCase{
		{input: []string{"flower", "flow", "flight"}, expected: "fl"},
		{input: []string{"dog", "racecar", "car"}, expected: ""},
	}

	for _, tc := range testCases {
		result := longestCommonPrefix(tc.input)

		if !reflect.DeepEqual(result, tc.expected) {
			t.Errorf("Expected %v, got %v", tc.expected, result)
		} else {
			t.Logf("Test PASS: input %v -> output %v", tc.input, tc.expected)
		}
	}
}
