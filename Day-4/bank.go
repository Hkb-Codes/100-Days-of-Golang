package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)
const accountBalance = "balanceTxt.txt"
func WriteBalanceToFile(data float64)error {
		/*[]byte(balanceTxt) converts the string balanceTxt into a UTF-8 encoded byte slice, which is the format os.WriteFile expects for writing data to a file. This ensures compatibility, as Go strings are UTF-8 by default, and the byte slice represents the string's characters in a way that can be written to a file.

*/
	balanceTxt := fmt.Sprint(data)
	return os.WriteFile(accountBalance,[]byte(balanceTxt),0644)
}


func GetBalanceFile()(float64,error){
	n,err := os.ReadFile(accountBalance)
	if err!=nil{
		return 1000,errors.New("Failed to find balance file")
	}
	balanceTxt := string(n)
	parseBalance,err := strconv.ParseFloat(balanceTxt,64)
		if err!=nil{
		return 1000,errors.New("failed to parse stored balance file")
	}
	return parseBalance,nil
}


func main() {
	var accountB, err  = GetBalanceFile()
	if err!=nil{
			fmt.Println("Error")
	fmt.Println(err)
	fmt.Println("-----------")
	}

	fmt.Println("Welcome to the Go Bank")
	for {
		fmt.Println("What do you want to do?")
	fmt.Println("1.Check Balance")
	fmt.Println("2.Deposit money")
	fmt.Println("3.Withdraw money")
	fmt.Println("4.Exit")

	var choice int 
		fmt.Println("Your Choice")
	fmt.Scan(&choice)

	switch choice{
	case 1:
		fmt.Println("Your balance is: ", accountB)

		case 2:
			var depositeAmount float64
			fmt.Println("Your Deposite: ")
			fmt.Scan(&depositeAmount)
			if depositeAmount<=0{
					fmt.Println("Invalid deposit")
			// return
			continue
			}
			accountB+=depositeAmount
			fmt.Println("Balance Updated: ", accountB)
			err := WriteBalanceToFile(accountB)
			if err!=nil{
				fmt.Println("Error: ", err)
				return
			}
		case 3:
				fmt.Println("Withdrawl amount")
		var withdrawlAmount float64
		fmt.Scan(&withdrawlAmount)
		if withdrawlAmount<=0{
			fmt.Println("Invalid withdrawal")
			// return
			continue;
		}
		if withdrawlAmount>accountB{
			fmt.Println("Invalid withdrawal")
			// return
			continue
		}
		accountB -=withdrawlAmount
		fmt.Println("Balance updates: ", accountB)
		err:= WriteBalanceToFile(accountB)
			if err!=nil{
				fmt.Println("Error: ", err)
				return
			}
	default: 
           fmt.Println("GoodBye")
	fmt.Println("Thank you for choosing us")

		return
	}



	}
}
/*
In Go, error handling is designed to prevent application crashes, unlike some languages where errors can abruptly terminate the program. For example, the os.ReadFile function doesn't crash the app if a file is not found; instead, it returns an error alongside an empty byte slice ([]byte). This empty slice is converted to an empty string, which, when parsed as a float64, results in a value of 0.0. Unlike languages that rely on try-catch blocks to handle exceptions, Go encourages explicit error checking. Functions are written to return errors as values, allowing developers to handle them gracefully without crashing the application. This approach promotes robust and predictable error management, ensuring the program continues running even when issues like missing files occur.


*/