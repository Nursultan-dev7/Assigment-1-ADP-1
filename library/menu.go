package library

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// RunMenu starts the console menu for the library exercise.
func RunMenu() {
	library := NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")

		choice, ok := readMenuChoice(reader)
		if !ok {
			fmt.Println("Please enter a number.")
			continue
		}

		switch choice {
		case 0:
			return
		case 1:
			addBook(reader, library)
		case 2:
			borrowBook(reader, library)
		case 3:
			returnBook(reader, library)
		case 4:
			listAvailableBooks(library)
		default:
			fmt.Println("Unknown option.")
		}

		fmt.Println()
	}
}

func readMenuChoice(reader *bufio.Reader) (int, bool) {
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return 0, false
	}

	choice, err := strconv.Atoi(strings.TrimSpace(line))
	return choice, err == nil
}

func readText(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func addBook(reader *bufio.Reader, library *Library) {
	book := Book{
		ID:     readText(reader, "ID: "),
		Title:  readText(reader, "Title: "),
		Author: readText(reader, "Author: "),
	}

	if err := library.AddBook(book); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Book added.")
}

func borrowBook(reader *bufio.Reader, library *Library) {
	id := readText(reader, "ID: ")
	if err := library.BorrowBook(id); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Book borrowed.")
}

func returnBook(reader *bufio.Reader, library *Library) {
	id := readText(reader, "ID: ")
	if err := library.ReturnBook(id); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Book returned.")
}

func listAvailableBooks(library *Library) {
	books := library.ListAvailableBooks()
	if len(books) == 0 {
		fmt.Println("No available books.")
		return
	}

	for _, book := range books {
		fmt.Printf("%s: %s by %s\n", book.ID, book.Title, book.Author)
	}
}
