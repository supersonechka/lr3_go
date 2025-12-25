package main

import (
	"fmt"
)

type SLLNode struct {
	data string
	next *SLLNode
}

type SinglyLinkedList struct {
	head *SLLNode
	tail *SLLNode
	size int
}

func NewSinglyLinkedList() *SinglyLinkedList {
	return &SinglyLinkedList{head: nil, tail: nil, size: 0}
}

func (s *SinglyLinkedList) PushFront(value string) {
	newNode := &SLLNode{data: value}
	if s.Empty() {
		s.head = newNode
		s.tail = newNode
	} else {
		newNode.next = s.head
		s.head = newNode
	}
	s.size++
}

func (s *SinglyLinkedList) PushBack(value string) {
	newNode := &SLLNode{data: value}
	if s.Empty() {
		s.head = newNode
		s.tail = newNode
	} else {
		s.tail.next = newNode
		s.tail = newNode
	}
	s.size++
}

func (s *SinglyLinkedList) InsertAfter(node *SLLNode, value string) {
	if node == nil {
		return
	}

	newNode := &SLLNode{data: value}
	newNode.next = node.next
	node.next = newNode

	if node == s.tail {
		s.tail = newNode
	}
	s.size++
}

func (s *SinglyLinkedList) InsertBefore(node *SLLNode, value string) {
	if node == nil {
		return
	}

	if node == s.head {
		s.PushFront(value)
		return
	}

	current := s.head
	for current != nil && current.next != node {
		current = current.next
	}

	if current != nil {
		newNode := &SLLNode{data: value}
		newNode.next = node
		current.next = newNode
		s.size++
	}
}

func (s *SinglyLinkedList) PopFront() (string, error) {
	if s.Empty() {
		return "", fmt.Errorf("List is empty")
	}

	value := s.head.data
	s.head = s.head.next
	s.size--
	if s.Empty() {
		s.tail = nil
	}
	return value, nil
}

func (s *SinglyLinkedList) PopBack() (string, error) {
	if s.Empty() {
		return "", fmt.Errorf("List is empty")
	}

	if s.head == s.tail {
		value := s.head.data
		s.head = nil
		s.tail = nil
		s.size = 0
		return value, nil
	}

	current := s.head
	for current.next != s.tail {
		current = current.next
	}

	value := s.tail.data
	current.next = nil
	s.tail = current
	s.size--
	return value, nil
}

func (s *SinglyLinkedList) Remove(node *SLLNode) {
	if node == nil || s.Empty() {
		return
	}

	if node == s.head {
		s.PopFront()
		return
	}

	current := s.head
	for current != nil && current.next != node {
		current = current.next
	}

	if current != nil {
		current.next = node.next
		if node == s.tail {
			s.tail = current
		}
		s.size--
	}
}

func (s *SinglyLinkedList) RemoveByValue(value string) {
	node := s.Find(value)
	if node != nil {
		s.Remove(node)
	}
}

func (s *SinglyLinkedList) Find(value string) *SLLNode {
	current := s.head
	for current != nil {
		if current.data == value {
			return current
		}
		current = current.next
	}
	return nil
}

func (s *SinglyLinkedList) Contains(value string) bool {
	return s.Find(value) != nil
}

func (s *SinglyLinkedList) Front() (string, error) {
	if s.Empty() {
		return "", fmt.Errorf("List is empty")
	}
	return s.head.data, nil
}

func (s *SinglyLinkedList) Back() (string, error) {
	if s.Empty() {
		return "", fmt.Errorf("List is empty")
	}
	return s.tail.data, nil
}

func (s *SinglyLinkedList) Size() int {
	return s.size
}

func (s *SinglyLinkedList) Empty() bool {
	return s.size == 0
}

func (s *SinglyLinkedList) Clear() {
	for !s.Empty() {
		s.PopFront()
	}
}

func (s *SinglyLinkedList) Print() {
	fmt.Print("Singly Linked List: ")
	current := s.head
	for current != nil {
		fmt.Print(current.data)
		if current.next != nil {
			fmt.Print(" -> ")
		}
		current = current.next
	}
	fmt.Println(" -> NULL")
}

func (s *SinglyLinkedList) PrintReverse() {
	fmt.Print("Singly Linked List (reverse): ")
	temp := NewArray()
	current := s.head
	for current != nil {
		temp.PushBack(current.data)
		current = current.next
	}

	for i := temp.Length() - 1; i >= 0; i-- {
		val, _ := temp.Get(i)
		fmt.Print(val)
		if i > 0 {
			fmt.Print(" <- ")
		}
	}
	fmt.Println(" <- NULL")
}
