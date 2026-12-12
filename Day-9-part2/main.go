package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/note-app/note"
	"example.com/note-app/todo"
)
var scanner = bufio.NewScanner(os.Stdin)

type saver interface{
	Save()error
}

//interface embedding
type outputtable interface{
	saver
	Display()
}

func SaveData(data saver)error{
	err := data.Save()
	if err != nil {
		fmt.Println("Saving the data failed")
		return err
	}
	fmt.Println("Saving the data succeeded")
	return nil
}


func outputData(data outputtable)error{
	data.Display()
	return SaveData(data)
}
func process(data outputtable) {
	if err := outputData(data); err != nil {
		fmt.Printf("Operation failed %v\n", err)
		os.Exit(1)
	}
}
func handleErr(err error) {
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}



func getInputs(prompt string) string {
	fmt.Print(prompt)
	if scanner.Scan(){
		return scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		fmt.Print("Error", err)
	}
	return ""

}

func getMultipleLinesInput(prompt string)string{
	fmt.Print(prompt)
	var lines []string
	for scanner.Scan(){
		line := strings.TrimSpace(scanner.Text())
		if line ==""{
			break
		}
		lines = append(lines, line)
	}
	if err:=scanner.Err();err!=nil{
		fmt.Println("input error: ", err)
		return ""
	}
	return strings.Join(lines,"\n")
}
func getNoteData() (string, string) {
	title := getInputs("Note title: ")

	content := getMultipleLinesInput("Note content:")
	return title, content
}



func main() {
	title,content := getNoteData()
	todoText := getMultipleLinesInput("Enter Todo: ")

	// todo define
	userTodo, err := todo.New(todoText)
	handleErr(err)
	process(userTodo)

	// note define
	userNote,err := note.New(title,content)
	handleErr(err)
	process(userNote)

}