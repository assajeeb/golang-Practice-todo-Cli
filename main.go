package main

import (
	"os"

	"assajeeb.com/todo-app/cmd"
)

func main() {
	arg := os.Args
	cmd.ProcessArg(arg)

}
