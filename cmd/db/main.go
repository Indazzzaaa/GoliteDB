package main

import (
	"bufio"
	"fmt"
	"golitedb/internal/command"
	"golitedb/internal/memtable"
	"os"
)

func main() {

	fmt.Println("goliteDB started")

	mt := memtable.New()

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

		switch cmd.Type {
		case command.CommandSet:
			mt.Set(cmd.Key, cmd.Value)
			fmt.Println("OK")
		case command.CommandGet:
			val, ok := mt.Get(cmd.Key)
			if !ok {
				fmt.Println("(Not-Found)")
			} else {
				fmt.Println(val)
			}

		case command.CommandDelete:
			mt.Delete(cmd.Key)
			fmt.Println("OK")

		}

	}
}
