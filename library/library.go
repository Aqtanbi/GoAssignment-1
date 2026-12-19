package library

import "errors"

func (l *Library) AddBook(b Book) error {
	_, exists := l.Books[b.ID]
	if exists {
		return errors.New("Book with ID " + b.ID + " already exists")
	}
	l.Books[b.ID] = b
	return nil
}
func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return errors.New("Book with ID " + id + " does not exist")
	}
	if book.IsBorrowed {
		return errors.New("Book with ID " + id + " is borrowed")
	}
	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}
func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return errors.New("Book with ID " + id + " does not exist")
	}
	if !book.IsBorrowed {
		return errors.New("Book with ID " + id + " is not borrowed")
	}
	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}
func (l *Library) ListAvailableBooks() []Book {
	books := []Book{}
	for _, book := range l.Books {
		if !book.IsBorrowed {
			books = append(books, book)
		}
	}
	return books
}
