package library

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}
type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		make(map[string]Book),
	}
}
