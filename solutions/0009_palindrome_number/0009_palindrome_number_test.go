package pn

import (
	"reflect"
	"testing"
)

type palindromeNumberTestCase struct {
	input    int
	expected bool
}

func TestIsPalindrome(t *testing.T) {
	testCases := map[int]palindromeNumberTestCase{
		1: {input: 121, expected: true},
		2: {input: -121, expected: false},
		3: {input: 10, expected: false},
	}

	for _, tc := range testCases {
		result := isPalindrome(tc.input)

		if !reflect.DeepEqual(result, tc.expected) {
			t.Log(tc)
			t.Errorf("Expected %v got %v", tc.expected, result)
		}
	}

}
