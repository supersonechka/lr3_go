package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Вспомогательная функция для захвата вывода
func captureOutput(f func()) string {
	var buf bytes.Buffer
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old
	buf.ReadFrom(r)
	return buf.String()
}

// ==================== TESTS FOR ARRAY ====================

func TestArray_BasicOperations(t *testing.T) {
	arr := NewArrayWithCapacity(5)
	if arr.Length() != 0 {
		t.Errorf("Expected length 0, got %d", arr.Length())
	}

	arr.PushBack("first")
	arr.PushBack("second")
	if arr.Length() != 2 {
		t.Errorf("Expected length 2, got %d", arr.Length())
	}

	val, err := arr.Get(0)
	if err != nil || val != "first" {
		t.Errorf("Expected 'first', got %v, error: %v", val, err)
	}

	val, err = arr.Get(1)
	if err != nil || val != "second" {
		t.Errorf("Expected 'second', got %v, error: %v", val, err)
	}
}

func TestArray_AddAtIndex(t *testing.T) {
	arr := NewArrayWithCapacity(3)
	arr.PushBack("A")
	arr.PushBack("C")

	err := arr.Insert(1, "B")
	if err != nil {
		t.Errorf("Insert failed: %v", err)
	}

	if arr.Length() != 3 {
		t.Errorf("Expected length 3, got %d", arr.Length())
	}

	val, _ := arr.Get(0)
	if val != "A" {
		t.Errorf("Expected 'A', got %s", val)
	}

	val, _ = arr.Get(1)
	if val != "B" {
		t.Errorf("Expected 'B', got %s", val)
	}

	val, _ = arr.Get(2)
	if val != "C" {
		t.Errorf("Expected 'C', got %s", val)
	}
}

func TestArray_RemoveAtIndex(t *testing.T) {
	arr := NewArrayWithCapacity(3)
	arr.PushBack("A")
	arr.PushBack("B")
	arr.PushBack("C")

	err := arr.Remove(1)
	if err != nil {
		t.Errorf("Remove failed: %v", err)
	}

	if arr.Length() != 2 {
		t.Errorf("Expected length 2, got %d", arr.Length())
	}

	val, _ := arr.Get(0)
	if val != "A" {
		t.Errorf("Expected 'A', got %s", val)
	}

	val, _ = arr.Get(1)
	if val != "C" {
		t.Errorf("Expected 'C', got %s", val)
	}

	err = arr.Remove(0)
	if err != nil {
		t.Errorf("Remove failed: %v", err)
	}
	if arr.Length() != 1 {
		t.Errorf("Expected length 1, got %d", arr.Length())
	}

	err = arr.Remove(0)
	if err != nil {
		t.Errorf("Remove failed: %v", err)
	}
	if arr.Length() != 0 {
		t.Errorf("Expected length 0, got %d", arr.Length())
	}
}

func TestArray_GetSetElement(t *testing.T) {
	arr := NewArrayWithCapacity(3)
	arr.PushBack("apple")
	arr.PushBack("banana")

	val, err := arr.Get(0)
	if err != nil || val != "apple" {
		t.Errorf("Expected 'apple', got %v, error: %v", val, err)
	}

	err = arr.Set(0, "orange")
	if err != nil {
		t.Errorf("Set failed: %v", err)
	}

	val, err = arr.Get(0)
	if err != nil || val != "orange" {
		t.Errorf("Expected 'orange', got %v, error: %v", val, err)
	}

	val, err = arr.Get(1)
	if err != nil || val != "banana" {
		t.Errorf("Expected 'banana', got %v, error: %v", val, err)
	}
}

func TestArray_OutOfBoundsExceptions(t *testing.T) {
	arr := NewArrayWithCapacity(2)

	_, err := arr.Get(0)
	if err == nil {
		t.Error("Expected error for Get out of bounds")
	}

	err = arr.Set(0, "test")
	if err == nil {
		t.Error("Expected error for Set out of bounds")
	}

	err = arr.Remove(0)
	if err == nil {
		t.Error("Expected error for Remove out of bounds")
	}

	err = arr.Insert(1, "test")
	if err == nil {
		t.Error("Expected error for Insert out of bounds")
	}

	arr.PushBack("A")
	_, err = arr.Get(0)
	if err != nil {
		t.Errorf("Unexpected error for valid Get: %v", err)
	}

	_, err = arr.Get(1)
	if err == nil {
		t.Error("Expected error for Get out of bounds")
	}

	err = arr.Insert(2, "test")
	if err == nil {
		t.Error("Expected error for Insert out of bounds")
	}
}

func TestArray_Print(t *testing.T) {
	arr := NewArrayWithCapacity(2)
	arr.PushBack("one")
	arr.PushBack("two")

	output := captureOutput(func() {
		arr.Print()
	})

	if !strings.Contains(output, "Array: [") {
		t.Errorf("Expected output to contain 'Array: [', got: %s", output)
	}
	if !strings.Contains(output, "one, two") {
		t.Errorf("Expected output to contain 'one, two', got: %s", output)
	}
}

func TestArray_Resize(t *testing.T) {
	arr := NewArrayWithCapacity(2)
	arr.PushBack("1")
	arr.PushBack("2")
	arr.PushBack("3")

	if arr.Length() != 3 {
		t.Errorf("Expected length 3, got %d", arr.Length())
	}

	val, err := arr.Get(2)
	if err != nil || val != "3" {
		t.Errorf("Expected '3', got %v, error: %v", val, err)
	}
}

