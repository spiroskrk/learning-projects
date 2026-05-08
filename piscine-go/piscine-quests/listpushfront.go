package piscine

func ListPushFront(l *List, data interface{}) {
	newNode := &NodeL{Data: data} // 1. Create new node. Insert new node pointer to newNode var
	if l.Head == nil {            // 2. Handle if empty list
		l.Head = newNode
		l.Tail = newNode
		return
	} else {
		newNode.Next = l.Head
		l.Head = newNode
	}
}
