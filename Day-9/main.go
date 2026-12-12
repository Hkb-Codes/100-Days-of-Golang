package main

import (
	"bufio"
	"fmt"
	"os"

	"example.com/note-app/Day-9/note"
	"example.com/note-app/Day-9/todo"
)

func getInputs(prompt string) string {
	fmt.Print(prompt)
	scanner :=bufio.NewScanner(os.Stdin)
if scanner.Scan(){
	return scanner.Text()
}
if err:= scanner.Err();err!=nil{
	fmt.Println("invalid error")
}
	return ""
}

type dual interface{
	Save()error
	Display()
}

func outPuttable(data dual)error{
	data.Display()
	err:= data.Save()
	if err!=nil{
		fmt.Println("Saving the data failed")
		return  err
	}
	fmt.Println("Saving the data succeeded")
	return nil
}

func getNoteData()(string,string){
	title:= getInputs("Note Title: ")
	content := getInputs("Note Content: ")
	return title,content
}


func main() {
	title,content := getNoteData()
	todoText := getInputs("Todo texts: ")
	userTodo,err:= todo.New(todoText)
	if err!=nil{
		fmt.Println(err)
		return
	} 
	err = outPuttable(userTodo)
	if err!=nil{
		return
	}

	userNote,err := note.New(title,content)
	if err != nil {
	fmt.Println(err)
	return 
}
	err = outPuttable(userNote)
	if err!=nil{
		return
	}
}
