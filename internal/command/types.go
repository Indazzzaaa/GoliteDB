package command

type CommandType int

const (
	CommandSet CommandType = iota
	CommandGet
	CommandDelete
	CommandExit
)

type Command struct {
	Type  CommandType
	Key   string
	Value string
}

func (c CommandType) String() string {
	switch c {
	case CommandSet:
		return "SET"
	case CommandGet:
		return "GET"
	case CommandDelete:
		return "DELETE"
	case CommandExit:
		return "EXIT"
	default:
		return "UNKNOWN"
	}
}
