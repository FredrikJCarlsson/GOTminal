package main

import (
	"bufio"
	"fmt"
	"go-terminal-app/utils"
	"os"
	"strings"
)

func main() {
	fmt.Println("Welcome to Go Terminal App!")
	fmt.Println("==========================")

	for {
		showMenu()
		choice := getUserInput("Enter your choice: ")

		switch choice {
		case "1":
			utils.ShowCurrentTime()
		case "2":
			utils.ShowSystemInfo()
		case "3":
			name := getUserInput("Enter your name: ")
			utils.GreetUser(name)
		case "4":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}

		fmt.Println()
	}
}

func showMenu() {
	fmt.Println("\nAvailable options:")
	fmt.Println("1. Show current time")
	fmt.Println("2. Show system info")
	fmt.Println("3. Greet user")
	fmt.Println("4. Exit")
}

func getUserInput(prompt string) string {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return ""
	}
	return strings.TrimSpace(input)
}
