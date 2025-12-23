package cmd

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"assajeeb.com/todo-app/internal/todo"
)

func DoneTodo(arg ...string) {

	switch len(arg) {
	case 0:
		err := donethelastTodo()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("successfully updated done")
	case 1:
		id, err := strconv.ParseInt(arg[0], 10, 64)
		if err != nil {
			fmt.Println("You should provide number")
			return
		}

		err = doneTheIdTodo(int(id))
		if err == nil {
			fmt.Println("Successfully updated done ", "id: ", id)
			return
		}
		fmt.Println(err)

	}
}

func donethelastTodo() error {
	todoList := todo.ReadCSVFile(true, 0)

	sort.Slice(todoList, func(i, j int) bool {
		return todoList[i].CreatedTime.After(todoList[j].CreatedTime)
	})
	return process(todoList[0])
}
func doneTheIdTodo(id int) error {
	todoList := todo.ReadCSVFile(false, id)
	return process(todoList[0])
}
func process(data todo.Todo) error {
	data.ModifiedTime = time.Now()
	data.Status = true
	return data.Update()

}
