package cyclelist

type ListNode struct {
	Val  int
	Next *ListNode
}

func hasCycleOpt(head *ListNode) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if fast == slow {
			return true
		}
	}
	return false
}
func hasCycle(head *ListNode) bool {
	if head == nil {
		return false
	}
	if head.Next == nil {
		return false
	}
	var slow, fast *ListNode = head, head.Next.Next
	for fast != slow && fast != nil && slow != nil {
		slow = slow.Next
		fast = fast.Next
		if fast != nil {
			fast = fast.Next
		}
	}
	if fast == slow {
		return true
	}
	return false
}
