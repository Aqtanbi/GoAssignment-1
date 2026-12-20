package main

import (
	"fmt"
	"newAs/bank"
	"newAs/company"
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

func CompanyMenu() {
	comp := company.NewCompany()
	for {
		fmt.Println("1. Add employee")
		fmt.Println("2. List of employees")
		fmt.Println("0. Back")

		var choice int
		fmt.Scan(&choice)
		switch choice {
		case 0:
			return
		case 1:
			fmt.Println("1. Full-time employee")
			fmt.Println("2. Part-time employee")
			var choice int
			fmt.Scan(&choice)
			switch choice {
			case 1:
				var id uint64
				var name string
				var montlysalary int
				fmt.Print("ID: ")
				fmt.Scan(&id)
				fmt.Print("Name: ")
				fmt.Scan(&name)
				fmt.Print("Monthly salary: ")
				fmt.Scan(&montlysalary)
				emp := company.FullTimeEmployee{
					ID:            id,
					Name:          name,
					MonthlySalary: montlysalary,
				}
				err := comp.AddEmployee(id, emp)
				if err != nil {
					fmt.Println(err)
				}
				fmt.Println("Employee added!")
			case 2:
				var id uint64
				var name string
				var hourrate int
				var hours int
				fmt.Print("ID: ")
				fmt.Scan(&id)
				fmt.Print("Name: ")
				fmt.Scan(&name)
				fmt.Print("Hourly rate: ")
				fmt.Scan(&hourrate)
				fmt.Print("Hours worked: ")
				fmt.Scan(&hours)
				emp := company.PartTimeEmployee{
					ID:          id,
					Name:        name,
					HourlyRate:  hourrate,
					HoursWorked: hours,
				}
				err := comp.AddEmployee(id, emp)
				if err != nil {
					fmt.Println(err)
				}
			default:
				fmt.Println("Invalid choice")
			}
		case 2:
			fmt.Println("List Employees:")
			comp.ListEmployees()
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
		case 3:
			CompanyMenu()
		case 4:
			bank.BankMenu()
		}

	}
}
func main() {
	Menu()
}
