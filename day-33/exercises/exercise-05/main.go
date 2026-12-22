
package main

import "fmt"

type Booking struct {
	ID       int
	Customer string
	Status   string
}

// createBooking creates a booking and returns its pointer.
func createBooking(id int, customer string) *Booking {
	booking := Booking{
		ID:       id,
		Customer: customer,
		Status:   "Pending",
	}

	// Return the address of the booking.
	return &booking
}

// updateBooking modifies the original booking.
func updateBooking(booking *Booking) {
	booking.Status = "Confirmed"
}

// printBooking displays booking details.
func printBooking(booking *Booking) {
	fmt.Println("Booking ID:", booking.ID)
	fmt.Println("Customer:", booking.Customer)
	fmt.Println("Status:", booking.Status)
}

func main() {
	// Create a booking.
	booking := createBooking(1001, "Arun")

	fmt.Println("=== Original Booking ===")
	printBooking(booking)

	// Update the booking using its pointer.
	updateBooking(booking)

	fmt.Println("\n=== Updated Booking ===")
	printBooking(booking)
}
