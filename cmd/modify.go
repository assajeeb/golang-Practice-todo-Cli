package cmd

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"assajeeb.com/todo-app/internal/todo"
)

func ModifyTodo(arg ...string) {

	switch len(arg) {

	case 0:
		err := modifythelastTodo()
		if err == nil {
			fmt.Println("Updated Successfully!")
		} else {
			fmt.Println(err)
		}
	case 1:

		id, err := strconv.ParseInt(arg[0], 10, 64)
		if err != nil {
			fmt.Println("The Id should be a number")
			return
		}
		modifytheSelectedTodo(int(id))

	}

}

func modifythelastTodo() error {
	todoList := todo.ReadCSVFile(true, 0)

	sort.Slice(todoList, func(i, j int) bool {

		return todoList[i].CreatedTime.After(todoList[j].CreatedTime)
	})
	return proccessModify(todoList[0])

}

func modifytheSelectedTodo(id int) error {
	todoList := todo.ReadCSVFile(false, id)
	return proccessModify(todoList[0])

}

func proccessModify(toModify todo.Todo) error {

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	fmt.Fprint(w, "ID\tTitle\tDescription\tComplete\tDue\tCreate\tModify\n")

	id := fmt.Sprintf("%v\t%v\t%v\t%v\t%v\t%v\t%v\n", toModify.Id, strings.ReplaceAll(toModify.Title, "\n", " "), strings.ReplaceAll(toModify.Description, "\n", " "), toModify.Status, toModify.DueTime.Local(), toModify.CreatedTime.Local(), toModify.ModifiedTime.Local())

	fmt.Fprint(w, id)
	w.Flush()
	var inputStatus string
	fmt.Println("Enter the status: (completed or incompleted)")
	fmt.Scan(&inputStatus)

	switch inputStatus {

	case "completed":
		fmt.Println("Making the status completed")
		toModify.ModifiedTime = time.Now()
		toModify.Status = true
		return toModify.Update()

	case "incompleted":
		fmt.Println("Making the status incompleted")

		toModify.ModifiedTime = time.Now()
		toModify.Status = false
		return toModify.Update()
	default:
		fmt.Println("No Changes made")
		return nil
	}

}
