package main

import (
	"fmt"
	"strings"
)

type Array struct {
	data []string
}

func NewArray() *Array {
	return &Array{data: make([]string, 0)}
}

func NewArrayWithCapacity(capacity int) *Array {
	return &Array{data: make([]string, 0, capacity)}
}

func (a *Array) PushBack(value string) {
	a.data = append(a.data, value)
}

func (a *Array) Insert(index int, value string) error {
	if index < 0 || index > len(a.data) {
		return fmt.Errorf("Index out of range")
	}
	
	if index == len(a.data) {
		a.data = append(a.data, value)
	} else {
		a.data = append(a.data[:index+1], a.data[index:]...)
		a.data[index] = value
	}
	return nil
}

func (a *Array) Remove(index int) error {
	if index < 0 || index >= len(a.data) {
		return fmt.Errorf("Index out of range")
	}
	
	a.data = append(a.data[:index], a.data[index+1:]...)
	return nil
}

func (a *Array) Set(index int, value string) error {
	if index < 0 || index >= len(a.data) {
		return fmt.Errorf("Index out of range")
	}
	
	a.data[index] = value
	return nil
}

func (a *Array) Get(index int) (string, error) {
	if index < 0 || index >= len(a.data) {
		return "", fmt.Errorf("Index out of range")
	}
	
	return a.data[index], nil
}

func (a *Array) Length() int {
	return len(a.data)
}

func (a *Array) Empty() bool {
	return len(a.data) == 0
}

func (a *Array) Clear() {
	a.data = make([]string, 0)
}

func (a *Array) Print() {
	fmt.Print("Array: [")
	for i, v := range a.data {
		fmt.Print(v)
		if i < len(a.data)-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}

func (a *Array) String() string {
	var sb strings.Builder
	sb.WriteString("[")
	for i, v := range a.data {
		sb.WriteString(v)
		if i < len(a.data)-1 {
			sb.WriteString(", ")
		}
	}
	sb.WriteString("]")
	return sb.String()
}
