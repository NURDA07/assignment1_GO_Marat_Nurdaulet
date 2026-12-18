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

func validAmount(amount float64) bool {
	return amount > 0 && !math.IsInf(amount, 0)
}

func (b *BankAccount) Deposit(amount float64) error {
	if !validAmount(amount) {
		return errors.New("amount must be positive and finite")
	}

	if math.IsInf(b.Balance+amount, 0) {
		return errors.New("balance too large")
	}

	b.Balance += amount

	entry := fmt.Sprintf("Deposit: +%.2f", amount)

	b.Transactions = append(b.Transactions, entry)

	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if !validAmount(amount) {
		return errors.New("amount must be positive and finite")
	}

	if amount > b.Balance {
		return errors.New("insufficient balance")
	}

	b.Balance -= amount

	entry := fmt.Sprintf("Withdraw: -%.2f", amount)

	b.Transactions = append(b.Transactions, entry)

	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
