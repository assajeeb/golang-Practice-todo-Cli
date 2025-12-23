package cmd

import (
	"fmt"
	"sort"
	"strconv"

	"assajeeb.com/todo-app/internal/todo"
)

func RemoveTodo(arg ...string) {

	switch len(arg) {
	case 0:
		err := removedTheLastTodo()
		if err != nil {
			fmt.Println("Todo Removed Successfully!")
			return
		}
		fmt.Println(err)

	case 1:
		value, err := strconv.ParseInt(arg[0], 10, 64)
		if err != nil {
			fmt.Println("You should provide a number")
			return
		}

		err = removedTheidTodo(int(value))
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("Removed todo Succeessfully! id: ", value)
	}
}

func removedTheLastTodo() error {
	todolist := todo.ReadCSVFile(true, 0)

	sort.Slice(todolist, func(i, j int) bool {

		return todolist[i].CreatedTime.After(todolist[j].CreatedTime)
	})
	fmt.Println("removeidng ", todolist[0].Id)
	return Process(todolist[0])

}
func removedTheidTodo(id int) error {
	todolist := todo.ReadCSVFile(false, id)

	return Process(todolist[0])

}

func Process(todo todo.Todo) error {
	return todo.Remove()
}
