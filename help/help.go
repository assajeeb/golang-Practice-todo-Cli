package help

import "fmt"

func ShowHelpParameters() {

	helpDisplayer("--h  / help", "show Help")

	//list
	helpDisplayer("--list", "Show list")
	helpDisplayer("--list completed/incompleted", "show all completed/incomplete list")
	helpDisplayer("--list today", "Show completed and due list")
	helpDisplayer("--list completed/incompleted today", "show completed or incompleted of today")

	//create

	helpDisplayer("--create", "create a new todo for today")
	helpDisplayer("--create time date", "creates a new todo for future ( 12:20AM 12-10-2026)")

	//modify
	helpDisplayer("--modify", "modify the last added todo")
	helpDisplayer("--modify ID", "modify the given id todo")
	helpDisplayer("--modify ID time datae", "modify the date time of the id todo")
	helpDisplayer("--modify ID compelete", "modify the given id as compeleted")
	helpDisplayer("--modify ID incomplete", "modify the given id as incomplete")

	//delete or remove

	helpDisplayer("--remove", "removes the last added todo")
	helpDisplayer("--remove ID", "removes the given id todo")

	//flag

	helpDisplayer("--done", "flag the last todo as complete")
	helpDisplayer("--done id", "flag the given id todo as complete")
}

func helpDisplayer(arg, description string) {
	fmt.Println(arg, "     ", description)
}
