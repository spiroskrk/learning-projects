package piscine

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	if n2 == nil {
		if n1 == nil {
			return nil
		} else {
			return n1
		}
	}
	if n1 == nil {
		return n2
	}
	currentNode := n1
	for currentNode != nil {
		if currentNode.Next == nil {
			currentNode.Next = n2
			break
		}
		currentNode = currentNode.Next
	}
	ListSort(n1)
	return n1
}
