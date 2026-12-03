package vp

import (
	"fmt"
	"reflect"
	"testing"
)

type TestCase struct {
	input  string
	output bool
}

func TestValidParenthese(t *testing.T) {
	testCases := []TestCase{
		{input: "()", output: true},
		{input: "()[]{}", output: true},
		{input: "(]", output: false},
		{input: "([])", output: true},
		{input: "([)]", output: false},
	}

	for i, tc := range testCases {
		fmt.Printf("TEST CASE %v\n", tc.input)
		res := isValid(tc.input)

		if !reflect.DeepEqual(res, tc.output) {
			t.Errorf("For test case %d, %v expected %v but got %v", i, tc.input, tc.output, res)
		}
	}
}
