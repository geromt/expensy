package main

import (
	"flag"
	"fmt"
)

func main() {
	addExpensePtr := flag.Float64("add", 0, "how much did you spend")
	dateExpensePtr := flag.String("date", "today", "date of the expense")
	descriptionPtr := flag.String("desc", "", "description of the expense")
	
	flag.Parse()

	if addExpensePtr == nil || *addExpensePtr <= 0 {
		fmt.Println("Please provide a valid expense amount using -add flag.")
		return
	}

	fmt.Printf("Expense recorded: $%.2f on %s for %s\n", *addExpensePtr, *dateExpensePtr, *descriptionPtr)
}
