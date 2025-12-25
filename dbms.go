package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Database struct {
	hashTables  *HashTable
	stacks      *HashTable
	queues      *HashTable
	trees       *HashTable
	arrays      *HashTable
	singlyLists *HashTable
	doublyLists *HashTable
}

type DBMS struct {
	db       *Database
	filename string
}

func NewDBMS(filename string) *DBMS {
	db := &Database{
		hashTables:  NewHashTable(),
		stacks:      NewHashTable(),
		queues:      NewHashTable(),
		trees:       NewHashTable(),
		arrays:      NewHashTable(),
		singlyLists: NewHashTable(),
		doublyLists: NewHashTable(),
	}

	dbms := &DBMS{db: db, filename: filename}
	dbms.LoadFromFile()
	return dbms
}

func (d *DBMS) trim(str string) string {
	return strings.TrimSpace(str)
}

func (d *DBMS) SaveToFile() {
	file, err := os.Create(d.filename)
	if err != nil {
		return
	}
	defer file.Close()

	// Сохранение хэш-таблиц
	hashKeys := d.db.hashTables.Keys()
	for _, key := range hashKeys {
		value, _ := d.db.hashTables.GetString(key)
		file.WriteString(fmt.Sprintf("HASH %s %s\n", key, value))
	}

	// Сохранение стеков
	stackKeys := d.db.stacks.Keys()
	for _, key := range stackKeys {
		stackInterface, _ := d.db.stacks.Get(key)
		if stack, ok := stackInterface.(*Stack); ok {
			// Сохраняем все элементы стека
			tempStack := NewStack()
			items := make([]string, 0)

			// Извлекаем все элементы из стека
			for !stack.Empty() {
				val, err := stack.Pop()
				if err == nil {
					items = append(items, val)
					tempStack.Push(val)
				}
			}

			// Восстанавливаем стек
			for i := len(items) - 1; i >= 0; i-- {
				stack.Push(items[i])
			}

			// Сохраняем в файл
			if len(items) > 0 {
				file.WriteString(fmt.Sprintf("STACK %s %s\n", key, strings.Join(items, " ")))
			}
		}
	}

	// Сохранение очередей
	queueKeys := d.db.queues.Keys()
	for _, key := range queueKeys {
		queueInterface, _ := d.db.queues.Get(key)
		if queue, ok := queueInterface.(*Queue); ok {
			// Сохраняем все элементы очереди
			items := make([]string, 0)
			tempQueue := NewQueue()

			// Извлекаем все элементы из очереди
			for !queue.Empty() {
				val, err := queue.Pop()
				if err == nil {
					items = append(items, val)
					tempQueue.Push(val)
				}
			}

			// Восстанавливаем очередь
			for _, item := range items {
				queue.Push(item)
			}

			// Сохраняем в файл
			if len(items) > 0 {
				file.WriteString(fmt.Sprintf("QUEUE %s %s\n", key, strings.Join(items, " ")))
			}
		}
	}

	// Сохранение деревьев
	treeKeys := d.db.trees.Keys()
	for _, key := range treeKeys {
		treeInterface, _ := d.db.trees.Get(key)
		if tree, ok := treeInterface.(*BinarySearchTree); ok {
			arr := tree.InOrderTraversal()
			if arr.Length() > 0 {
				items := make([]string, arr.Length())
				for i := 0; i < arr.Length(); i++ {
					val, _ := arr.Get(i)
					items[i] = val
				}
				file.WriteString(fmt.Sprintf("TREE %s %s\n", key, strings.Join(items, " ")))
			}
		}
	}

	// Сохранение массивов
	arrayKeys := d.db.arrays.Keys()
	for _, key := range arrayKeys {
		arrayInterface, _ := d.db.arrays.Get(key)
		if array, ok := arrayInterface.(*Array); ok {
			if array.Length() > 0 {
				items := make([]string, array.Length())
				for i := 0; i < array.Length(); i++ {
					val, _ := array.Get(i)
					items[i] = val
				}
				file.WriteString(fmt.Sprintf("ARRAY %s %s\n", key, strings.Join(items, " ")))
			}
		}
	}
}

func (d *DBMS) LoadFromFile() {
	file, err := os.Open(d.filename)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}

		typeStr := parts[0]
		name := parts[1]

		switch typeStr {
		case "HASH":
			value := strings.Join(parts[2:], " ")
			d.db.hashTables.Insert(name, value)

		case "STACK":
			stack := NewStack()
			// Загружаем элементы в обратном порядке для стека
			for i := len(parts) - 1; i >= 2; i-- {
				stack.Push(parts[i])
			}
			d.db.stacks.Insert(name, stack)

		case "QUEUE":
			queue := NewQueue()
			for i := 2; i < len(parts); i++ {
				queue.Push(parts[i])
			}
			d.db.queues.Insert(name, queue)

		case "TREE":
			tree := NewBinarySearchTree()
			for i := 2; i < len(parts); i++ {
				tree.Insert(parts[i])
			}
			d.db.trees.Insert(name, tree)

		case "ARRAY":
			array := NewArray()
			for i := 2; i < len(parts); i++ {
				array.PushBack(parts[i])
			}
			d.db.arrays.Insert(name, array)
		}
	}
}