func TestArray_StringMethod(t *testing.T) {
	arr := NewArray()
	arr.PushBack("apple")
	arr.PushBack("banana")

	str := arr.String()
	expected := "[apple, banana]"
	if str != expected {
		t.Errorf("String() = %s, want %s", str, expected)
	}
}

func TestArray_ClearAndEmpty(t *testing.T) {
	arr := NewArray()
	arr.PushBack("test1")
	arr.PushBack("test2")

	if arr.Empty() {
		t.Error("Array should not be empty")
	}

	arr.Clear()

	if !arr.Empty() {
		t.Error("Array should be empty after Clear")
	}
	if arr.Length() != 0 {
		t.Errorf("Expected length 0 after Clear, got %d", arr.Length())
	}
}

// ==================== TESTS FOR SINGLY LINKED LIST ====================

func TestSinglyLinkedList_BasicOperations(t *testing.T) {
	list := NewSinglyLinkedList()

	// Test Empty and Size
	if !list.Empty() {
		t.Error("New list should be empty")
	}
	if list.Size() != 0 {
		t.Errorf("Expected size 0, got %d", list.Size())
	}

	// Test PushFront
	list.PushFront("first")
	if list.Size() != 1 {
		t.Errorf("Expected size 1 after PushFront, got %d", list.Size())
	}

	val, err := list.Front()
	if err != nil || val != "first" {
		t.Errorf("Expected 'first', got %v, error: %v", val, err)
	}

	// Test PushBack
	list.PushBack("second")
	if list.Size() != 2 {
		t.Errorf("Expected size 2 after PushBack, got %d", list.Size())
	}

	val, err = list.Back()
	if err != nil || val != "second" {
		t.Errorf("Expected 'second' at back, got %v", val)
	}
}

func TestSinglyLinkedList_FindAndContains(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	// Test Find
	node := list.Find("B")
	if node == nil {
		t.Error("Find should find node B")
	}
	if node.data != "B" {
		t.Errorf("Expected node data 'B', got %s", node.data)
	}

	// Test Find non-existent
	node = list.Find("X")
	if node != nil {
		t.Error("Find should return nil for non-existent value")
	}

	// Test Contains
	if !list.Contains("A") {
		t.Error("Contains should find A")
	}
	if list.Contains("X") {
		t.Error("Contains should not find X")
	}
}

func TestSinglyLinkedList_InsertAfter(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("C")

	nodeA := list.Find("A")
	if nodeA == nil {
		t.Fatal("Node A not found")
	}

	// Insert after A
	list.InsertAfter(nodeA, "B")

	if list.Size() != 3 {
		t.Errorf("Expected size 3 after InsertAfter, got %d", list.Size())
	}

	if !list.Contains("B") {
		t.Error("List should contain B after InsertAfter")
	}

	// Check order
	val, _ := list.Front()
	if val != "A" {
		t.Errorf("Expected front A, got %s", val)
	}

	// Find B
	nodeB := list.Find("B")
	if nodeB == nil {
		t.Error("Should find B after InsertAfter")
	}

	// Check that B points to C
	if nodeB.next == nil || nodeB.next.data != "C" {
		t.Error("B should point to C")
	}
}

func TestSinglyLinkedList_InsertBefore(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("C")

	nodeC := list.Find("C")
	if nodeC == nil {
		t.Fatal("Node C not found")
	}

	// Insert before C
	list.InsertBefore(nodeC, "B")

	if list.Size() != 3 {
		t.Errorf("Expected size 3 after InsertBefore, got %d", list.Size())
	}

	if !list.Contains("B") {
		t.Error("List should contain B after InsertBefore")
	}

	// Check order
	val, _ := list.Back()
	if val != "C" {
		t.Errorf("Expected back C, got %s", val)
	}
}

func TestSinglyLinkedList_InsertBeforeHead(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("B")

	nodeB := list.Find("B")
	if nodeB == nil {
		t.Fatal("Node B not found")
	}

	// Insert before head
	list.InsertBefore(nodeB, "A")

	if list.Size() != 2 {
		t.Errorf("Expected size 2, got %d", list.Size())
	}

	val, _ := list.Front()
	if val != "A" {
		t.Errorf("Expected front A after InsertBefore head, got %s", val)
	}
}

func TestSinglyLinkedList_PopFront(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	val, err := list.PopFront()
	if err != nil {
		t.Errorf("PopFront failed: %v", err)
	}
	if val != "A" {
		t.Errorf("Expected 'A' from PopFront, got %s", val)
	}

	if list.Size() != 2 {
		t.Errorf("Expected size 2 after PopFront, got %d", list.Size())
	}

	val, _ = list.Front()
	if val != "B" {
		t.Errorf("Expected front B after PopFront, got %s", val)
	}

	// Pop all elements
	list.PopFront()
	list.PopFront()

	if !list.Empty() {
		t.Error("List should be empty after popping all elements")
	}

	// Test PopFront on empty list
	_, err = list.PopFront()
	if err == nil {
		t.Error("Expected error when PopFront on empty list")
	}
}

