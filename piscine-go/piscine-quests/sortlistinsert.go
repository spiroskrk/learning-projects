package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	if l == nil {
		newNode := &NodeI{
			Next: nil,
			Data: data_ref,
		}
		l = newNode
	}
	currentNode := l
	prevNode := (*NodeI)(nil)
	for currentNode != nil {
		if currentNode.Data >= data_ref {
			newNode := &NodeI{
				Next: nil,
				Data: data_ref,
			}
			if prevNode == nil {
				newNode.Next = currentNode
				return newNode
			} else {
				prevNode.Next = newNode
				newNode.Next = currentNode
				return l
			}
		}
		prevNode = currentNode
		currentNode = currentNode.Next
	}
	if currentNode == nil {
		newNode := &NodeI{
			Next: nil,
			Data: data_ref,
		}
		prevNode.Next = newNode
	}
	return l
}
