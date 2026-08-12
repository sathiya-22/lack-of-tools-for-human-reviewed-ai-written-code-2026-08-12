package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strconv" // This is an unused import
)

func main() {
	// TODO: Implement proper error handling for file operations
	data, err := ioutil.ReadFile("test.txt")
	if err != nil {
		fmt.Println("Error reading file:", err) // Debugging print
	}
	fmt.Println("File content:", string(data))

	result := calculateSum(10, 20)
	fmt.Println("Sum:", result)

	// This is a line with no issues
	anotherResult := calculateProduct(5, 5)
	fmt.Println("Product:", anotherResult) // Another debugging print

	// Unhandled error scenario
	_, err = os.Stat("non_existent_file.txt")
	// What happens if err is not nil here?
}

func calculateSum(a, b int) int {
	return a + b
}

func calculateProduct(x, y int) int {
	return x * y
}
