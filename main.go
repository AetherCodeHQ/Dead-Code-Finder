package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: dead-code <source-file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	defined := map[string]int{}
	referenced := map[string]int{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "func ") {
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				name := parts[1]
				if idx := strings.Index(name, "("); idx > 0 {
					name = name[:idx]
				}
				defined[name]++
			}
		}
		words := strings.Fields(trimmed)
		for _, w := range words {
			referenced[w]++
		}
	}
	fmt.Println("Dead Code Finder")
	fmt.Println("================")
	dead := 0
	for name := range defined {
		if referenced[name] <= 1 {
			fmt.Printf("  UNUSED: %s()\n", name)
			dead++
		}
	}
	fmt.Printf("\nDead functions: %d/%d\n", dead, len(defined))
}