package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"assajeeb.com/todo-app/internal/todo"
)

func ShowTodoList(arg ...any) {
	var allTodo []todo.Todo
	if len(arg) == 0 {
		allTodo = todo.ReadCSVFile(true, nil)

	} else {
		id, ok := arg[0].(string)
		value, err := strconv.ParseInt(id, 10, 64)

		if err == nil && ok {

			allTodo = todo.ReadCSVFile(false, int(value))
		} else {
			allTodo = todo.ReadCSVFile(false, arg...)
		}
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	defer w.Flush()

	fmt.Fprint(w, "ID\tTitle\tDescription\tComplete\tDue\tCreate\tModify\n")

	for _, tododata := range allTodo {
		id := fmt.Sprintf("%v\t%v\t%v\t%v\t%v\t%v\t%v\n", tododata.Id, strings.ReplaceAll(tododata.Title, "\n", " "), strings.ReplaceAll(tododata.Description, "\n", " "), tododata.Status, tododata.DueTime.Local(), tododata.CreatedTime.Local(), tododata.ModifiedTime.Local())

		fmt.Fprint(w, id)
	}

}