func TestSinglyLinkedList_PopBack(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	val, err := list.PopBack()
	if err != nil {
		t.Errorf("PopBack failed: %v", err)
	}
	if val != "C" {
		t.Errorf("Expected 'C' from PopBack, got %s", val)
	}

	if list.Size() != 2 {
		t.Errorf("Expected size 2 after PopBack, got %d", list.Size())
	}

	val, _ = list.Back()
	if val != "B" {
		t.Errorf("Expected back B after PopBack, got %s", val)
	}

	// Pop all elements
	list.PopBack()
	list.PopBack()

	if !list.Empty() {
		t.Error("List should be empty after popping all elements")
	}

	// Test PopBack on empty list
	_, err = list.PopBack()
	if err == nil {
		t.Error("Expected error when PopBack on empty list")
	}
}

func TestSinglyLinkedList_RemoveNode(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	nodeB := list.Find("B")
	if nodeB == nil {
		t.Fatal("Node B not found")
	}

	// Remove middle node
	list.Remove(nodeB)

	if list.Size() != 2 {
		t.Errorf("Expected size 2 after Remove, got %d", list.Size())
	}

	if list.Contains("B") {
		t.Error("List should not contain B after Remove")
	}

	// Check links
	val, _ := list.Front()
	if val != "A" {
		t.Errorf("Expected front A, got %s", val)
	}

	val, _ = list.Back()
	if val != "C" {
		t.Errorf("Expected back C, got %s", val)
	}
}

func TestSinglyLinkedList_RemoveHead(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")

	nodeA := list.Find("A")
	list.Remove(nodeA)

	if list.Size() != 1 {
		t.Errorf("Expected size 1 after removing head, got %d", list.Size())
	}

	val, _ := list.Front()
	if val != "B" {
		t.Errorf("Expected front B after removing head, got %s", val)
	}
}

func TestSinglyLinkedList_RemoveTail(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")

	nodeB := list.Find("B")
	list.Remove(nodeB)

	if list.Size() != 1 {
		t.Errorf("Expected size 1 after removing tail, got %d", list.Size())
	}

	val, _ := list.Back()
	if val != "A" {
		t.Errorf("Expected back A after removing tail, got %s", val)
	}
}

func TestSinglyLinkedList_RemoveByValue(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")
	list.PushBack("B") // Duplicate

	list.RemoveByValue("B")

	if list.Size() != 3 {
		t.Errorf("Expected size 3 after RemoveByValue, got %d", list.Size())
	}

	// Should remove first occurrence of B
	// Check order
	expected := []string{"A", "C", "B"}
	current := list.head
	for i, exp := range expected {
		if current == nil {
			t.Errorf("Expected node at position %d, got nil", i)
			break
		}
		if current.data != exp {
			t.Errorf("Expected %s at position %d, got %s", exp, i, current.data)
		}
		current = current.next
	}
}

func TestSinglyLinkedList_Clear(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	list.Clear()

	if !list.Empty() {
		t.Error("List should be empty after Clear")
	}
	if list.Size() != 0 {
		t.Errorf("Expected size 0 after Clear, got %d", list.Size())
	}
	if list.head != nil {
		t.Error("Head should be nil after Clear")
	}
	if list.tail != nil {
		t.Error("Tail should be nil after Clear")
	}
}

func TestSinglyLinkedList_Print(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	output := captureOutput(func() {
		list.Print()
	})

	if !strings.Contains(output, "Singly Linked List:") {
		t.Errorf("Expected 'Singly Linked List:', got: %s", output)
	}
	if !strings.Contains(output, "A -> B -> C") {
		t.Errorf("Expected 'A -> B -> C', got: %s", output)
	}
}

func TestSinglyLinkedList_PrintReverse(t *testing.T) {
	list := NewSinglyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	output := captureOutput(func() {
		list.PrintReverse()
	})

	if !strings.Contains(output, "Singly Linked List (reverse):") {
		t.Errorf("Expected 'Singly Linked List (reverse):', got: %s", output)
	}
	if !strings.Contains(output, "C <- B <- A") {
		t.Errorf("Expected 'C <- B <- A', got: %s", output)
	}
}

// ==================== TESTS FOR DOUBLY LINKED LIST ====================

func TestDoublyLinkedList_BasicOperations(t *testing.T) {
	list := NewDoublyLinkedList()

	// Test Empty and Size
	if !list.Empty() {
		t.Error("New list should be empty")
	}
	if list.Size() != 0 {
		t.Errorf("Expected size 0, got %d", list.Size())
	}

	// Test PushFront
	list.PushFront("first")
	if list.Size() != 1 {
		t.Errorf("Expected size 1 after PushFront, got %d", list.Size())
	}

	val, err := list.Front()
	if err != nil || val != "first" {
		t.Errorf("Expected 'first', got %v, error: %v", val, err)
	}

	// Test PushBack
	list.PushBack("second")
	if list.Size() != 2 {
		t.Errorf("Expected size 2 after PushBack, got %d", list.Size())
	}

	val, err = list.Back()
	if err != nil || val != "second" {
		t.Errorf("Expected 'second' at back, got %v", val)
	}
}

func TestDoublyLinkedList_FindMethods(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")
	list.PushBack("A") // Duplicate

	// Test Find (from start)
	node := list.Find("B")
	if node == nil {
		t.Error("Find should find node B")
	}
	if node.data != "B" {
		t.Errorf("Expected node data 'B', got %s", node.data)
	}

	// Test FindFromEnd (should find last occurrence)
	node = list.FindFromEnd("A")
	if node == nil {
		t.Error("FindFromEnd should find last A")
	}
	if node.data != "A" {
		t.Errorf("Expected node data 'A', got %s", node.data)
	}
	// Should be the last node
	if node.next != nil {
		t.Error("Last node should have nil next")
	}

	// Test Find non-existent
	node = list.Find("X")
	if node != nil {
		t.Error("Find should return nil for non-existent value")
	}

	// Test FindFromEnd non-existent
	node = list.FindFromEnd("X")
	if node != nil {
		t.Error("FindFromEnd should return nil for non-existent value")
	}
}

