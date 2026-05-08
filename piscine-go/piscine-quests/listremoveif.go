package piscine

func ListRemoveIf(l *List, data_ref interface{}) {
	// 1. Clean the Head: Remove matching nodes from the very start 👤
	// We use a loop because there might be multiple matches in a row.
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}
	// 2. Start walking through the rest of the list 👣
	// Since we handled the Head, prevNode will never be nil if we find a match.
	currentNode := l.Head
	var prevNode *NodeL = nil
	for currentNode != nil {
		if currentNode.Data == data_ref {
			// "Stitch" the list to skip the current node 🧶
			prevNode.Next = currentNode.Next
			// If the node we just removed was the Tail, update the Tail 🏁
			if currentNode == l.Tail {
				l.Tail = prevNode
			}
		} else {
			// Only move prevNode forward if we AREN'T deleting
			prevNode = currentNode
		}
		// Always move currentNode forward to keep checking
		currentNode = currentNode.Next
	}
	// Special case: If the list became empty, ensure Tail is also nil
	if l.Head == nil {
		l.Tail = nil
	}
}
