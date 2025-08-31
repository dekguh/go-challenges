package challenges

import "fmt"

func MyName() {
	var name string
	fmt.Println("Enter your name: ")
	fmt.Scanln(&name)

	fmt.Printf("hello %s", name)
}
