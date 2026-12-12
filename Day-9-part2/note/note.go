package note

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/note-app/storage"
)

type Note struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	CraetedAt time.Time `json:"created_at"`
}


func New(title,content string)(*Note,error){
	if title==""||content==""{
		return nil , errors.New("invalid inputs")
	}
	return &Note{
		Title: title,
		Content: content,
		CraetedAt: time.Now(),
	},nil
}


func (n*Note)Display(){
	fmt.Printf("Your note titled %v has the following content \n%v\n", n.Title,n.Content)
}

func (n*Note)Save()error{
fileName := strings.ToLower(strings.ReplaceAll(n.Title," ","_"))+".json"
return	storage.SaveFile(fileName,n)
}