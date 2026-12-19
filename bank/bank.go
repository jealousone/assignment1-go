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
	if !(amount > 0) || math.IsInf(amount, 1) {
		return errors.New("deposit must be a positive finite amount")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("Deposit: %.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if !(amount > 0) {
		return errors.New("withdrawal must be positive")
	}
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("Withdrawal: %.2f", amount))
	return nil
}

func (a BankAccount) GetBalance() float64 { return a.Balance }
