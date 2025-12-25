package main

import (
	"fmt"
	"hash/fnv"
)

type HashNode struct {
	key   string
	value interface{}
	next  *HashNode
}

type HashTable struct {
	table    []*HashNode
	size     int
	capacity int
}

func NewHashTable() *HashTable {
	initialCapacity := 16
	return &HashTable{
		table:    make([]*HashNode, initialCapacity),
		size:     0,
		capacity: initialCapacity,
	}
}

func NewHashTableWithCapacity(initialCapacity int) *HashTable {
	return &HashTable{
		table:    make([]*HashNode, initialCapacity),
		size:     0,
		capacity: initialCapacity,
	}
}

func (h *HashTable) hash(key string) uint32 {
	hasher := fnv.New32a()
	hasher.Write([]byte(key))
	return hasher.Sum32() % uint32(h.capacity)
}

func (h *HashTable) rehash() {
	newCapacity := h.capacity * 2
	newTable := make([]*HashNode, newCapacity)

	for i := 0; i < h.capacity; i++ {
		current := h.table[i]
		for current != nil {
			next := current.next
			newIndex := h.hash(current.key) % uint32(newCapacity)

			current.next = newTable[newIndex]
			newTable[newIndex] = current

			current = next
		}
	}

	h.table = newTable
	h.capacity = newCapacity
}

func (h *HashTable) Insert(key string, value interface{}) {
	if float64(h.size) >= float64(h.capacity)*0.75 {
		h.rehash()
	}

	index := h.hash(key) % uint32(h.capacity)
	current := h.table[index]

	for current != nil {
		if current.key == key {
			current.value = value
			return
		}
		current = current.next
	}

	newNode := &HashNode{key: key, value: value}
	newNode.next = h.table[index]
	h.table[index] = newNode
	h.size++
}

func (h *HashTable) Contains(key string) bool {
	index := h.hash(key) % uint32(h.capacity)
	current := h.table[index]

	for current != nil {
		if current.key == key {
			return true
		}
		current = current.next
	}
	return false
}

func (h *HashTable) Get(key string) (interface{}, error) {
	index := h.hash(key) % uint32(h.capacity)
	current := h.table[index]

	for current != nil {
		if current.key == key {
			return current.value, nil
		}
		current = current.next
	}
	return nil, fmt.Errorf("Key not found")
}

func (h *HashTable) GetString(key string) (string, error) {
	value, err := h.Get(key)
	if err != nil {
		return "", err
	}
	if str, ok := value.(string); ok {
		return str, nil
	}
	return "", fmt.Errorf("Value is not a string")
}

func (h *HashTable) Remove(key string) {
	index := h.hash(key) % uint32(h.capacity)
	current := h.table[index]
	var prev *HashNode

	for current != nil {
		if current.key == key {
			if prev == nil {
				h.table[index] = current.next
			} else {
				prev.next = current.next
			}
			h.size--
			return
		}
		prev = current
		current = current.next
	}
}

func (h *HashTable) Size() int {
	return h.size
}

func (h *HashTable) Empty() bool {
	return h.size == 0
}

func (h *HashTable) Clear() {
	h.table = make([]*HashNode, h.capacity)
	h.size = 0
}

func (h *HashTable) Keys() []string {
	keys := make([]string, 0, h.size)
	for i := 0; i < h.capacity; i++ {
		current := h.table[i]
		for current != nil {
			keys = append(keys, current.key)
			current = current.next
		}
	}
	return keys
}
