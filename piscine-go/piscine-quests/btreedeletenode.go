package piscine

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if node == nil {
		return root
	}
	if node.Left == nil {
		// Case 1: No left child (or no children at all)
		root = BTreeTransplant(root, node, node.Right)
	} else if node.Right == nil {
		// Case 2: No right child
		root = BTreeTransplant(root, node, node.Left)
	} else {
		// Case 3: Two children
		// 1. Find the successor (the smallest value in the right subtree)
		successor := BTreeMin(node.Right)
		// 2. If the successor isn't the direct child, we must handle its subtree first
		if successor.Parent != node {
			root = BTreeTransplant(root, successor, successor.Right)
			successor.Right = node.Right
			successor.Right.Parent = successor
		}
		// 3. Finally, transplant the successor into the node's position
		root = BTreeTransplant(root, node, successor)
		successor.Left = node.Left
		successor.Left.Parent = successor
	}
	return root
}

// Helper to find the smallest node (needed for Case 3)
// func BTreeMin(root *TreeNode) *TreeNode {
// 	curr := root
// 	for curr.Left != nil {
// 		curr = curr.Left
// 	}
// 	return curr
// }
