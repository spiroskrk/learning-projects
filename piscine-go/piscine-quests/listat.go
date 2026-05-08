package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	count := 0
	currentNode := l
	if pos < 0 {
		return nil
	}
	if currentNode == nil && pos > 0 {
		return nil
	}
	for currentNode != nil {
		if count == pos {
			return currentNode
		}
		currentNode = currentNode.Next
		count++
	}
	return nil
}
