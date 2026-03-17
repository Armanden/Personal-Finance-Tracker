package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Init
func main() {
	user := askName()
	greet(user)

	fmt.Println("Welcome to Personal Finance Tracker")

	balance := getBalance()
	fmt.Println("Your current balance is:", balance)

	income := getIncome()
	fmt.Println("Your income is:", income)

	expensesList, totalExpenses := getCategorizedExpenses()
	fmt.Println("Total expenses:", totalExpenses)
	printCategorySummary(expensesList)

	newBalance := calculateNewBalance(balance, income, totalExpenses)
	fmt.Println("Your new balance is:", newBalance)
}

// Has no absolute value ngl
func askName() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Hello! Please enter your name: ")

	name, _ := reader.ReadString('\n')
	return strings.TrimSpace(name)
}

func greet(user string) {
	fmt.Printf("Hello, %s!\n", user)
}

func getBalance() int {
	fmt.Print("Enter your Initial balance: ")
	return readInt()
}

func getIncome() int {
	fmt.Print("Enter income: ")
	return readInt()
}

// for adding types of expenses
type Expense struct {
	Category string
	Amount   int
}

func getCategorizedExpenses() ([]Expense, int) {
	var expenses []Expense
	total := 0

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter expenses in format: Category Amount")
	fmt.Println("Type 'done' when finished")

	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "done" {
			break
		}

		// need fix as it breaks with words like fast food
		parts := strings.Split(input, " ")

		if len(parts) != 2 {
			fmt.Println("Invalid format. Use: Category Amount")
			continue
		}

		category := parts[0]
		amount, err := strconv.Atoi(parts[1])

		if err != nil {
			fmt.Println("Invalid number")
			continue
		}

		expenses = append(expenses, Expense{
			Category: category,
			Amount:   amount,
		})

		total += amount
	}

	return expenses, total
}

func printCategorySummary(expenses []Expense) {
	categoryTotals := make(map[string]int)

	for _, e := range expenses {
		categoryTotals[e.Category] += e.Amount
	}

	fmt.Println("\nSpending by category:")
	for category, total := range categoryTotals {
		fmt.Printf("%s: %d\n", category, total)
	}
}

func readInt() int {
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	value, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("Invalid number, try again.")
		return readInt()
	}
	return value
}

func calculateNewBalance(balance, income, expenses int) int {
	return balance + income - expenses
}
