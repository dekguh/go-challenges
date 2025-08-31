package challenges

import "fmt"

func OddEven() {
	var number int
	fmt.Println("Enter a number: ")
	fmt.Scanln(&number)

	if number%2 == 0 {
		fmt.Printf("%d Is Even", number)
	} else {
		fmt.Printf("%d Is Odd", number)
	}
}
