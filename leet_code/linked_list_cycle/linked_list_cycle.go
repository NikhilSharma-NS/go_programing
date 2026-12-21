package linked_list_cycle

type ListNode struct {
	Val  int
	Next *ListNode
}

func Hascycle(head *ListNode) bool {

	slow := head
	fast := head

	for fast != nil && fast.Next != nil {

		slow = slow.Next      // move 1 step
		fast = fast.Next.Next // move 2 step

		if slow == fast {
			return true
		}
	}
	return false

}

func Hascycle_map(head *ListNode) bool {

	seen := make(map[*ListNode]int)

	temp := head

	for temp != nil {
		if seen[temp] == 1 {
			return true
		}
		seen[temp] = 1
		temp = temp.Next
	}
	return false
}
