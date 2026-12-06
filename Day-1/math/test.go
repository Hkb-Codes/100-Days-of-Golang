package main

import "fmt"

func Add(a, b int) int {
	return a + b
}

func main() {
	var a int = 1000
	var b float64 = 1.0
	c := 5

	res := int(float64(a) + b)
	final := Add(res, c)
	fmt.Println(final)
}
