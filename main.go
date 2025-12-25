package main

import (
	"fmt"
	"os"
)

func printUsage() {
	fmt.Println("Usage: ./dbms --file <filename> --query '<query>'")
	fmt.Println("Examples:")
	fmt.Println("  ./dbms --file data.db --query 'HSET myhash key value'")
	fmt.Println("  ./dbms --file data.db --query 'HGET myhash key'")
	fmt.Println("  ./dbms --file data.db --query 'SPUSH mystack item'")
	fmt.Println("  ./dbms --file data.db --query 'SPOP mystack'")
	fmt.Println("  ./dbms --file data.db --query 'QPUSH myqueue item'")
	fmt.Println("  ./dbms --file data.db --query 'QPOP myqueue'")
	fmt.Println("  ./dbms --file data.db --query 'SADD myset value'")
	fmt.Println("  ./dbms --file data.db --query 'ISMEMBER myset value'")
}

func main() {
	if len(os.Args) != 5 {
		printUsage()
		os.Exit(1)
	}

	var filename, query string

	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "--file" && i+1 < len(os.Args) {
			filename = os.Args[i+1]
			i++
		} else if arg == "--query" && i+1 < len(os.Args) {
			query = os.Args[i+1]
			i++
		}
	}

	if filename == "" || query == "" {
		printUsage()
		os.Exit(1)
	}

	dbms := NewDBMS(filename)
	result := dbms.ExecuteQuery(query)
	fmt.Println(result)
}
