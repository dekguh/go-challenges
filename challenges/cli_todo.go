package challenges

import (
	"flag"
	"fmt"
	"os"
)

var todoList []string

func addTodo(task string) {
	todoList = append(todoList, task)
	fmt.Println("Task added: ", task)
}

func listTodo() {
	fmt.Println("Todo List: ")
	fmt.Println(todoList)
	for _, task := range todoList {
		fmt.Println(task)
	}
}

func CliTodo() {
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)

	addTask := addCmd.String("task", "", "Enter the task of the todo")
	listTask := listCmd.Bool("all", false, "List all tasks")

	flag.Parse()

	if len(os.Args) < 2 {
		fmt.Println("Usage: [add | list] [-task] [-all]")
		return
	}

	fmt.Println(os.Args[1])

	switch os.Args[1] {
	case "add":
		addCmd.Parse(os.Args[2:])
		addTodo(*addTask)
	case "list":
		listCmd.Parse(os.Args[2:])
		if *listTask == true {
			listTodo()
		}
	default:
		fmt.Println("Usage: [add | list] [-task] [-all]")
	}
}
