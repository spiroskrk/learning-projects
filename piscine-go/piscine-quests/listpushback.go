package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	newNode := &NodeL{Data: data} // 1. Create new node. Insert new node pointer to newNode var
	if l.Head == nil {            // 2. Handle if empty list
		l.Head = newNode
		l.Tail = newNode
		return
	} else {
		l.Tail.Next = newNode // 3. Handle non-empty Link the old tail to the new node
		l.Tail = newNode      // Update the tail marker to the new node
	}
}