func TestDoublyLinkedList_InsertAfter(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("C")

	nodeA := list.Find("A")
	if nodeA == nil {
		t.Fatal("Node A not found")
	}

	// Insert after A
	list.InsertAfter(nodeA, "B")

	if list.Size() != 3 {
		t.Errorf("Expected size 3 after InsertAfter, got %d", list.Size())
	}

	if !list.Contains("B") {
		t.Error("List should contain B after InsertAfter")
	}

	// Check forward links
	if nodeA.next == nil || nodeA.next.data != "B" {
		t.Error("A should point to B")
	}

	nodeB := list.Find("B")
	if nodeB.prev == nil || nodeB.prev.data != "A" {
		t.Error("B should point back to A")
	}
	if nodeB.next == nil || nodeB.next.data != "C" {
		t.Error("B should point to C")
	}
}

func TestDoublyLinkedList_InsertBefore(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("C")

	nodeC := list.Find("C")
	if nodeC == nil {
		t.Fatal("Node C not found")
	}

	// Insert before C
	list.InsertBefore(nodeC, "B")

	if list.Size() != 3 {
		t.Errorf("Expected size 3 after InsertBefore, got %d", list.Size())
	}

	if !list.Contains("B") {
		t.Error("List should contain B after InsertBefore")
	}

	// Check links
	nodeB := list.Find("B")
	if nodeB.prev == nil || nodeB.prev.data != "A" {
		t.Error("B should point back to A")
	}
	if nodeB.next == nil || nodeB.next.data != "C" {
		t.Error("B should point to C")
	}
	if nodeC.prev == nil || nodeC.prev.data != "B" {
		t.Error("C should point back to B")
	}
}

func TestDoublyLinkedList_InsertBeforeHead(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("B")

	nodeB := list.Find("B")
	if nodeB == nil {
		t.Fatal("Node B not found")
	}

	// Insert before head
	list.InsertBefore(nodeB, "A")

	if list.Size() != 2 {
		t.Errorf("Expected size 2, got %d", list.Size())
	}

	val, _ := list.Front()
	if val != "A" {
		t.Errorf("Expected front A after InsertBefore head, got %s", val)
	}

	nodeA := list.Find("A")
	if nodeA.next == nil || nodeA.next.data != "B" {
		t.Error("A should point to B")
	}
	if nodeB.prev == nil || nodeB.prev.data != "A" {
		t.Error("B should point back to A")
	}
}

func TestDoublyLinkedList_InsertAfterTail(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")

	nodeA := list.Find("A")
	if nodeA == nil {
		t.Fatal("Node A not found")
	}

	// Insert after tail
	list.InsertAfter(nodeA, "B")

	if list.Size() != 2 {
		t.Errorf("Expected size 2, got %d", list.Size())
	}

	val, _ := list.Back()
	if val != "B" {
		t.Errorf("Expected back B after InsertAfter tail, got %s", val)
	}

	nodeB := list.Find("B")
	if nodeB.prev == nil || nodeB.prev.data != "A" {
		t.Error("B should point back to A")
	}
	if nodeA.next == nil || nodeA.next.data != "B" {
		t.Error("A should point to B")
	}
}

func TestDoublyLinkedList_PopFront(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	val, err := list.PopFront()
	if err != nil {
		t.Errorf("PopFront failed: %v", err)
	}
	if val != "A" {
		t.Errorf("Expected 'A' from PopFront, got %s", val)
	}

	if list.Size() != 2 {
		t.Errorf("Expected size 2 after PopFront, got %d", list.Size())
	}

	val, _ = list.Front()
	if val != "B" {
		t.Errorf("Expected front B after PopFront, got %s", val)
	}

	// Check that new head has no prev
	nodeB := list.head
	if nodeB.prev != nil {
		t.Error("New head should have nil prev")
	}

	// Pop all elements
	list.PopFront()
	list.PopFront()

	if !list.Empty() {
		t.Error("List should be empty after popping all elements")
	}

	// Test PopFront on empty list
	_, err = list.PopFront()
	if err == nil {
		t.Error("Expected error when PopFront on empty list")
	}
}

func TestDoublyLinkedList_PopBack(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	val, err := list.PopBack()
	if err != nil {
		t.Errorf("PopBack failed: %v", err)
	}
	if val != "C" {
		t.Errorf("Expected 'C' from PopBack, got %s", val)
	}

	if list.Size() != 2 {
		t.Errorf("Expected size 2 after PopBack, got %d", list.Size())
	}

	val, _ = list.Back()
	if val != "B" {
		t.Errorf("Expected back B after PopBack, got %s", val)
	}

	// Check that new tail has no next
	nodeB := list.tail
	if nodeB.next != nil {
		t.Error("New tail should have nil next")
	}

	// Pop all elements
	list.PopBack()
	list.PopBack()

	if !list.Empty() {
		t.Error("List should be empty after popping all elements")
	}

	// Test PopBack on empty list
	_, err = list.PopBack()
	if err == nil {
		t.Error("Expected error when PopBack on empty list")
	}
}

