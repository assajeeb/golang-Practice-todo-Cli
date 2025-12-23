package cmd

import "assajeeb.com/todo-app/help"

func ProcessArg(arg []string) {
	if len(arg) < 2 {
		help.ShowHelpParameters()
		return
	}

	switch arg[1] {
	case "--h", "help":
		help.ShowHelpParameters()
	case "--create":
		justCreate := arg[1:]
		CreateTodoProcess(justCreate)
	case "--list":
		if len(arg) == 2 {
			ShowTodoList()
		} else if len(arg) == 3 {
			ShowTodoList(arg[2])
		} else {
			ShowTodoList(arg[2], arg[3])

		}

	case "--modify":
		ModifyTodo(arg[2:]...)

	case "--remove":
		RemoveTodo(arg[2:]...)
	case "--done":
		DoneTodo(arg[2:]...)

	}

}
