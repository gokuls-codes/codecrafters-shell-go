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

	reader := bufio.NewReader(os.Stdin)
	for true {

		fmt.Print("$ ")
		command, err := reader.ReadString('\n')
		command = strings.TrimSpace(command)
		fields := strings.Fields(command)

		if len(fields[0]) == 0 {
			os.Exit(0)
		}

		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input: ", err)
			os.Exit(1)
		}

		if strings.HasPrefix(fields[0], "exit") {
			os.Exit(0)
		} else if strings.HasPrefix(fields[0], "echo") {
			fmt.Println(command[5:])
		} else if strings.HasPrefix(fields[0], "pwd") {
			wd, err := os.Getwd()
			if err != nil {
				fmt.Println("Error getting current working directory: ", err)
			}
			fmt.Println(wd)
		} else if strings.HasPrefix(fields[0], "type") {
			handleType(strings.TrimSpace(fields[1]))
		} else if _, err := exec.LookPath(fields[0]); err == nil {
			cmd := exec.Command(fields[0], fields[1:]...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		} else {
			fmt.Println(command + ": command not found")
		}
	}
}

func handleType(command string) {
	if command == "echo" || command == "type" || command == "exit" || command == "pwd" {
		fmt.Printf("%s is a shell builtin\n", command)
		return
	}

	if path, err := exec.LookPath(command); err == nil {
		fmt.Printf("%s is %s\n", command, path)
		return
	}

	fmt.Printf("%s: not found\n", command)
}