func TestDoublyLinkedList_RemoveNode(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	nodeB := list.Find("B")
	if nodeB == nil {
		t.Fatal("Node B not found")
	}

	// Remove middle node
	list.Remove(nodeB)

	if list.Size() != 2 {
		t.Errorf("Expected size 2 after Remove, got %d", list.Size())
	}

	if list.Contains("B") {
		t.Error("List should not contain B after Remove")
	}

	// Check links between A and C
	nodeA := list.Find("A")
	nodeC := list.Find("C")

	if nodeA.next != nodeC {
		t.Error("A should point to C")
	}
	if nodeC.prev != nodeA {
		t.Error("C should point back to A")
	}
}

func TestDoublyLinkedList_RemoveHead(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	nodeA := list.Find("A")
	list.Remove(nodeA)

	if list.Size() != 2 {
		t.Errorf("Expected size 2 after removing head, got %d", list.Size())
	}

	val, _ := list.Front()
	if val != "B" {
		t.Errorf("Expected front B after removing head, got %s", val)
	}

	// Check new head has no prev
	if list.head.prev != nil {
		t.Error("New head should have nil prev")
	}
}

func TestDoublyLinkedList_RemoveTail(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	nodeC := list.Find("C")
	list.Remove(nodeC)

	if list.Size() != 2 {
		t.Errorf("Expected size 2 after removing tail, got %d", list.Size())
	}

	val, _ := list.Back()
	if val != "B" {
		t.Errorf("Expected back B after removing tail, got %s", val)
	}

	// Check new tail has no next
	if list.tail.next != nil {
		t.Error("New tail should have nil next")
	}
}

func TestDoublyLinkedList_RemoveByValue(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")
	list.PushBack("B") // Duplicate

	list.RemoveByValue("B")

	if list.Size() != 3 {
		t.Errorf("Expected size 3 after RemoveByValue, got %d", list.Size())
	}

	// Should remove first occurrence of B
	// Check order
	expected := []string{"A", "C", "B"}
	current := list.head
	for i, exp := range expected {
		if current == nil {
			t.Errorf("Expected node at position %d, got nil", i)
			break
		}
		if current.data != exp {
			t.Errorf("Expected %s at position %d, got %s", exp, i, current.data)
		}
		current = current.next
	}
}

func TestDoublyLinkedList_Clear(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	list.Clear()

	if !list.Empty() {
		t.Error("List should be empty after Clear")
	}
	if list.Size() != 0 {
		t.Errorf("Expected size 0 after Clear, got %d", list.Size())
	}
	if list.head != nil {
		t.Error("Head should be nil after Clear")
	}
	if list.tail != nil {
		t.Error("Tail should be nil after Clear")
	}
}

func TestDoublyLinkedList_Print(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	output := captureOutput(func() {
		list.Print()
	})

	if !strings.Contains(output, "Doubly Linked List:") {
		t.Errorf("Expected 'Doubly Linked List:', got: %s", output)
	}
	if !strings.Contains(output, "A <-> B <-> C") {
		t.Errorf("Expected 'A <-> B <-> C', got: %s", output)
	}
}

func TestDoublyLinkedList_PrintReverse(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")
	list.PushBack("C")

	output := captureOutput(func() {
		list.PrintReverse()
	})

	if !strings.Contains(output, "Doubly Linked List (reverse):") {
		t.Errorf("Expected 'Doubly Linked List (reverse):', got: %s", output)
	}
	if !strings.Contains(output, "C <-> B <-> A") {
		t.Errorf("Expected 'C <-> B <-> A', got: %s", output)
	}
}

func TestDoublyLinkedList_Contains(t *testing.T) {
	list := NewDoublyLinkedList()
	list.PushBack("A")
	list.PushBack("B")

	if !list.Contains("A") {
		t.Error("Contains should find A")
	}
	if !list.Contains("B") {
		t.Error("Contains should find B")
	}
	if list.Contains("C") {
		t.Error("Contains should not find C")
	}
}

// ==================== TESTS FOR STACK ====================

func TestStack_BasicOperations(t *testing.T) {
	stack := NewStack()

	stack.Push("first")
	stack.Push("second")
	stack.Push("third")

	if stack.Size() != 3 {
		t.Errorf("Expected size 3, got %d", stack.Size())
	}

	val, err := stack.Top()
	if err != nil || val != "third" {
		t.Errorf("Expected 'third', got %v, error: %v", val, err)
	}

	val, err = stack.Pop()
	if err != nil || val != "third" {
		t.Errorf("Expected 'third', got %v, error: %v", val, err)
	}

	val, err = stack.Pop()
	if err != nil || val != "second" {
		t.Errorf("Expected 'second', got %v, error: %v", val, err)
	}

	val, err = stack.Pop()
	if err != nil || val != "first" {
		t.Errorf("Expected 'first', got %v, error: %v", val, err)
	}
}

func TestStack_EmptyStackExceptions(t *testing.T) {
	stack := NewStack()

	_, err := stack.Pop()
	if err == nil {
		t.Error("Expected error for Pop on empty stack")
	}

	_, err = stack.Top()
	if err == nil {
		t.Error("Expected error for Top on empty stack")
	}

	stack.Push("test")
	_, err = stack.Pop()
	if err != nil {
		t.Errorf("Unexpected error for Pop: %v", err)
	}

	_, err = stack.Pop()
	if err == nil {
		t.Error("Expected error for Pop on empty stack")
	}
}

