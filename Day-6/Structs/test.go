package main

import (
	"fmt"

	"example.com/struct-basics/users"
)

func getUserData(prompt string) string {
	var value string
	fmt.Println(prompt)
	fmt.Scan(&value)
	return value
}



func main() {
		userfirstName:= getUserData("Please enter your first name")
	userlastName:= getUserData("please enter your last name")
	userbirtDate:= getUserData("please enter you dob (MM/DD/YYYY)")

appUser, err := 	users.NewUser(userfirstName,userlastName,userbirtDate)
if err != nil {
  
  fmt.Println(err)
  return
}

fmt.Println(*appUser)
appUser.OutputString()

appUser.ClearUserName()
appUser.OutputString()
}