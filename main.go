package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/Nursultan-dev7/assignment1/bank"
	"github.com/Nursultan-dev7/assignment1/company"
	"github.com/Nursultan-dev7/assignment1/library"
	"github.com/Nursultan-dev7/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		var choice int
		if _, err := fmt.Fscan(reader, &choice); err != nil {
			fmt.Println("Please enter a number.")
			reader.ReadString('\n')
			continue
		}
		reader.ReadString('\n')

		switch choice {
		case 0:
			fmt.Println("Goodbye!")
			return
		case 1:
			library.RunMenu(reader)
		case 2:
			shapes.RunDemo()
		case 3:
			company.RunDemo()
		case 4:
			bank.RunMenu(reader)
		default:
			fmt.Println("Unknown option.")
		}

		fmt.Println()
	}
}
