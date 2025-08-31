package challenges

import "fmt"

type Student struct {
	Name  string
	Class string
	Age   int
}

func StudentList() {
	students := map[int]Student{}
	var studentCount int
	fmt.Println("Enter the number of students: ")
	fmt.Scanln(&studentCount)

	for i := 0; i < studentCount; i++ {
		var name string
		var class string
		var age int

		fmt.Println("Enter the name of the student: ")
		fmt.Scanln(&name)
		fmt.Println("Enter the class of the student: ")
		fmt.Scanln(&class)
		fmt.Println("Enter the age of the student: ")
		fmt.Scanln(&age)

		students[i] = Student{
			Name:  name,
			Class: class,
			Age:   age,
		}
	}

	fmt.Println(students)
}
