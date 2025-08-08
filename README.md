# Go Terminal App

A simple terminal application written in Go that demonstrates basic functionality.

## Features

- Interactive menu system
- Current time display
- System information display
- User greeting functionality
- Clean exit option

## Project Structure

```
go-terminal-app/
├── main.go          # Main application entry point
├── utils/
│   └── utils.go     # Utility functions
├── go.mod           # Go module file
└── README.md        # This file
```

## How to Run

1. Make sure you have Go installed on your system
2. Navigate to the project directory
3. Run the application:

```bash
go run .
```

Or build and run:

```bash
go build -o terminal-app
./terminal-app
```

## How to Extend

### Adding New Menu Options

1. Add a new case in the `main()` function's switch statement
2. Create corresponding functions in `utils/utils.go`
3. Update the `showMenu()` function to display the new option

### Adding New Utility Functions

1. Create new functions in `utils/utils.go`
2. Export them by capitalizing the first letter
3. Import and use them in `main.go`

## Example Usage

```
Welcome to Go Terminal App!
==========================

Available options:
1. Show current time
2. Show system info
3. Greet user
4. Exit
Enter your choice: 1
Current time: 2024-01-15 20:38:45
```

## Dependencies

This project uses only Go standard library packages:
- `bufio` - for reading user input
- `fmt` - for formatted I/O
- `os` - for system operations
- `strings` - for string manipulation
- `time` - for time operations
