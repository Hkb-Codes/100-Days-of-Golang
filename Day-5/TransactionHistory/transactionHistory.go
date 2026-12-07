package transactionhistory

import (
	"fmt"
	"os"
)

const HistoryFile = "Transaction.txt"

func WriteToHistoryFile(data string) error {
	file, err := os.OpenFile(HistoryFile,os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600)
if err != nil {
  return fmt.Errorf("Error in writing transaction to a file:  %w",err)
}
defer file.Close()
_,err = file.WriteString(data + "\n")
	return err
}


func ReadFile()error{
	n,err := os.ReadFile(HistoryFile)
if err!=nil{
	return  fmt.Errorf("error occured in reading transaction file: %w", err)
}

data := string(n)
fmt.Println(data)
	return  nil
}