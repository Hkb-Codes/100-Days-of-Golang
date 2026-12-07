package main

import (
	"fmt"
	"time"

	transactionhistory "example.com/bank/TransactionHistory"
	fileops "example.com/bank/fileOps"
	"github.com/Pallinder/go-randomdata"
)

const accountBalanceFile = "balanceTxt.txt"
func main() {
	var accountB, err  = fileops.GetFloatFromFile(accountBalanceFile)
	if err!=nil{
			fmt.Println("Error")
	fmt.Println(err)
	fmt.Println("-----------")
	}

	err = transactionhistory.WriteToHistoryFile(fmt.Sprint("Default Balance: ", accountB))
if  err!= nil {
	fmt.Println(err)
}

	fmt.Println("Welcome to the Go Bank")
	fmt.Println("Reach us 24/7: ", randomdata.PhoneNumber())

	for {
	Options()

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
			err := fileops.WriteBalanceToFile(accountBalanceFile,accountB)
			if err!=nil{
				fmt.Println("Error: ", err)
				return
			}
				tx:= fmt.Sprintf("Deposite | Amount: %.2f | Balance: %.2f | Time: %s",depositeAmount,accountB,time.Now().Format(time.RFC3339))
		  err=transactionhistory.WriteToHistoryFile(tx)
		  if  err!= nil {
			fmt.Println(err)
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
		err:= fileops.WriteBalanceToFile(accountBalanceFile,accountB)
			if err!=nil{
				fmt.Println("Error: ", err)
				return
			}
			tx:= fmt.Sprintf("Withdrawal | Amount: %.2f | Balance: %.2f | Time: %s",withdrawlAmount,accountB,time.Now().Format(time.RFC3339))
		err =transactionhistory.WriteToHistoryFile(tx)
		if  err!= nil {
			fmt.Println(err)
		}
	case 4:
		err := transactionhistory.ReadFile()
		if err!=nil{
			fmt.Println(err)
		} 
	default: 
           fmt.Println("GoodBye")
	fmt.Println("Thank you for choosing us")

		return
	}



	}
}
