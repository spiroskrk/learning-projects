package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data}
	}
	if data < root.Data {
		if root.Left == nil {
			newNode := &TreeNode{Parent: root, Data: data}
			root.Left = newNode
		} else {
			BTreeInsertData(root.Left, data)
		}
	} else {
		if root.Right == nil {
			newNode := &TreeNode{Parent: root, Data: data}
			root.Right = newNode
		} else {
			BTreeInsertData(root.Right, data)
		}
	}
	return root
}
