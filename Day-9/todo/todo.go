package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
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
	jsonData,err := json.Marshal(t.Text)
	if err!=nil{
		return err
	}
		return os.WriteFile(filename,jsonData,0644)
}