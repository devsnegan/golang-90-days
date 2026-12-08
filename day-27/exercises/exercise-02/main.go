
package main

import "fmt"

type BankError struct {
	Code    string
	Message string
}

func (e BankError) Error() string {
	return e.Message
}

func Withdraw(balance, amount float64) error {
	if amount <= 0 {
		return BankError{
			Code:    "INVALID_AMOUNT",
			Message: "Amount must be positive",
		}
	}

	if amount > balance {
		return BankError{
			Code:    "INSUFFICIENT_BALANCE",
			Message: "Insufficient balance",
		}
	}

	fmt.Println("Withdrawal successful")
	return nil
}

func main() {
	err := Withdraw(1000, 1500)

	if err != nil {
		fmt.Println("Error:", err)

		if bankErr, ok := err.(BankError); ok {
			fmt.Println("Code:", bankErr.Code)
		}
	}
}
