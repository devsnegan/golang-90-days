
package main

import "fmt"

type Booking struct {
	ID     int
	Customer string
	Status string
}

func createBooking() *Booking {
	booking := Booking{
		ID:       1001,
		Customer: "Arun",
		Status:   "Pending",
	}

	return &booking
}

func updateBooking(booking *Booking) {
	booking.Status = "Confirmed"
}

func main() {
	booking := createBooking()

	fmt.Println("Before update:")
	fmt.Printf("%+v\n", *booking)

	updateBooking(booking)

	fmt.Println("\nAfter update:")
	fmt.Printf("%+v\n", *booking)
}
