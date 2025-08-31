package challenges

import (
	"fmt"
)

func OddCal(isOdd, isEven chan bool, isFinish chan bool, limit int) {
	for i := 1; i <= limit; i += 2 {
		<-isOdd
		fmt.Printf("Odd: %d\n", i)
		if i+1 <= limit {
			isEven <- true
		}
	}

	isFinish <- true
}

func EvenCal(isOdd, isEven chan bool, isFinish chan bool, limit int) {
	for i := 2; i <= limit; i += 2 {
		<-isEven
		fmt.Printf("Even: %d\n", i)
		if i+1 <= limit {
			isOdd <- true
		}
	}

	isFinish <- true
}

func PrintNumber() {
	const limit = 10
	isOdd := make(chan bool)
	isEven := make(chan bool)
	isFinish := make(chan bool)

	go OddCal(isOdd, isEven, isFinish, limit)
	go EvenCal(isOdd, isEven, isFinish, limit)

	isOdd <- true

	<-isFinish
	<-isFinish
	close(isFinish)
	fmt.Println("Done")
}
