package main

import "fmt"

func getUserInput(inf string) float64 {
	uInput := 0.0
	fmt.Print(inf)
	fmt.Scan(&uInput)
	return uInput
}

func calculateFinancials(revenue, expense, taxRate float64) (float64, float64, float64) {
	ebt := revenue - expense
	profit := ebt * (1 - taxRate/100)
	ratio := ebt / profit
	return ebt, profit, ratio
}

func main() {
	revenue := getUserInput("Revenue: ")
	expense := getUserInput("Expense: ")
	taxRate := getUserInput("TaxRate: ")

	rev, exp, tax := calculateFinancials(revenue, expense, taxRate)

	fmt.Printf("%.1f\n", rev)
	fmt.Printf("%.1f\n", exp)
	fmt.Printf("%.3f\n", tax)
}