func TestStack_Print(t *testing.T) {
	stack := NewStack()
	stack.Push("A")
	stack.Push("B")

	output := captureOutput(func() {
		stack.Print()
	})

	if !strings.Contains(output, "Stack (top to bottom):") {
		t.Errorf("Expected output to contain 'Stack (top to bottom):', got: %s", output)
	}
}

func TestStack_NewStackWithCapacity(t *testing.T) {
	stack := NewStackWithCapacity(10)
	if stack.Size() != 0 {
		t.Errorf("New stack should be empty, got size %d", stack.Size())
	}

	stack.Push("test")
	val, err := stack.Pop()
	if err != nil || val != "test" {
		t.Errorf("Expected 'test', got %v, error: %v", val, err)
	}
}

// ==================== TESTS FOR QUEUE ====================

func TestQueue_BasicOperations(t *testing.T) {
	queue := NewQueue()

	queue.Push("first")
	queue.Push("second")
	queue.Push("third")

	if queue.Size() != 3 {
		t.Errorf("Expected size 3, got %d", queue.Size())
	}

	val, err := queue.Front()
	if err != nil || val != "first" {
		t.Errorf("Expected 'first', got %v, error: %v", val, err)
	}

	val, err = queue.Pop()
	if err != nil || val != "first" {
		t.Errorf("Expected 'first', got %v, error: %v", val, err)
	}

	val, err = queue.Pop()
	if err != nil || val != "second" {
		t.Errorf("Expected 'second', got %v, error: %v", val, err)
	}

	val, err = queue.Pop()
	if err != nil || val != "third" {
		t.Errorf("Expected 'third', got %v, error: %v", val, err)
	}
}

func TestQueue_EmptyQueueExceptions(t *testing.T) {
	queue := NewQueue()

	_, err := queue.Pop()
	if err == nil {
		t.Error("Expected error for Dequeue on empty queue")
	}

	_, err = queue.Front()
	if err == nil {
		t.Error("Expected error for Front on empty queue")
	}
}

func TestQueue_Print(t *testing.T) {
	queue := NewQueue()
	queue.Push("A")
	queue.Push("B")

	output := captureOutput(func() {
		queue.Print()
	})

	if !strings.Contains(output, "Queue (front to back):") {
		t.Errorf("Expected output to contain 'Queue (front to back):', got: %s", output)
	}
}

func TestQueue_NewQueueWithCapacity(t *testing.T) {
	queue := NewQueueWithCapacity(10)
	if queue.Size() != 0 {
		t.Errorf("New queue should be empty, got size %d", queue.Size())
	}

	queue.Push("test")
	val, err := queue.Pop()
	if err != nil || val != "test" {
		t.Errorf("Expected 'test', got %v, error: %v", val, err)
	}
}

func TestQueue_BackMethod(t *testing.T) {
	queue := NewQueue()
	queue.Push("first")
	queue.Push("second")
	queue.Push("third")

	back, err := queue.Back()
	if err != nil || back != "third" {
		t.Errorf("Expected back 'third', got %v, error: %v", back, err)
	}

	queue.Pop() // Remove first
	back, err = queue.Back()
	if err != nil || back != "third" {
		t.Errorf("Expected back 'third' after pop, got %v", back)
	}
}

// ==================== TESTS FOR BINARY SEARCH TREE ====================

func TestBinarySearchTree_BasicOperations(t *testing.T) {
	tree := NewBinarySearchTree()

	tree.Insert("10")
	tree.Insert("20")
	tree.Insert("5")

	if !tree.Contains("10") {
		t.Error("Expected to contain '10'")
	}
	if !tree.Contains("20") {
		t.Error("Expected to contain '20'")
	}
	if !tree.Contains("5") {
		t.Error("Expected to contain '5'")
	}
	if tree.Contains("100") {
		t.Error("Did not expect to contain '100'")
	}
}

func TestBinarySearchTree_Remove(t *testing.T) {
	tree := NewBinarySearchTree()
	tree.Insert("10")
	tree.Insert("20")
	tree.Insert("5")
	tree.Insert("15")
	tree.Insert("25")

	tree.Remove("15")
	if tree.Contains("15") {
		t.Error("Did not expect to contain '15' after removal")
	}
	if !tree.Contains("10") {
		t.Error("Expected to contain '10'")
	}
	if !tree.Contains("20") {
		t.Error("Expected to contain '20'")
	}

	tree.Remove("10")
	if tree.Contains("10") {
		t.Error("Did not expect to contain '10' after removal")
	}

	tree.Remove("5")
	tree.Remove("20")
	tree.Remove("25")
	if tree.Size() != 0 {
		t.Errorf("Expected empty tree, got size %d", tree.Size())
	}
}

func TestBinarySearchTree_Duplicates(t *testing.T) {
	tree := NewBinarySearchTree()

	tree.Insert("10")
	tree.Insert("10")

	if !tree.Contains("10") {
		t.Error("Expected to contain '10'")
	}
}

func TestBinarySearchTree_ComplexOperations(t *testing.T) {
	tree := NewBinarySearchTree()

	for i := 0; i < 100; i += 2 {
		tree.Insert(fmt.Sprintf("%d", i))
	}

	for i := 0; i < 100; i += 2 {
		if !tree.Contains(fmt.Sprintf("%d", i)) {
			t.Errorf("Expected to contain '%d'", i)
		}
	}

	for i := 0; i < 50; i += 2 {
		tree.Remove(fmt.Sprintf("%d", i))
	}

	for i := 0; i < 50; i += 2 {
		if tree.Contains(fmt.Sprintf("%d", i)) {
			t.Errorf("Did not expect to contain '%d' after removal", i)
		}
	}
	for i := 50; i < 100; i += 2 {
		if !tree.Contains(fmt.Sprintf("%d", i)) {
			t.Errorf("Expected to contain '%d'", i)
		}
	}
}

