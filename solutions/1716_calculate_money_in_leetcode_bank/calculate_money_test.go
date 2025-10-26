package cmlb

import (
	"reflect"
	"testing"
)

type totalMoneyTestCase struct {
	input    int
	expected int
}

func TestTotalMoney(t *testing.T) {
	testCases := []totalMoneyTestCase{
		{input: 4, expected: 10},
		{input: 10, expected: 37},
		{input: 20, expected: 96},
	}

	for _, tc := range testCases {
		result := totalMoney(tc.input)

		if !reflect.DeepEqual(result, tc.expected) {
			t.Errorf("Expected %v, got %v", tc.expected, result)
		} else {
			t.Logf("Test PASS: input %v -> output %v", tc.input, tc.expected)
		}
	}
}
