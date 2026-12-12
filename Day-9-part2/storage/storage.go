package storage

import (
	"encoding/json"
	"os"
)

func SaveFile(fileName string, data any) error {
	jsonData, err := json.MarshalIndent(data,""," ")
	if err!=nil{
		return err
	}
	return os.WriteFile(fileName,jsonData,0644)
}