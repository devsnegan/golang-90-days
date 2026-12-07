package main

import (
	"errors"
	"fmt"
)

type Account struct {
	Holder  string
	Balance float64
}

func Withdraw(account *Account, amount float64) error {
	if account == nil {
		return errors.New("account is nil")
	}

	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	if amount > account.Balance {
		return errors.New("insufficient balance")
	}

	account.Balance -= amount

	return nil
}

func main() {
	account := &Account{
		Holder:  "Snegan",
		Balance: 5000,
	}

	err := Withdraw(account, 2000)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Remaining balance:", account.Balance)
}