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

	expenses := getMultipleExpenses()
	//	expenses := getExpenses()
	fmt.Println("Your expenses are:", expenses)

	newBalance := calculateNewBalance(balance, income, expenses)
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
	fmt.Print("Enter current balance: ")
	return readInt()
}

func getIncome() int {
	fmt.Print("Enter income: ")
	return readInt()
}

// test for multiple entries on expenses
func getMultipleExpenses() int {
	total := 0

	for {
		fmt.Print("Enter expenses line by line! (or type 0 to finish): ")
		value := readInt()

		if value == 0 {
			break
		}

		total += value
	}

	return total
}

//func getExpenses() int {
//	fmt.Print("Enter total expenses: ")
//	return readInt()
//}

// need to add a function that allows the user to input specific types
// so basicaly it reads the input as multiple lines, to clarify it puts you into a mode where the user
// can input variables or in this case expenses as (Type: int) and the function should be able to read this
// this would have to be manuely stoped by the user(as a way to do it autonomously hasn't yet come to my mind)
// by typing a specific keyword like ok,final,done and etc.
// expenses = e1 + e2 + e3 ... + en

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
