package fileops

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func WriteBalanceToFile(fileName string, data float64) error {

	balanceTxt := fmt.Sprint(data)
	return os.WriteFile(fileName, []byte(balanceTxt), 0644)
}

func GetFloatFromFile(fileName string) (float64, error) {
	n, err := os.ReadFile(fileName)
	if err != nil {
		return 1000, errors.New("Failed to find balance file")
	}
	balanceTxt := string(n)
	parseBalance, err := strconv.ParseFloat(balanceTxt, 64)
	if err != nil {
		return 1000, errors.New("failed to parse stored balance file")
	}
	return parseBalance, nil
}
/*
Multiple Packages in Same Folder: Not allowed in Go. Each package must be in its own subfolder.
Package Subfolder: Create a subfolder for each package, named after the package (e.g., fileops for a package named fileops).
File Naming: Files within the package folder can have any name; they don’t need to match the package name.
Main Package: Typically resides in the root or its own subfolder (e.g., main). Each main package represents an executable program.


*/