func TestBinarySearchTree_Print(t *testing.T) {
	tree := NewBinarySearchTree()
	tree.Insert("10")
	tree.Insert("20")
	tree.Insert("5")

	output := captureOutput(func() {
		tree.Print()
	})

	if !strings.Contains(output, "Binary Search Tree:") {
		t.Errorf("Expected output to contain 'Binary Search Tree:', got: %s", output)
	}
}

func TestBinarySearchTree_Clear(t *testing.T) {
	tree := NewBinarySearchTree()

	tree.Insert("10")
	tree.Insert("20")
	tree.Insert("30")

	tree.Clear()

	if tree.Contains("10") {
		t.Error("Did not expect to contain '10' after clear")
	}
	if tree.Contains("20") {
		t.Error("Did not expect to contain '20' after clear")
	}
	if tree.Contains("30") {
		t.Error("Did not expect to contain '30' after clear")
	}
}

func TestBinarySearchTree_TraversalMethods(t *testing.T) {
	tree := NewBinarySearchTree()

	values := []string{"D", "B", "F", "A", "C", "E", "G"}
	for _, v := range values {
		tree.Insert(v)
	}

	inOrder := tree.InOrderTraversal()
	if inOrder.Length() != 7 {
		t.Errorf("InOrderTraversal: expected 7 elements, got %d", inOrder.Length())
	}

	preOrder := tree.PreOrderTraversal()
	if preOrder.Length() != 7 {
		t.Errorf("PreOrderTraversal: expected 7 elements, got %d", preOrder.Length())
	}

	postOrder := tree.PostOrderTraversal()
	if postOrder.Length() != 7 {
		t.Errorf("PostOrderTraversal: expected 7 elements, got %d", postOrder.Length())
	}
}

// ==================== TESTS FOR HASH TABLE ====================

func TestHashTable_BasicOperations(t *testing.T) {
	table := NewHashTable()

	table.Insert("apple", "red")
	table.Insert("banana", "yellow")
	table.Insert("cherry", "red")

	if !table.Contains("apple") {
		t.Error("Expected to contain 'apple'")
	}
	if !table.Contains("banana") {
		t.Error("Expected to contain 'banana'")
	}
	if !table.Contains("cherry") {
		t.Error("Expected to contain 'cherry'")
	}
	if table.Contains("nonexistent") {
		t.Error("Did not expect to contain 'nonexistent'")
	}

	val, err := table.GetString("apple")
	if err != nil || val != "red" {
		t.Errorf("Expected 'red' for 'apple', got %v, error: %v", val, err)
	}
}

func TestHashTable_Remove(t *testing.T) {
	table := NewHashTable()

	table.Insert("one", "1")
	table.Insert("two", "2")
	table.Insert("three", "3")

	table.Remove("two")
	if table.Contains("two") {
		t.Error("Did not expect to contain 'two' after removal")
	}
	if !table.Contains("one") {
		t.Error("Expected to contain 'one'")
	}
	if !table.Contains("three") {
		t.Error("Expected to contain 'three'")
	}
}

func TestHashTable_Duplicates(t *testing.T) {
	table := NewHashTable()

	table.Insert("test", "value1")
	table.Insert("test", "value2")

	val, err := table.GetString("test")
	if err != nil || val != "value2" {
		t.Errorf("Expected 'value2' for duplicate insert, got %v", val)
	}
}

func TestHashTable_ConstructorSizes(t *testing.T) {
	table1 := NewHashTableWithCapacity(1)
	table2 := NewHashTableWithCapacity(100)

	table1.Insert("test", "value")
	if !table1.Contains("test") {
		t.Error("Expected to contain 'test'")
	}

	table2.Insert("test", "value")
	if !table2.Contains("test") {
		t.Error("Expected to contain 'test'")
	}
}

func TestHashTable_KeysMethod(t *testing.T) {
	table := NewHashTable()
	table.Insert("apple", "red")
	table.Insert("banana", "yellow")
	table.Insert("cherry", "red")

	keys := table.Keys()
	if len(keys) != 3 {
		t.Errorf("Expected 3 keys, got %d", len(keys))
	}

	keyMap := make(map[string]bool)
	for _, key := range keys {
		keyMap[key] = true
	}

	if !keyMap["apple"] || !keyMap["banana"] || !keyMap["cherry"] {
		t.Error("Keys method missing some keys")
	}
}

func TestHashTable_Rehash(t *testing.T) {
	table := NewHashTableWithCapacity(2)

	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key%d", i)
		table.Insert(key, fmt.Sprintf("value%d", i))
	}

	if table.Size() != 10 {
		t.Errorf("Expected size 10 after rehash, got %d", table.Size())
	}

	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key%d", i)
		if !table.Contains(key) {
			t.Errorf("Missing key after rehash: %s", key)
		}
	}
}

// ==================== TESTS FOR DBMS ====================

