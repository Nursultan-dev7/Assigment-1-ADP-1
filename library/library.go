package library

import "fmt"

// Book describes one book in the library collection.
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books by their unique ID.
type Library struct {
	Books map[string]Book
}

// NewLibrary creates an empty library ready to accept books.
func NewLibrary() *Library {
	return &Library{Books: make(map[string]Book)}
}

// AddBook adds a book unless its ID is already in use.
func (l *Library) AddBook(book Book) error {
	if _, exists := l.Books[book.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", book.ID)
	}

	l.Books[book.ID] = book
	return nil
}

// BorrowBook marks a book as borrowed.
func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}

// ReturnBook marks a borrowed book as available again.
func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}

// ListAvailableBooks returns all books that are currently not borrowed.
func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0)
	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	return available
}
