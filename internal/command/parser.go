package command

import (
	"errors"
	"strings"
)

func Parse(input string) (Command, error) {

	input = strings.TrimSpace(input)
	tokens := strings.Fields(input)

	if len(tokens) == 0 {
		return Command{}, errors.New("empty command")
	}

	cmdType := strings.ToUpper(tokens[0])

	switch cmdType {
	case "SET":

		if len(tokens) != 3 {
			return Command{}, errors.New("SET requires key and value")
		}

		return Command{Type: CommandSet, Key: tokens[1], Value: tokens[2]}, nil
	case "GET":
		if len(tokens) != 2 {
			return Command{}, errors.New("GET requires key")
		}
		return Command{Type: CommandGet, Key: tokens[1]}, nil
	case "DELETE":
		if len(tokens) != 2 {
			return Command{}, errors.New("DELETE requires key")
		}
		return Command{Type: CommandDelete, Key: tokens[1]}, nil
	case "EXIT":
		if len(tokens) != 1 {
			return Command{}, errors.New("EXIT takes no arguments")
		}
		return Command{Type: CommandExit}, nil
	default:
		return Command{}, errors.New("Unknown command")

	}

}
