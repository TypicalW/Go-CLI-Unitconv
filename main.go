package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"unitconv/internal/unitconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: unitconv <init|help>")
		return
	}

	command := os.Args[1]

	switch command {
	case "init":
		startSession()

	case "help":
		showHelp()

	case "exit":
		fmt.Println("UnitConv is not running.")

	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Use 'unitconv help' to see available commands.")
	}
}

func startSession() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Welcome to UnitConv!")
	fmt.Println("Type 'exit' at any prompt to quit.")
	fmt.Println("--------------------------------")

	for {
		// Read numerical value.
		fmt.Print("\nEnter value: ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())

		if strings.EqualFold(input, "exit") {
			break
		}

		value, err := strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Println("Error: invalid numerical value.")
			continue
		}

		// Read source unit.
		fmt.Print("Source unit: ")

		if !scanner.Scan() {
			break
		}

		from := strings.ToLower(strings.TrimSpace(scanner.Text()))

		if from == "exit" {
			break
		}

		// Read destination unit.
		fmt.Print("Destination unit: ")

		if !scanner.Scan() {
			break
		}

		to := strings.ToLower(strings.TrimSpace(scanner.Text()))

		if to == "exit" {
			break
		}

		// Perform conversion.
		result, err := unitconv.Convert(value, from, to)

		if err != nil {
			switch {
			case errors.Is(err, unitconv.ErrUnknownUnit):
				fmt.Println("Error: unsupported unit. Use 'help' to see supported units.")

			case errors.Is(err, unitconv.ErrIncompatibleUnits):
				fmt.Println("Error: cannot convert between these unit categories.")

			default:
				fmt.Printf("Error: %v\n", err)
			}

			continue
		}

		fmt.Printf("Result: %g %s = %.6f %s\n", value, from, result, to)
	}

	fmt.Println("\nExiting UnitConv...")
}

func showHelp() {
	fmt.Println("UnitConv - Command Line Unit Converter")
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  unitconv init    Start interactive conversion mode")
	fmt.Println("  unitconv help    Display this help message")
	fmt.Println()
	fmt.Println("Supported units:")

	categories := []string{"length", "mass"}

	for _, category := range categories {
		fmt.Printf("\n%s:\n", strings.ToUpper(category))

		for symbol, unit := range unitconv.Units {
			if unit.Category == category {
				fmt.Printf("  %-8s %s\n", symbol, unit.Name)
			}
		}
	}

	fmt.Println("\nDuring an interactive session, enter 'exit' to quit.")
}
