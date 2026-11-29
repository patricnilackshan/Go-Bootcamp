package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// 1. fmt.Scanln reads a single word: it can't capture space-separated input as one value.
	var name string
	fmt.Print("Enter your first name: ")
	fmt.Scanln(&name)
	fmt.Println(name)

	// 2. bufio.Reader reads a whole line, including spaces.
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your full name: ")
	fullName, _ := reader.ReadString('\n')
	fmt.Println(strings.TrimSpace(fullName))

	// 3. Read a line and parse it as a float.
	fmt.Print("Enter your rating: ")
	input, _ := reader.ReadString('\n')
	rating, _ := strconv.ParseFloat(strings.TrimSpace(input), 64)
	fmt.Printf("Rating: %v\n", rating)
}
