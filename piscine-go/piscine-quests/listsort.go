package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil {
		return nil
	}
	hasSwapped := true
	for hasSwapped == true {
		hasSwapped = false
		currentNode := l.Next
		prevNode := l
		for currentNode != nil {
			if currentNode.Data < prevNode.Data {
				prevNode.Data, currentNode.Data = currentNode.Data, prevNode.Data
				hasSwapped = true
			}
			currentNode = currentNode.Next
			prevNode = prevNode.Next
		}
	}
	return l
}
