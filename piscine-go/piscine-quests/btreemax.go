package piscine

func BTreeMax(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	currentNode := root
	if currentNode.Right == nil {
		return currentNode
	}
	return BTreeMax(currentNode.Right)
}

// Solving using FOR
//
// if root == nil{
// 	return nil
// }
// currentNode := root
// for currentNode.right != nil {
// 	currentNode = currentNode.Right
// }
// return currentNode
//
