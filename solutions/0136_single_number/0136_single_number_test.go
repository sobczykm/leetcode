package sn

import (
	"reflect"
	"testing"
)

type TestCase struct {
	input    []int
	expected int
}

func TestSingleNumber(t *testing.T) {
	testCases := []TestCase{
		{input: []int{2, 2, 1}, expected: 1},
		{input: []int{4, 1, 2, 1, 2}, expected: 4},
		{input: []int{1}, expected: 1},
	}

	for i, tc := range testCases {
		t.Logf("TestCase %v %v", i, tc.input)
		res := singleNumber(tc.input)
		if !reflect.DeepEqual(res, tc.expected) {
			t.Errorf("Test case %v, %v, expected %v, got %v", i, tc.input, tc.expected, res)
		}
	}
}
