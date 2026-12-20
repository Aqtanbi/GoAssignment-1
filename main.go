package main

import (
	"fmt"
	"newAs/library"
	"newAs/shapes"
)

func LibraryMenu() {
	lib := library.NewLibrary()
	for {
		fmt.Println("***Library***")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")

		var choice int
		fmt.Scan(&choice)
		switch choice {
		case 0:
			fmt.Println("Good bye!")
			return
		case 1:
			fmt.Println("Add book")
			var id string
			var title string
			var author string
			fmt.Println("ID: ")
			fmt.Scan(&id)
			fmt.Println("Title: ")
			fmt.Scan(&title)
			fmt.Println("Author: ")
			fmt.Scan(&author)
			book := library.Book{
				ID:     id,
				Title:  title,
				Author: author,
			}
			err := lib.AddBook(book)
			if err != nil {
				fmt.Println(err)
			}

			fmt.Println("Book added.")
		case 2:
			fmt.Println("Borrow")
			var id string
			fmt.Println("ID: ")
			fmt.Scan(&id)
			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println(err)
			}
		case 3:
			fmt.Println("Return")
			var id string
			fmt.Println("ID: ")
			fmt.Scan(&id)
			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println(err)
			}
		case 4:
			fmt.Println("List available")
			books := lib.ListAvailableBooks()
			for i, book := range books {
				fmt.Println(i+1, " -  ID: ", book.ID, " Title: ", book.Title)
			}
		default:
			fmt.Println("Invalid choice")
		}
	}
}

func Menu() {
	for {
		fmt.Println("1. Library Menu")

		fmt.Println("2. Shapes")

		fmt.Println("3. Company")

		fmt.Println("4. Bank")
		
		fmt.Println("0. Exit application")

		var choice int
		fmt.Scan(&choice)
		switch choice {
		case 0:
			fmt.Println("Good bye!")
			return
		case 1:
			LibraryMenu()
		case 2:
			shapes.ShapeRun()
		}

	}
}

func main() {
	Menu()

}
