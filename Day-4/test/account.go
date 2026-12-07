package main

import (
	"fmt"
	"os"
)
const accountFile = "account.txt"
func writeToFile(ebt,profit,ratio float64)error{
str := fmt.Sprintf("EBT: %.2F\nProfit: %.2f\nRatio: %.2f",ebt,profit,ratio) 
	return os.WriteFile(accountFile,[]byte(str),0644)
}

func getUserInput(prompt string,min float64,max float64) (float64,error) {
	var value float64
	fmt.Println(prompt)
for{
	_,err := fmt.Scan(&value)
	if err!=nil{
		return 0,err
	}
if value<min || value>max{
	fmt.Println("please enter a valid number")
	continue
}
break
}
	return value,nil
}

func main() {
	revenue,err1:=getUserInput("Revenue: ",0.01,1e15)
expenses,err2:= getUserInput("Expenses: ",0,1e15)
taxRate,err3:= getUserInput("Tax Rate: ",0,100)

if err1 != nil {
    fmt.Println(err1)
    return
}

if err2 != nil {
    fmt.Println(err2)
    return
}

if err3 != nil {
    fmt.Println(err3)
    return
}
ebt,profit,ratio := calc(revenue,expenses,taxRate)
fmt.Printf("ebt: %.2f\n",ebt)
fmt.Printf("Profit: %.2f\n",profit)
fmt.Printf("Ratio: %.2f\n",ratio)

err := writeToFile(ebt,profit,ratio)
if err!=nil{
	fmt.Println("cannot write it to a file")
	return
}
}

func calc(revenue, expenses, taxRate float64) (ebt, profit, ratio float64) {
	ebt = revenue - expenses
	profit = ebt * (1 - taxRate/100)
	if profit!=0{
ratio = ebt / profit
	}else{
		ratio = 0
	}
	
	return
}