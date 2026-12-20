package bank

import (
	"errors"
	"fmt"
	"math"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be positive and finite")
	}

	if math.IsInf(a.Balance+amount, 1) {
		return errors.New("balance too large")
	}

	a.Balance += amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("Deposit: %.2f", amount))

	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be positive and finite")
	}

	if amount > a.Balance {
		return errors.New("insufficient funds")
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("Withdrawal: %.2f", amount))

	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
