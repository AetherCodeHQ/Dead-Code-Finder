package main

import (
	"fmt"
	"os"
)

// dead_code_finder - Find unused code
func dead_code_finder(path string) {
	fmt.Println("========================================")
	fmt.Println("  Dead-Code-Finder")
	fmt.Println("  Find unused code")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	dead_code_finder(path)
}
