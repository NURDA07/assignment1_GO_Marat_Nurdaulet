package main

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/NURDA07/assignment1_GO_Marat_Nurdaulet/bank"
	"github.com/NURDA07/assignment1_GO_Marat_Nurdaulet/company"
	"github.com/NURDA07/assignment1_GO_Marat_Nurdaulet/library"
	"github.com/NURDA07/assignment1_GO_Marat_Nurdaulet/shapes"
)

var input = bufio.NewScanner(os.Stdin)

func read(prompt string) string {
	fmt.Print(prompt)
	if !input.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}

func showResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(success)
	}
}

func main() {
	lib := library.NewLibrary()
	account := &bank.BankAccount{AccountNumber: "A1", HolderName: "Ayan"}

	for {
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		switch read("> ") {
		case "1":
			libraryMenu(lib)
		case "2":
			showShapes()
		case "3":
			showCompany()
		case "4":
			bankMenu(account)
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func libraryMenu(lib *library.Library) {
	for {
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		switch read("> ") {
		case "1":
			id := read("ID: ")
			if err := lib.CheckNewID(id); err != nil {
				fmt.Println("Error:", err)
				continue
			}

			book := library.Book{
				ID:     id,
				Title:  read("Title: "),
				Author: read("Author: "),
			}

			showResult(lib.AddBook(book), "Book added.")
		case "2":
			showResult(lib.BorrowBook(read("ID: ")), "Book borrowed.")
		case "3":
			showResult(lib.ReturnBook(read("ID: ")), "Book returned.")
		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			}

			for _, book := range books {
				fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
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

	for _, shape := range figures {
		fmt.Printf("%-9s  area: %5.2f  perimeter: %5.2f\n",
			reflect.TypeOf(shape).Name(), shape.Area(), shape.Perimeter())
	}
}

func showCompany() {
	c := company.NewCompany()

	fullTime := company.FullTimeEmployee{
		ID:            1,
		Name:          "Aida",
		MonthlySalary: 300000,
	}

	partTime := company.PartTimeEmployee{
		ID:          2,
		Name:        "Arman",
		HourlyRate:  2000,
		HoursWorked: 60,
	}

	if err := c.AddEmployee(fullTime.ID, fullTime); err != nil {
		fmt.Println("Error:", err)
		return
	}

	if err := c.AddEmployee(partTime.ID, partTime); err != nil {
		fmt.Println("Error:", err)
		return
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
				fmt.Println("Error: invalid amount")
				continue
			}

			if choice == "1" {
				showResult(account.Deposit(amount), "Deposit successful.")
			} else {
				showResult(account.Withdraw(amount), "Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions.")
			}

			for _, transaction := range account.Transactions {
				fmt.Println(transaction)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
