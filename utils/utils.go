package utils

import (
	"fmt"
	"os"
	"time"
)

// ShowCurrentTime displays the current date and time
func ShowCurrentTime() {
	now := time.Now()
	fmt.Printf("Current time: %s\n", now.Format("2006-01-02 15:04:05"))
}

// ShowSystemInfo displays basic system information
func ShowSystemInfo() {
	hostname, err := os.Hostname()
	if err != nil {
		fmt.Println("Error getting hostname:", err)
		return
	}

	fmt.Printf("Hostname: %s\n", hostname)
	fmt.Printf("Current working directory: %s\n", getCurrentDir())
}

// GreetUser displays a personalized greeting
func GreetUser(name string) {
	if name == "" {
		name = "Anonymous"
	}
	fmt.Printf("Hello, %s! Welcome to the Go Terminal App!\n", name)
}

// getCurrentDir returns the current working directory
func getCurrentDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "Error getting directory"
	}
	return dir
}
