package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/jealousone/assignment1/bank"
	"github.com/jealousone/assignment1/company"
	"github.com/jealousone/assignment1/library"
	"github.com/jealousone/assignment1/shapes"
)

var input = bufio.NewScanner(os.Stdin)

func read(prompt string) string {
	fmt.Print(prompt)
	if !input.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}

func main() {
	books := library.NewLibrary()
	account := bank.BankAccount{AccountNumber: "001", HolderName: "Nurzhan Zeinulla"}
	for {
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		switch read("> ") {
		case "1":
			libraryMenu(books)
		case "2":
			showShapes()
		case "3":
			showCompany()
		case "4":
			bankMenu(&account)
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}

func libraryMenu(books *library.Library) {
	for {
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		var err error
		switch read("> ") {
		case "1":
			b := library.Book{ID: read("ID: "), Title: read("Title: "), Author: read("Author: ")}
			err = books.AddBook(b)
		case "2":
			err = books.BorrowBook(read("ID: "))
		case "3":
			err = books.ReturnBook(read("ID: "))
		case "4":
			available := books.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No books available.")
			}
			for _, b := range available {
				fmt.Printf("%s: %s by %s\n", b.ID, b.Title, b.Author)
			}
			continue
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
			continue
		}
		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Done")
		}
	}
}

func showShapes() {
	figures := []shapes.Shape{
		shapes.Rectangle{Width: 3, Height: 4},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 2},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, figure := range figures {
		name := strings.TrimPrefix(fmt.Sprintf("%T", figure), "shapes.")
		fmt.Printf("%s  area: %.2f  perimeter: %.2f\n", name, figure.Area(), figure.Perimeter())
	}
}

func showCompany() {
	c := company.NewCompany()
	full := company.FullTimeEmployee{ID: 1, Name: "Aida", MonthlySalary: 300000}
	part := company.PartTimeEmployee{ID: 2, Name: "Arman", HourlyRate: 2000, HoursWorked: 60}
	if err := c.AddEmployee(full.ID, full); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(part.ID, part); err != nil {
		fmt.Println("Error:", err)
	}
	c.ListEmployees()
}

func bankMenu(account *bank.BankAccount) {
	for {
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		choice := read("> ")
		switch choice {
		case "1", "2":
			amount, err := strconv.ParseFloat(read("Amount: "), 64)
			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}
			if choice == "1" {
				err = account.Deposit(amount)
			} else {
				err = account.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Done")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			for _, transaction := range account.Transactions {
				fmt.Println(transaction)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