func TestDBMS_BasicOperations(t *testing.T) {
	filename := "test_db.db"
	defer os.Remove(filename)

	dbms := NewDBMS(filename)

	result := dbms.ExecuteQuery("HSET myhash key value")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("HGET myhash key")
	if result != "value" {
		t.Errorf("Expected 'value', got %s", result)
	}

	result = dbms.ExecuteQuery("HEXISTS myhash key")
	if result != "TRUE" {
		t.Errorf("Expected 'TRUE', got %s", result)
	}

	result = dbms.ExecuteQuery("HEXISTS myhash nonexistent")
	if result != "FALSE" {
		t.Errorf("Expected 'FALSE', got %s", result)
	}

	result = dbms.ExecuteQuery("HDEL myhash key")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}
}

func TestDBMS_StackOperations(t *testing.T) {
	filename := "test_stack.db"
	defer os.Remove(filename)

	dbms := NewDBMS(filename)

	result := dbms.ExecuteQuery("SPUSH mystack item1")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("SPUSH mystack item2")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("SPOP mystack")
	if result != "item2" {
		t.Errorf("Expected 'item2', got %s", result)
	}

	result = dbms.ExecuteQuery("SPOP mystack")
	if result != "item1" {
		t.Errorf("Expected 'item1', got %s", result)
	}

	result = dbms.ExecuteQuery("SPOP mystack")
	if result != "EMPTY" {
		t.Errorf("Expected 'EMPTY', got %s", result)
	}
}

func TestDBMS_QueueOperations(t *testing.T) {
	filename := "test_queue.db"
	defer os.Remove(filename)

	dbms := NewDBMS(filename)

	result := dbms.ExecuteQuery("QPUSH myqueue item1")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("QPUSH myqueue item2")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("QPOP myqueue")
	if result != "item1" {
		t.Errorf("Expected 'item1', got %s", result)
	}

	result = dbms.ExecuteQuery("QPOP myqueue")
	if result != "item2" {
		t.Errorf("Expected 'item2', got %s", result)
	}

	result = dbms.ExecuteQuery("QPOP myqueue")
	if result != "EMPTY" {
		t.Errorf("Expected 'EMPTY', got %s", result)
	}
}

func TestDBMS_BinarySearchTreeOperations(t *testing.T) {
	filename := "test_tree.db"
	defer os.Remove(filename)

	dbms := NewDBMS(filename)

	result := dbms.ExecuteQuery("SADD myset value1")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("SADD myset value2")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("ISMEMBER myset value1")
	if result != "TRUE" {
		t.Errorf("Expected 'TRUE', got %s", result)
	}

	result = dbms.ExecuteQuery("ISMEMBER myset value3")
	if result != "FALSE" {
		t.Errorf("Expected 'FALSE', got %s", result)
	}

	result = dbms.ExecuteQuery("SREM myset value1")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("ISMEMBER myset value1")
	if result != "FALSE" {
		t.Errorf("Expected 'FALSE' after removal, got %s", result)
	}
}

func TestDBMS_ArrayOperations(t *testing.T) {
	filename := "test_array.db"
	defer os.Remove(filename)

	dbms := NewDBMS(filename)

	result := dbms.ExecuteQuery("APUSH myarray item0")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("APUSH myarray item1")
	if result != "OK" {
		t.Errorf("Expected 'OK', got %s", result)
	}

	result = dbms.ExecuteQuery("AGET myarray 0")
	if result != "item0" {
		t.Errorf("Expected 'item0', got %s", result)
	}

	result = dbms.ExecuteQuery("AGET myarray 1")
	if result != "item1" {
		t.Errorf("Expected 'item1', got %s", result)
	}

	result = dbms.ExecuteQuery("AGET myarray 2")
	if result != "INVALID_INDEX" {
		t.Errorf("Expected 'INVALID_INDEX', got %s", result)
	}
}

func TestDBMS_InvalidQueries(t *testing.T) {
	filename := "test_invalid.db"
	defer os.Remove(filename)

	dbms := NewDBMS(filename)

	result := dbms.ExecuteQuery("")
	if result != "INVALID_QUERY" {
		t.Errorf("Expected 'INVALID_QUERY', got %s", result)
	}

	result = dbms.ExecuteQuery("UNKNOWN")
	if result != "INVALID_QUERY" {
		t.Errorf("Expected 'INVALID_QUERY', got %s", result)
	}

	result = dbms.ExecuteQuery("UNKNOWN_COMMAND arg1 arg2")
	if result != "UNKNOWN_COMMAND" {
		t.Errorf("Expected 'UNKNOWN_COMMAND', got %s", result)
	}
}

func TestDBMS_EdgeCases(t *testing.T) {
	filename := "test_edge_cases.db"
	defer os.Remove(filename)

	dbms := NewDBMS(filename)

	result := dbms.ExecuteQuery("")
	if result != "INVALID_QUERY" {
		t.Errorf("Expected INVALID_QUERY for empty query, got %s", result)
	}

	result = dbms.ExecuteQuery("HSET")
	if result != "INVALID_QUERY" {
		t.Errorf("Expected INVALID_QUERY, got %s", result)
	}

	result = dbms.ExecuteQuery("UNKNOWN something")
	if result != "UNKNOWN_COMMAND" {
		t.Errorf("Expected UNKNOWN_COMMAND, got %s", result)
	}

	result = dbms.ExecuteQuery("HDEL myhash nonexistent")
	if result != "OK" {
		t.Errorf("Expected OK for HDEL non-existent, got %s", result)
	}

	result = dbms.ExecuteQuery("HEXISTS myhash key")
	if result != "FALSE" {
		t.Errorf("Expected FALSE for non-existent hash, got %s", result)
	}
}
