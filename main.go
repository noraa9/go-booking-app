package main

import (
	"booking-app/helper"
	"fmt"
	"sync"
	"time"
)

var conferenceName = "Go lesson 1"

const conferenceTickets = 50

var remainingTickets = 50
var bookings = make([]UserData, 0)
var firstNames = []string{}

type UserData struct {
	firstName       string
	lastName        string
	email           string
	numberOfTickets int
}

var wg = sync.WaitGroup{}

func main() {

	fmt.Printf("Welcome to %v!\n", conferenceName)

	for {
		showMenu()

		var choice int
		fmt.Scan(&choice)
		switch choice {
		case 1:
			if remainingTickets == 0 {
				fmt.Println("Sorry, all tickets are booked out! Please try again next time.")
				continue
			}
			fmt.Printf("We have a total of %v tickets and %v are still remaining. \n", conferenceTickets, remainingTickets)
			fmt.Println("Get your tickets now!")
			firstName, lastName, email, userTickets, valid := getUserInput()

			if !valid {
				continue
			}

			bookTickets(firstName, lastName, email, userTickets)

			wg.Add(1)
			go sentTicket(userTickets, firstName, lastName, email)

		case 2:
			printFirstNames()
		case 3:
			fmt.Println("Cancel a booking")
			wg.Wait()
			return
		default:
			fmt.Println("Invalid choice. Please select a valid option (1-3).")
			continue
		}
	}

}

func showMenu() {
	fmt.Println("Welcome to the booking app!")
	fmt.Println("Please choose an option:")
	fmt.Println("____________________________________________")
	fmt.Println("1. Book tickets")
	fmt.Println("2. View bookings")
	fmt.Println("3. Cancel booking")
	fmt.Println("____________________________________________")
	fmt.Print("Enter your choice (1-3): ")
}

func printFirstNames() {
	if len(firstNames) == 0 {
		fmt.Println("There are no bookings.")
	} else {
		fmt.Println("All bookings:")
		for i, name := range firstNames {
			fmt.Printf("%v: %v\n", i+1, name)
		}
	}
}

func getUserInput() (string, string, string, int, bool) {
	var firstName string
	var lastName string
	var email string
	var userTickets int

	fmt.Println("--------------------------------------------------")
	fmt.Print("Enter your first name: ")
	fmt.Scan(&firstName)
	fmt.Print("Enter your last name: ")
	fmt.Scan(&lastName)

	fmt.Print("Enter your email: ")
	fmt.Scan(&email)

	fmt.Printf("Hello %v, enter the number of tickets you want to book. Remaining tickets: %v\n", firstName, remainingTickets)
	fmt.Print("Number of tickets: ")
	fmt.Scan(&userTickets)

	validName, validEmail, validTickets := helper.ValidateUserInput(firstName, lastName, email, userTickets, remainingTickets)

	if !validName || !validEmail || !validTickets {
		if !validName {
			fmt.Println("First name or Last name should contains at least 2 characters. Try again")
		}
		if !validEmail {
			fmt.Println("Email address should contain <@>.")
		}
		if !validTickets {
			fmt.Println("Amount of tickets is invalid.")
		}
		return "", "", "", 0, false
	}

	return firstName, lastName, email, userTickets, true
}

func bookTickets(firstName, lastName, email string, userTickets int) {
	remainingTickets -= userTickets
	var userData = UserData{
		firstName:       firstName,
		lastName:        lastName,
		email:           email,
		numberOfTickets: userTickets,
	}

	bookings = append(bookings, userData)
	fmt.Printf("List of booking is: %v\n", bookings)

	fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v.\n",
		firstName, lastName, userTickets, email)
	fmt.Printf("Remaining tickets: %v\n", remainingTickets)

	firstNames = append(firstNames, firstName)

	if remainingTickets == 0 {
		fmt.Println("All tickets are booked out! Please try again next time.")
		return
	}
	fmt.Println("--------------------------------------------------")
}

func sentTicket(userTickets int, firstName, lastName, email string) {
	fmt.Println("<~_~> Generating ticket... <~_~>")
	// for i := 0; i <= 10; i++ {
	// 	time.Sleep(200 * time.Millisecond)
	// 	fmt.Printf("\rProgress: [%s%s] %d%%", strings.Repeat("#", i), strings.Repeat(" ", 10-i), i*10)
	// }
	time.Sleep(time.Second * 10)
	fmt.Println() // перенос строки после прогресс-бара

	fmt.Println("######################################################################")
	ticket := fmt.Sprintf("%v tickets for %v %v", userTickets, firstName, lastName)
	fmt.Printf("Sending ticket:\n%v\nTo email address %v\n", ticket, email)
	fmt.Println("######################################################################")

	wg.Done()
}
