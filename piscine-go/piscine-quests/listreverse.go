package piscine

func ListReverse(l *List) {
	currentNode := l.Head
	var prevNode *NodeL = nil
	for currentNode != nil {
		// Temp to save nextNode pointer and not lose the list
		tempNext := currentNode.Next
		// Change the Next pointer to point backwards
		// if Head -> prevNode should point to nil. It will be the new tail
		currentNode.Next = prevNode
		// prevNode should now show currentNode, as for the next
		// iteration it will become its prevNode
		prevNode = currentNode
		// Change currentNode to go through the next Node in the
		// upcoming iteration step. This is the STEP
		currentNode = tempNext
	}
	// Update the list manager to the new boundaries
	l.Tail = l.Head
	l.Head = prevNode
}
