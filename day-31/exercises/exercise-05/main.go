package main

import "fmt"

type Booking struct {
	ID     int
	UserID int
	Status string
}

func createBooking() *Booking {
	booking := &Booking{
		ID:     101,
		UserID: 5001,
		Status: "CONFIRMED",
	}

	return booking
}

func main() {
	booking := createBooking()

	fmt.Println("Booking Details")
	fmt.Println("----------------")

	fmt.Println("Booking ID:", booking.ID)
	fmt.Println("User ID:", booking.UserID)
	fmt.Println("Status:", booking.Status)

	// Modify booking through the pointer
	booking.Status = "CANCELLED"

	fmt.Println("\nAfter Updating Booking")
	fmt.Println("Status:", booking.Status)
}
