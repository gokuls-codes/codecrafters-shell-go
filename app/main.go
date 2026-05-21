package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	// TODO: Uncomment the code below to pass the first stage
	for true {

		fmt.Print("$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')

		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input: ", err)
			os.Exit(1)
		}

		if command == "exit\n" {
			os.Exit(0)
		}

		if strings.HasPrefix(command, "echo") {
			fmt.Print(command[5:])
		} else if strings.HasPrefix(command, "type") {
			args := command[5 : len(command)-1]
			if args == "exit" || args == "type" || args == "echo" {
				fmt.Printf("%s is a shell builtin\n", args)
			} else if path, _ := exec.LookPath(args); path != "" {
				fmt.Printf("%s is %s\n", args, path)
			} else {
				fmt.Printf("%s: not found\n", args)
			}
		} else {
			fmt.Printf("%s: command not found\n", command[:len(command)-1])
		}
	}
}
