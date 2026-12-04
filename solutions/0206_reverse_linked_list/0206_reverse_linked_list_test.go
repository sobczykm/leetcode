package rll

import (
	"reflect"
	"testing"
)

type TestCase struct {
	head     *ListNode
	expected []int
}

func TestReverseLinkedList(t *testing.T) {
	testCases := []TestCase{
		{
			head: &ListNode{
				Val: 1,
				Next: &ListNode{
					Val: 2,
					Next: &ListNode{
						Val: 3,
					},
				},
			},
			expected: []int{3, 2, 1},
		},
	}

	for _, tc := range testCases {
		got := reverseList(tc.head)

		gotValues := []int{}

		for got != nil {
			gotValues = append(gotValues, got.Val)
			got = got.Next
		}

		if !reflect.DeepEqual(gotValues, tc.expected) {
			t.Errorf("expected %v, got %v", tc.expected, gotValues)
		}
	}
}
