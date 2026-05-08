package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	// 1. Root Case: If node has no parent, it's the root of the tree
	if node.Parent == nil {
		root = rplc
	} else if node == node.Parent.Left {
		// 2. Left Child Case: Update parent's left pointer
		node.Parent.Left = rplc
	} else {
		// 3. Right Child Case: Update parent's right pointer
		node.Parent.Right = rplc
	}
	// 4. Update the replacement's parent pointer
	if rplc != nil {
		rplc.Parent = node.Parent
	}
	return root
}
