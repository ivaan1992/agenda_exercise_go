package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Contact struct {
	name  string
	phone string
	email string
}

var agenda []Contact

func main() {

	for {

		menu :=
			`
		Welcome
		[ 1 ] Add contact
		[ 2 ] See contacts
		[ 3 ] Exit
	
		`
		fmt.Print(menu)

		reader := bufio.NewReader(os.Stdin)
		option, _ := reader.ReadString('\n')
		result := strings.TrimRight(option, "\r\n")

		switch result {
		case "1":
			fmt.Print("Name: ")
			name, _ := reader.ReadString('\n')
			contact_name := strings.TrimRight(name, "\r\n")

			fmt.Print("Phone: ")
			phone, _ := reader.ReadString('\n')
			contact_phone := strings.TrimRight(phone, "\r\n")

			fmt.Print("Email: ")
			email, _ := reader.ReadString('\n')
			contact_email := strings.TrimRight(email, "\r\n")

			fmt.Println(contact_name, contact_phone, contact_email)
			contact := Contact{contact_name, contact_phone, contact_email}
			agenda = append(agenda, contact)

		case "2":
			for i := 0; i < len(agenda); i++ {
				fmt.Println(agenda[i])
			}
		default:
			return

		}
	}
}
