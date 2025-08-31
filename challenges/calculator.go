package challenges

import "fmt"

type Calculator[T int] struct {
	pt1      T
	pt2      T
	operator string
}

func Calculate() {
	var calculator Calculator[int]
	var result int
	fmt.Println("Enter the first number: ")
	fmt.Scanln(&calculator.pt1)
	fmt.Println("Enter the second number: ")
	fmt.Scanln(&calculator.pt2)
	fmt.Println("Enter the operator: ")
	fmt.Scanln(&calculator.operator)

	switch calculator.operator {
	case "+":
		result = calculator.pt1 + calculator.pt2
	case "-":
		result = calculator.pt1 - calculator.pt2
	case "*":
		result = calculator.pt1 * calculator.pt2
	case "/":
		result = calculator.pt1 / calculator.pt2
	}

	fmt.Println("Result: ", result)
}
