package main

import (
	"fmt"
)

type Queue struct {
	data []string
}

func NewQueue() *Queue {
	return &Queue{data: make([]string, 0)}
}

func NewQueueWithCapacity(capacity int) *Queue {
	return &Queue{data: make([]string, 0, capacity)}
}

func (q *Queue) Push(value string) {
	q.data = append(q.data, value)
}

func (q *Queue) Pop() (string, error) {
	if q.Empty() {
		return "", fmt.Errorf("Queue is empty")
	}
	
	value := q.data[0]
	q.data = q.data[1:]
	return value, nil
}

func (q *Queue) Front() (string, error) {
	if q.Empty() {
		return "", fmt.Errorf("Queue is empty")
	}
	
	return q.data[0], nil
}

func (q *Queue) Back() (string, error) {
	if q.Empty() {
		return "", fmt.Errorf("Queue is empty")
	}
	
	return q.data[len(q.data)-1], nil
}

func (q *Queue) Size() int {
	return len(q.data)
}

func (q *Queue) Empty() bool {
	return len(q.data) == 0
}

func (q *Queue) Clear() {
	q.data = make([]string, 0)
}

func (q *Queue) Print() {
	fmt.Print("Queue (front to back): [")
	for i, v := range q.data {
		fmt.Print(v)
		if i < len(q.data)-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}
