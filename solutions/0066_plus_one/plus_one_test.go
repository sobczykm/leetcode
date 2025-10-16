package plus_one

import (
	"reflect"
	"testing"
)

func TestPlusOne(t *testing.T) {
	// 3D map: testNum -> {"input":[], "expected":[]}
	testCases := map[int]map[string][]int{
		1: {"input": {1, 2, 3}, "expected": {1, 2, 4}},
		2: {"input": {4, 3, 2, 1}, "expected": {4, 3, 2, 2}},
		3: {"input": {9}, "expected": {1, 0}},
	}

	for testNum, data := range testCases {
		input := data["input"]
		expected := data["expected"]

		result := plusOne(input)

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("Test %d FAILED: input %v, expected %v, got %v", testNum, input, expected, result)
		} else {
			t.Logf("Test %d PASS: input %v -> output %v", testNum, input, result)
		}
	}
}