func (d *DBMS) ExecuteQuery(query string) string {
	query = strings.TrimSpace(query)
	if query == "" {
		return "INVALID_QUERY"
	}

	parts := strings.Fields(query)
	if len(parts) < 2 {
		return "INVALID_QUERY"
	}

	command := parts[0]
	structure := parts[1]

	switch command {
	case "HSET":
		if len(parts) < 4 {
			return "INVALID_QUERY"
		}
		key := parts[2]
		value := strings.Join(parts[3:], " ")
		d.db.hashTables.Insert(key, value)
		d.SaveToFile()
		return "OK"

	case "HGET":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		key := parts[2]
		value, err := d.db.hashTables.GetString(key)
		if err != nil {
			return "NOT_FOUND"
		}
		return value

	case "HDEL":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		key := parts[2]
		d.db.hashTables.Remove(key)
		d.SaveToFile()
		return "OK"

	case "HEXISTS":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		key := parts[2]
		if d.db.hashTables.Contains(key) {
			return "TRUE"
		}
		return "FALSE"

	case "SPUSH":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		value := strings.Join(parts[2:], " ")
		var stack *Stack
		if !d.db.stacks.Contains(structure) {
			stack = NewStack()
			d.db.stacks.Insert(structure, stack)
		} else {
			stackInterface, _ := d.db.stacks.Get(structure)
			stack = stackInterface.(*Stack)
		}
		stack.Push(value)
		d.SaveToFile()
		return "OK"

	case "SPOP":
		if !d.db.stacks.Contains(structure) {
			return "EMPTY"
		}
		stackInterface, _ := d.db.stacks.Get(structure)
		stack := stackInterface.(*Stack)
		if stack.Empty() {
			return "EMPTY"
		}
		value, err := stack.Pop()
		if err != nil {
			return "EMPTY"
		}
		d.SaveToFile()
		return value

	case "QPUSH":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		value := strings.Join(parts[2:], " ")
		var queue *Queue
		if !d.db.queues.Contains(structure) {
			queue = NewQueue()
			d.db.queues.Insert(structure, queue)
		} else {
			queueInterface, _ := d.db.queues.Get(structure)
			queue = queueInterface.(*Queue)
		}
		queue.Push(value)
		d.SaveToFile()
		return "OK"

	case "QPOP":
		if !d.db.queues.Contains(structure) {
			return "EMPTY"
		}
		queueInterface, _ := d.db.queues.Get(structure)
		queue := queueInterface.(*Queue)
		if queue.Empty() {
			return "EMPTY"
		}
		value, err := queue.Pop()
		if err != nil {
			return "EMPTY"
		}
		d.SaveToFile()
		return value

	case "SADD":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		value := parts[2]
		var tree *BinarySearchTree
		if !d.db.trees.Contains(structure) {
			tree = NewBinarySearchTree()
			d.db.trees.Insert(structure, tree)
		} else {
			treeInterface, _ := d.db.trees.Get(structure)
			tree = treeInterface.(*BinarySearchTree)
		}
		tree.Insert(value)
		d.SaveToFile()
		return "OK"

	case "SREM":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		value := parts[2]
		if !d.db.trees.Contains(structure) {
			return "NOT_FOUND"
		}
		treeInterface, _ := d.db.trees.Get(structure)
		tree := treeInterface.(*BinarySearchTree)
		tree.Remove(value)
		d.SaveToFile()
		return "OK"

	case "ISMEMBER":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		value := parts[2]
		if !d.db.trees.Contains(structure) {
			return "FALSE"
		}
		treeInterface, _ := d.db.trees.Get(structure)
		tree := treeInterface.(*BinarySearchTree)
		if tree.Contains(value) {
			return "TRUE"
		}
		return "FALSE"

	case "APUSH":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		value := strings.Join(parts[2:], " ")
		var array *Array
		if !d.db.arrays.Contains(structure) {
			array = NewArray()
			d.db.arrays.Insert(structure, array)
		} else {
			arrayInterface, _ := d.db.arrays.Get(structure)
			array = arrayInterface.(*Array)
		}
		array.PushBack(value)
		d.SaveToFile()
		return "OK"

	case "AGET":
		if len(parts) < 3 {
			return "INVALID_QUERY"
		}
		indexStr := parts[2]
		if !d.db.arrays.Contains(structure) {
			return "NOT_FOUND"
		}
		arrayInterface, _ := d.db.arrays.Get(structure)
		array := arrayInterface.(*Array)
		index, err := strconv.Atoi(indexStr)
		if err != nil {
			return "INVALID_INDEX"
		}
		value, err := array.Get(index)
		if err != nil {
			return "INVALID_INDEX"
		}
		return value

	default:
		return "UNKNOWN_COMMAND"
	}
}
