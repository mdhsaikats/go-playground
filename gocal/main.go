package main

import (
	"errors"
	"fmt"
)

func addNumber(a, b float64) float64 { return a + b }
func subNumber(a, b float64) float64 { return a - b }
func mulNumber(a, b float64) float64 { return a * b }

func divNumber(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

func main() {
	for {
		var op string
		fmt.Println("\nEnter your option:")
		fmt.Println("1. Add\n2. Sub\n3. Mul\n4. Div\n5. Exit")
		fmt.Scan(&op)

		if op == "5" {
			fmt.Println("Exiting...")
			return
		}

		if op != "1" && op != "2" && op != "3" && op != "4" {
			fmt.Println("Invalid option.")
			continue
		}

		var a, b float64
		fmt.Println("Enter your number 1:")
		fmt.Scan(&a)
		fmt.Println("Enter your number 2:")
		fmt.Scan(&b)

		switch op {
		case "1":
			fmt.Println("Result:", addNumber(a, b))
		case "2":
			fmt.Println("Result:", subNumber(a, b))
		case "3":
			fmt.Println("Result:", mulNumber(a, b))
		case "4":
			res, err := divNumber(a, b)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Result:", res)
			}
		}
	}
}
