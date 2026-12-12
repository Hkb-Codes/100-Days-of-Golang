package main

import (
	"bufio"
	"fmt"
	"os"

	"example.com/note/note"
)

// func getInputs(prompt string) string {
// 	fmt.Printf("%v", prompt)

// 	reader:=bufio.NewReader(os.Stdin)
// 	text, err := reader.ReadString('\n')
// 	if err!=nil{
// 		return ""
// 	}
// 	text = strings.TrimSuffix(text,"\n")
// 	text = strings.TrimSuffix(text,"\r")

// 	return text
// }


func getData(prompt string)string{
	fmt.Printf("%v", prompt)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan(){
		return scanner.Text()
	}
	if err:=scanner.Err();err!=nil{
		fmt.Println("input error")
	}
	return ""
}

func getNoteData()(string,string){
	title := getData("Note Titlt: ")
	content := getData("Note Content: ")
	return title,content
}


func main() {
	title,content := getNoteData()

appNote, err := 	note.New(title,content)
if err != nil {
	fmt.Println(err)
	return 
}
appNote.Display()
err = appNote.Save()
if err != nil {
  fmt.Println("Saving the note failed")
  return
}
fmt.Println("Saving the note succeeded!")
}
