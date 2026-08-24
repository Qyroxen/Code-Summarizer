package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: code-summarizer <file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	funcs := []string{}
	types := []string{}
	imports := []string{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "func ") {
			funcs = append(funcs, line)
		} else if strings.HasPrefix(line, "type ") {
			types = append(types, line)
		} else if strings.HasPrefix(line, "import") {
			imports = append(imports, line)
		}
	}
	fmt.Printf("Code Summary for %s\n", os.Args[1])
	delim := strings.Repeat("=", 40)
	fmt.Println(delim)
	fmt.Printf("Imports: %d\n", len(imports))
	fmt.Printf("Types:   %d\n", len(types))
	fmt.Printf("Funcs:   %d\n", len(funcs))
	fmt.Println("\nFunctions:")
	for _, fn := range funcs {
		fmt.Printf("  - %s\n", fn)
	}
	if len(types) > 0 {
		fmt.Println("\nTypes:")
		for _, t := range types {
			fmt.Printf("  - %s\n", t)
		}
	}
}
