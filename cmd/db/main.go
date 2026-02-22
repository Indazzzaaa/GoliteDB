package main

import (
	"bufio"
	"fmt"
	"golitedb/internal/command"
	"golitedb/internal/memtable"
	"golitedb/internal/wal"
	"os"
)

func main() {

	fmt.Println("goliteDB started")

	mt := memtable.New()

	walPath := "data/wal.log"

	w, err := wal.New(walPath)
	if err != nil {
		fmt.Println("failed to open WAL:", err)
		return

	}

	err = w.Replay(func(record string) error {
		cmd, err := command.Parse(record)
		if err != nil {
			return err
		}

		switch cmd.Type {
		case command.CommandSet:
			mt.Set(cmd.Key, cmd.Value)
		case command.CommandDelete:
			mt.Delete(cmd.Key)
		}

		return nil
	})

	if err != nil {
		fmt.Println("WAL replay failed:", err)
		return
	}

	fmt.Println("WAL replay complete")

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
			{
				record := fmt.Sprintf("SET %s %s", cmd.Key, cmd.Value)

				if err := w.Append(record); err != nil {
					fmt.Println("wal append error:", err)
					continue
				}

				if err := w.Sync(); err != nil {
					fmt.Println("wal sync error:", err)
					continue
				}

				mt.Set(cmd.Key, cmd.Value)
				fmt.Println("OK")

			}

		case command.CommandGet:
			val, ok := mt.Get(cmd.Key)
			if !ok {
				fmt.Println("(Not-Found)")
			} else {
				fmt.Println(val)
			}

		case command.CommandDelete:
			{
				record := fmt.Sprintf("DELETE %s", cmd.Key)

				if err := w.Append(record); err != nil {
					fmt.Println("wal append error:", err)
					continue
				}

				if err := w.Sync(); err != nil {
					fmt.Println("wal sync error:", err)
					continue
				}

				mt.Delete(cmd.Key)
				fmt.Println("OK")
			}

		}

	}
}
