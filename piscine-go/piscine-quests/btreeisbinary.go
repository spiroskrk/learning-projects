package piscine

func BTreeIsBinary(root *TreeNode) bool {
	var lastData string
	return inorderCheck(root, &lastData)
}

func inorderCheck(node *TreeNode, lastData *string) bool {
	if node == nil {
		return true
	}
	// 1. Check the Left subtree
	if !inorderCheck(node.Left, lastData) {
		return false
	}
	// 2. Check current node: it must be greater than the last one we saw
	// (Note: we skip the check for the very first node encountered)
	if *lastData != "" && node.Data <= *lastData {
		return false
	}

	// Update the "last seen" value to the current node's data
	*lastData = node.Data
	// 3. Check the Right subtree
	return inorderCheck(node.Right, lastData)
}
