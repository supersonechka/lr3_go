package main

import (
	"fmt"
)

type DLLNode struct {
	data string
	prev *DLLNode
	next *DLLNode
}

type DoublyLinkedList struct {
	head *DLLNode
	tail *DLLNode
	size int
}

func NewDoublyLinkedList() *DoublyLinkedList {
	return &DoublyLinkedList{head: nil, tail: nil, size: 0}
}

func (d *DoublyLinkedList) PushFront(value string) {
	newNode := &DLLNode{data: value}
	if d.Empty() {
		d.head = newNode
		d.tail = newNode
	} else {
		newNode.next = d.head
		d.head.prev = newNode
		d.head = newNode
	}
	d.size++
}

func (d *DoublyLinkedList) PushBack(value string) {
	newNode := &DLLNode{data: value}
	if d.Empty() {
		d.head = newNode
		d.tail = newNode
	} else {
		newNode.prev = d.tail
		d.tail.next = newNode
		d.tail = newNode
	}
	d.size++
}

func (d *DoublyLinkedList) InsertAfter(node *DLLNode, value string) {
	if node == nil {
		return
	}

	newNode := &DLLNode{data: value}
	newNode.prev = node
	newNode.next = node.next

	if node.next != nil {
		node.next.prev = newNode
	}
	node.next = newNode

	if node == d.tail {
		d.tail = newNode
	}
	d.size++
}

func (d *DoublyLinkedList) InsertBefore(node *DLLNode, value string) {
	if node == nil {
		return
	}

	newNode := &DLLNode{data: value}
	newNode.next = node
	newNode.prev = node.prev

	if node.prev != nil {
		node.prev.next = newNode
	}
	node.prev = newNode

	if node == d.head {
		d.head = newNode
	}
	d.size++
}

func (d *DoublyLinkedList) PopFront() (string, error) {
	if d.Empty() {
		return "", fmt.Errorf("List is empty")
	}

	value := d.head.data
	d.head = d.head.next
	if d.head != nil {
		d.head.prev = nil
	} else {
		d.tail = nil
	}
	d.size--
	return value, nil
}

func (d *DoublyLinkedList) PopBack() (string, error) {
	if d.Empty() {
		return "", fmt.Errorf("List is empty")
	}

	value := d.tail.data
	d.tail = d.tail.prev
	if d.tail != nil {
		d.tail.next = nil
	} else {
		d.head = nil
	}
	d.size--
	return value, nil
}

func (d *DoublyLinkedList) Remove(node *DLLNode) {
	if node == nil || d.Empty() {
		return
	}

	if node == d.head {
		d.PopFront()
	} else if node == d.tail {
		d.PopBack()
	} else {
		node.prev.next = node.next
		node.next.prev = node.prev
		d.size--
	}
}

func (d *DoublyLinkedList) RemoveByValue(value string) {
	node := d.Find(value)
	if node != nil {
		d.Remove(node)
	}
}

func (d *DoublyLinkedList) Find(value string) *DLLNode {
	return d.FindFromStart(value)
}

func (d *DoublyLinkedList) FindFromStart(value string) *DLLNode {
	current := d.head
	for current != nil {
		if current.data == value {
			return current
		}
		current = current.next
	}
	return nil
}

func (d *DoublyLinkedList) FindFromEnd(value string) *DLLNode {
	current := d.tail
	for current != nil {
		if current.data == value {
			return current
		}
		current = current.prev
	}
	return nil
}

func (d *DoublyLinkedList) Contains(value string) bool {
	return d.Find(value) != nil
}

func (d *DoublyLinkedList) Front() (string, error) {
	if d.Empty() {
		return "", fmt.Errorf("List is empty")
	}
	return d.head.data, nil
}

func (d *DoublyLinkedList) Back() (string, error) {
	if d.Empty() {
		return "", fmt.Errorf("List is empty")
	}
	return d.tail.data, nil
}

func (d *DoublyLinkedList) Size() int {
	return d.size
}

func (d *DoublyLinkedList) Empty() bool {
	return d.size == 0
}

func (d *DoublyLinkedList) Clear() {
	for !d.Empty() {
		d.PopFront()
	}
}

func (d *DoublyLinkedList) Print() {
	fmt.Print("Doubly Linked List: ")
	current := d.head
	for current != nil {
		fmt.Print(current.data)
		if current.next != nil {
			fmt.Print(" <-> ")
		}
		current = current.next
	}
	fmt.Println(" -> NULL")
}

func (d *DoublyLinkedList) PrintReverse() {
	fmt.Print("Doubly Linked List (reverse): ")
	current := d.tail
	for current != nil {
		fmt.Print(current.data)
		if current.prev != nil {
			fmt.Print(" <-> ")
		}
		current = current.prev
	}
	fmt.Println(" -> NULL")
}
