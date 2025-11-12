package sip

import (
	"fmt"
	"reflect"
	"testing"
)

type inputData struct {
	nums   []int
	target int
}
type searchInsertPositionTestCase struct {
	input    inputData
	expected int
}

func TestSearchInsertPosition(t *testing.T) {
	testCases := []searchInsertPositionTestCase{
		{
			input:    inputData{nums: []int{1, 3, 5, 6}, target: 5},
			expected: 2,
		},
		{
			input:    inputData{nums: []int{1, 3, 5, 6}, target: 2},
			expected: 1,
		},
		{
			input:    inputData{nums: []int{1, 3, 5, 6}, target: 7},
			expected: 4,
		},
	}

	for _, tc := range testCases {
		fmt.Println(tc)
		result := searchInsertPosition(tc.input.nums, tc.input.target)

		if !reflect.DeepEqual(result, tc.expected) {
			t.Errorf("Expected %v, got %v", tc.expected, result)
		}
		t.Logf("Test PASS: result %v, expected %v", result, tc.expected)
	}
}
