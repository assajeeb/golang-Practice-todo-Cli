package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"assajeeb.com/todo-app/internal/todo"
)

func CreateTodoProcess(arg []string) {

	if len(arg) == 1 {
		createTodayTodo()
	} else {
		createTodoWithDateTime(arg[1], arg[2])
	}

}

func createTodayTodo() {
	reader := bufio.NewScanner(os.Stdin)

	var title string
	var descriptions []string
	fmt.Println("Title: ")
	reader.Scan()
	title = reader.Text()
	fmt.Println("Description: ")

	for reader.Scan() {
		lines := reader.Text()
		if lines == "" {
			break
		}
		descriptions = append(descriptions, lines)

	}

	new := todo.New(title, strings.Join(descriptions, "\n"))

	err := new.Save()

	if err != nil {
		fmt.Print(err)
	}
	fmt.Println("Successfully created todo with id: ", new.Id, " due time ", new.DueTime.Local())

}

func createTodoWithDateTime(time, date string) {}
