package piscine

func BTreeLevelCount(root *TreeNode) int {
	// 1. Base Case: If the node is nil, it contributes 0 to the depth.
	if root == nil {
		return 0
	}
	// 2. Recursive Step: Get the depth of the left and right subtrees.
	leftDepth := BTreeLevelCount(root.Left)
	rightDepth := BTreeLevelCount(root.Right)
	// 3. The "Plus One" Logic:
	// Take the larger side and add 1 (for the current level).
	if leftDepth > rightDepth {
		return 1 + leftDepth
	} else {
		return 1 + rightDepth
	}
}
