package main

import (
	"fmt"
	"os"
	"regexp"
);

func walk(base string) {
	content, _ := os.ReadDir(base);
	regex, _ := regexp.Compile(`\.ya?ml$`)
	for _, entry := range content {
		if entry.IsDir() {
			path := fmt.Sprintf("%s%c%s", base, os.PathSeparator, entry.Name())
			walk(path)
		} else if regex.MatchString(entry.Name()) {
			fmt.Printf("%s%c%s\n", base, os.PathSeparator, entry.Name());
		}
	}
}

func main() {
	fmt.Println("Hello, World123!");
	// 1. Read and parse all files
	walk(".");
	// 2. Resolve references
	// 3. Build docker-compose.yaml

}
