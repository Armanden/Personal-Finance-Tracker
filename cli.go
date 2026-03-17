// i definiatly did not make ai clean up and integrate the cli a good coder like me would never do that

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ===== DATA STRUCTURES =====

type Expense struct {
	Category string
	Amount   int
}

type Budget struct {
	Category string
	Limit    int
}

// ===== MAIN =====

func main() {
	reader := bufio.NewReader(os.Stdin)

	balance := 0
	var expenses []Expense
	budgets := make(map[string]int)

	for {
		fmt.Println("\n===== MENU =====")
		fmt.Println("1. Set Balance")
		fmt.Println("2. Add Expenses")
		fmt.Println("3. Set Budgets")
		fmt.Println("4. View Summary")
		fmt.Println("5. Exit")
		fmt.Print("Choose: ")

		choice := readInt(reader)

		switch choice {
		case 1:
			fmt.Print("Enter starting balance: ")
			balance = readInt(reader)

		case 2:
			newExpenses := getCategorizedExpenses(reader)
			expenses = append(expenses, newExpenses...)

		case 3:
			setBudgets(reader, budgets)

		case 4:
			showSummary(balance, expenses, budgets)

		case 5:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}

// ===== INPUT HELPERS =====

func readInt(reader *bufio.Reader) int {
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	val, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("Invalid number")
		return readInt(reader)
	}
	return val
}

// ===== EXPENSE INPUT =====

func getCategorizedExpenses(reader *bufio.Reader) []Expense {
	var expenses []Expense

	fmt.Println("Enter expenses (Category Amount), type 'done' to finish:")

	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "done" {
			break
		}

		parts := strings.Fields(input)

		if len(parts) < 2 {
			fmt.Println("Invalid format")
			continue
		}

		amount, err := strconv.Atoi(parts[len(parts)-1])
		if err != nil {
			fmt.Println("Invalid number")
			continue
		}

		category := strings.Join(parts[:len(parts)-1], " ")

		expenses = append(expenses, Expense{
			Category: category,
			Amount:   amount,
		})
	}

	return expenses
}

// ===== BUDGET SYSTEM =====

func setBudgets(reader *bufio.Reader, budgets map[string]int) {
	fmt.Println("Set budgets (Category Amount), type 'done' to finish:")

	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "done" {
			break
		}

		parts := strings.Fields(input)

		if len(parts) < 2 {
			fmt.Println("Invalid format")
			continue
		}

		amount, err := strconv.Atoi(parts[len(parts)-1])
		if err != nil {
			fmt.Println("Invalid number")
			continue
		}

		category := strings.Join(parts[:len(parts)-1], " ")
		budgets[category] = amount
	}
}

// ===== SUMMARY =====

func showSummary(balance int, expenses []Expense, budgets map[string]int) {
	totalExpenses := 0
	categoryTotals := make(map[string]int)

	// Calculate totals
	for _, e := range expenses {
		totalExpenses += e.Amount
		categoryTotals[e.Category] += e.Amount
	}

	newBalance := balance - totalExpenses

	fmt.Println("\n===== SUMMARY =====")
	fmt.Println("Starting Balance:", balance)
	fmt.Println("Total Expenses:", totalExpenses)
	fmt.Println("Remaining Balance:", newBalance)

	fmt.Println("\n--- Category Breakdown ---")

	for category, total := range categoryTotals {
		percentage := float64(total) / float64(totalExpenses) * 100

		fmt.Printf("%s: %d (%.2f%%)", category, total, percentage)

		// Budget check
		if limit, exists := budgets[category]; exists {
			if total > limit {
				fmt.Printf(" ⚠ OVER BUDGET! (Limit: %d)", limit)
			} else {
				fmt.Printf(" (Budget: %d)", limit)
			}
		}

		fmt.Println()
	}
}
