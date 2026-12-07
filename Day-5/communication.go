package main

import "fmt"

func Options() {
	fmt.Println("What do you want to do?")
	fmt.Println("1.Check Balance")
	fmt.Println("2.Deposit money")
	fmt.Println("3.Withdraw money")
	fmt.Println("4.Transaction History")
	fmt.Println("5.Exit")
}
/*

You need to run both files, else they are not automatically associated with each other during runtime (this is why we often use submodules as imports instead, since they do "magically" associate with the running program file).

btw, a shortcut to run all files in a folder is go run .
*/