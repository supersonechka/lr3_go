package main

import (
	"fmt"
)

type BSTNode struct {
	data  string
	left  *BSTNode
	right *BSTNode
}

type BinarySearchTree struct {
	root *BSTNode
	size int
}

func NewBinarySearchTree() *BinarySearchTree {
	return &BinarySearchTree{root: nil, size: 0}
}

func (b *BinarySearchTree) insert(node *BSTNode, value string) *BSTNode {
	if node == nil {
		b.size++
		return &BSTNode{data: value}
	}

	if value < node.data {
		node.left = b.insert(node.left, value)
	} else if value > node.data {
		node.right = b.insert(node.right, value)
	}
	return node
}

func (b *BinarySearchTree) remove(node *BSTNode, value string) *BSTNode {
	if node == nil {
		return nil
	}

	if value < node.data {
		node.left = b.remove(node.left, value)
	} else if value > node.data {
		node.right = b.remove(node.right, value)
	} else {
		if node.left == nil {
			b.size--
			return node.right
		} else if node.right == nil {
			b.size--
			return node.left
		} else {
			minNode := b.findMin(node.right)
			node.data = minNode.data
			node.right = b.remove(node.right, minNode.data)
		}
	}
	return node
}

func (b *BinarySearchTree) findMin(node *BSTNode) *BSTNode {
	for node.left != nil {
		node = node.left
	}
	return node
}

func (b *BinarySearchTree) contains(node *BSTNode, value string) bool {
	if node == nil {
		return false
	}

	if value == node.data {
		return true
	} else if value < node.data {
		return b.contains(node.left, value)
	} else {
		return b.contains(node.right, value)
	}
}

func (b *BinarySearchTree) clear(node *BSTNode) {
	if node != nil {
		b.clear(node.left)
		b.clear(node.right)
	}
}

func (b *BinarySearchTree) inOrderTraversal(node *BSTNode, result *Array) {
	if node != nil {
		b.inOrderTraversal(node.left, result)
		result.PushBack(node.data)
		b.inOrderTraversal(node.right, result)
	}
}

func (b *BinarySearchTree) preOrderTraversal(node *BSTNode, result *Array) {
	if node != nil {
		result.PushBack(node.data)
		b.preOrderTraversal(node.left, result)
		b.preOrderTraversal(node.right, result)
	}
}

func (b *BinarySearchTree) postOrderTraversal(node *BSTNode, result *Array) {
	if node != nil {
		b.postOrderTraversal(node.left, result)
		b.postOrderTraversal(node.right, result)
		result.PushBack(node.data)
	}
}

func (b *BinarySearchTree) Insert(value string) {
	b.root = b.insert(b.root, value)
}

func (b *BinarySearchTree) Remove(value string) {
	b.root = b.remove(b.root, value)
}

func (b *BinarySearchTree) Contains(value string) bool {
	return b.contains(b.root, value)
}

func (b *BinarySearchTree) Size() int {
	return b.size
}

func (b *BinarySearchTree) Empty() bool {
	return b.size == 0
}

func (b *BinarySearchTree) Clear() {
	b.clear(b.root)
	b.root = nil
	b.size = 0
}

func (b *BinarySearchTree) InOrderTraversal() *Array {
	result := NewArray()
	b.inOrderTraversal(b.root, result)
	return result
}

func (b *BinarySearchTree) PreOrderTraversal() *Array {
	result := NewArray()
	b.preOrderTraversal(b.root, result)
	return result
}

func (b *BinarySearchTree) PostOrderTraversal() *Array {
	result := NewArray()
	b.postOrderTraversal(b.root, result)
	return result
}

func (b *BinarySearchTree) Print() {
	fmt.Println("Binary Search Tree:")
	b.printTree(b.root, 0)
}

func (b *BinarySearchTree) printTree(node *BSTNode, space int) {
	const count = 5
	if node == nil {
		return
	}

	space += count
	b.printTree(node.right, space)

	fmt.Println()
	for i := count; i < space; i++ {
		fmt.Print(" ")
	}
	fmt.Println(node.data)

	b.printTree(node.left, space)
}
