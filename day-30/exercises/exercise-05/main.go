
package main

import (
	"errors"
	"fmt"
)

// Exercise 05: Mini Banking Application
//
// Demonstrates how packages can separate responsibilities.
// For this seven-file version, all types and functions are
// kept in one package to keep the exercise self-contained.

type Customer struct {
	ID   int
	Name string
}

type Account struct {
	AccountNumber string
	Balance       float64
}

func NewCustomer(id int, name string) Customer {
	return Customer{
		ID:   id,
		Name: name,
	}
}

func NewAccount(number string) Account {
	return Account{
		AccountNumber: number,
		Balance:       0,
	}
}

func (a *Account) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be positive")
	}

	a.Balance += amount
	return nil
}

func (a *Account) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be positive")
	}

	if amount > a.Balance {
		return errors.New("insufficient balance")
	}

	a.Balance -= amount
	return nil
}

func main() {
	fmt.Println("Mini Banking Application")

	customer := NewCustomer(1, "Snegan")
	account := NewAccount("ACC1001")

	fmt.Println("Customer ID:", customer.ID)
	fmt.Println("Customer Name:", customer.Name)
	fmt.Println("Account Number:", account.AccountNumber)

	if err := account.Deposit(5000); err != nil {
		fmt.Println("Deposit Error:", err)
		return
	}

	fmt.Println("Deposited: 5000")

	if err := account.Withdraw(1500); err != nil {
		fmt.Println("Withdrawal Error:", err)
		return
	}

	fmt.Println("Withdrawn: 1500")
	fmt.Println("Final Balance:", account.Balance)
}
