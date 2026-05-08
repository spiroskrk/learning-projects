package piscine

func ListSize(l *List) int {
	listSize := 0
	currentNode := l.Head
	for currentNode != nil {
		listSize++
		currentNode = currentNode.Next
	}
	return listSize
}
