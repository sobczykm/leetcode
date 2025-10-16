package mtsl

import (
	"testing"
)

type TestCase struct {
	list1 []int
	list2 []int
}

func sliceToList(nums []int) *ListNode {
	dummy := &ListNode{}
	current := dummy
	for _, val := range nums {
		current.Next = &ListNode{Val: val}
		current = current.Next
	}
	return dummy.Next
}

func listToSlice(head *ListNode) []int {
	var vals []int
	for head != nil {
		vals = append(vals, head.Val)
		head = head.Next
	}
	return vals
}

func TestMergeTwoLists(t *testing.T) {
	testCases := []TestCase{
		{[]int{1, 2, 4}, []int{1, 3, 4}},
		{[]int{}, []int{}},
		{[]int{}, []int{0}},
	}

	for i, tc := range testCases {
		l1 := sliceToList(tc.list1)
		l2 := sliceToList(tc.list2)
		merged := mergeTwoLists(l1, l2)
		t.Logf("Test case %d: %v + %v -> %v", i+1, tc.list1, tc.list2, listToSlice(merged))
	}
}
