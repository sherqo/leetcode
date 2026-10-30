/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func removeElements(head *ListNode, val int) *ListNode {
	// in a linkedlist x, y, z; to remove y, you need to make x.next = y.next; that's it
	// but what about removing x? well, you have a variable called head, let head = x.next
	// so to make it easier, you can create a new head and make the linkedlist as head,x,y,z
	// and apply the same algorithm on everything

	dummy := &ListNode{Val: 0, Next: head}
	prev := dummy

	for prev.Next != nil {
		if prev.Next.Val == val {
			prev.Next = prev.Next.Next
		} else {
			prev = prev.Next
		}
	}

	return dummy.Next
}
