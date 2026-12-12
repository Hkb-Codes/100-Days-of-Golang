package todo

import (
	"errors"
	"fmt"

	"example.com/note-app/storage"
)

type Todo struct {
	Text string `json:"text"`
}

func New(content string) (*Todo, error) {

	if content == "" {
		return nil, errors.New("invalid inputs")
	}


	return &Todo{
		Text: content,
	}, nil
}


func (t*Todo)Display(){
	fmt.Println(t.Text)
}

func (t*Todo) Save()error{
	filename := "todo.json"
	return storage.SaveFile(filename,t)
}