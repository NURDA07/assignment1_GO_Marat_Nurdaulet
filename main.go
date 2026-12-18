package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/NURDA07/assignment1_GO_Marat_Nurdaulet/bank"
	"github.com/NURDA07/assignment1_GO_Marat_Nurdaulet/company"
	"github.com/NURDA07/assignment1_GO_Marat_Nurdaulet/library"
	"github.com/NURDA07/assignment1_GO_Marat_Nurdaulet/shapes"
)

var input = bufio.NewScanner(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)

	if !input.Scan() {
		os.Exit(0)
	}

	return strings.TrimSpace(input.Text())
}

func showResult(err error, message string) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(message)
	}
}

func libraryMenu(lib *library.Library) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")

		switch readLine("> ") {

		case "1":
			id := readLine("ID: ")

			if id == "" {
				fmt.Println("Error: ID is required")
				continue
			}

			if lib.HasBook(id) {
				fmt.Println("Error: book with ID", id, "already exists")
				continue
			}

			book := library.Book{
				ID:     id,
				Title:  readLine("Title: "),
				Author: readLine("Author: "),
			}

			showResult(lib.AddBook(book), "Book added.")

		case "2":
			id := readLine("ID: ")

			showResult(lib.BorrowBook(id), "Book borrowed.")

		case "3":
			id := readLine("ID: ")

			showResult(lib.ReturnBook(id), "Book returned.")

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			}

			for _, book := range books {
				fmt.Printf("%s | %s | %s\n",
					book.ID,
					book.Title,
					book.Author,
				)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func bankMenu(account *bank.BankAccount) {
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		choice := readLine("> ")

		switch choice {

		case "1", "2":
			amount, err := strconv.ParseFloat(readLine("Amount: "), 64)

			if err != nil {
				fmt.Println("Invalid amount.")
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

			for _, entry := range account.Transactions {
				fmt.Println(entry)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func main() {
	lib := library.NewLibrary()

	account := bank.BankAccount{
		AccountNumber: "KZ001",
		HolderName:    "Nurdaulet",
		Balance:       0,
	}

	for {
		fmt.Println("\n===== MAIN MENU =====")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")

		switch readLine("> ") {

		case "1":
			libraryMenu(lib)

		case "2":
			shapes.Run()

		case "3":
			company.Run()

		case "4":
			bankMenu(&account)

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
