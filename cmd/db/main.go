package main

import (
	"bufio"
	"fmt"
	"golitedb/internal/command"
	"os"
)

func main() {

	fmt.Println("goliteDB started")

	scanner := bufio.NewScanner(os.Stdin)

	for {

		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()

		cmd, err := command.Parse(input)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}

		if cmd.Type == command.CommandExit {
			fmt.Println("bye 👋")
			break
		}

		fmt.Printf("parsed command: %+v\n", cmd)

	}
}
