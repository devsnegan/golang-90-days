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
		return errors.New("withdrawal amount must be positive")
	}

	if amount > account.Balance {
		return fmt.Errorf(
			"insufficient balance: available=%.2f, requested=%.2f",
			account.Balance,
			amount,
		)
	}

	account.Balance -= amount

	return nil
}

func main() {
	account := &Account{
		Holder:  "Snegan",
		Balance: 10000,
	}

	err := Withdraw(account, 3000)

	if err != nil {
		fmt.Println("Withdrawal failed:", err)
		return
	}

	fmt.Println("Withdrawal successful")
	fmt.Println("Remaining balance:", account.Balance)
}
