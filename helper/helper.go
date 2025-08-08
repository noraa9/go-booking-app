package helper

import "strings"

func ValidateUserInput(firstName, lastName, email string, userTickets, remainingTickets int) (bool, bool, bool) {
	var validName, validEmail, validTickets bool = true, true, true
	if len(firstName) < 2 || len(lastName) < 2 {
		validName = false
	}
	if !strings.Contains(email, "@") {
		validEmail = false
	}
	if userTickets > remainingTickets || userTickets <= 0 {
		validTickets = false
	}
	return validName, validEmail, validTickets
}
