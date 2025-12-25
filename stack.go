package main

import (
	"fmt"
)

type Stack struct {
	data []string
}

func NewStack() *Stack {
	return &Stack{data: make([]string, 0)}
}

func NewStackWithCapacity(capacity int) *Stack {
	return &Stack{data: make([]string, 0, capacity)}
}

func (s *Stack) Push(value string) {
	s.data = append(s.data, value)
}

func (s *Stack) Pop() (string, error) {
	if s.Empty() {
		return "", fmt.Errorf("Stack is empty")
	}
	
	index := len(s.data) - 1
	value := s.data[index]
	s.data = s.data[:index]
	return value, nil
}

func (s *Stack) Top() (string, error) {
	if s.Empty() {
		return "", fmt.Errorf("Stack is empty")
	}
	
	return s.data[len(s.data)-1], nil
}

func (s *Stack) Size() int {
	return len(s.data)
}

func (s *Stack) Empty() bool {
	return len(s.data) == 0
}

func (s *Stack) Clear() {
	s.data = make([]string, 0)
}

func (s *Stack) Print() {
	fmt.Print("Stack (top to bottom): [")
	for i := len(s.data) - 1; i >= 0; i-- {
		fmt.Print(s.data[i])
		if i > 0 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}
