package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, ok := l.books[id]
	if !ok {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, b := range l.books {
		if !b.IsBorrowed {
			available = append(available, b)
		}
	}
	return available
}
