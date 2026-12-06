package main

import (
	"fmt"
	"math"
)

const inflamationRate = 2.5

func updateValue(text string) float64 {
	var value float64
	fmt.Println(text)
	fmt.Scan(&value)
	return value
}

func main() {
	investmentAmount := updateValue("Investment Amount: ")
	expectedAmount := updateValue("Expected Return Rate: ")
	years := updateValue("Years: ")

	futureValue, realFutureValue := calcFutureValue(investmentAmount, expectedAmount, years)
	formattedFv := fmt.Sprintf("Future Value %.2f\n", futureValue)
	fmt.Println(formattedFv)
	formattedRfv := fmt.Sprintf("Real Future Value %.2f\n", realFutureValue)
	fmt.Println(formattedRfv)
}

func calcFutureValue(investmentAmount, expectedAmount, years float64) (fv, rfv float64) {
	fv = investmentAmount * math.Pow(1+expectedAmount/100, years)
	rfv = fv / math.Pow(1+inflamationRate/100, years)
	return
}
