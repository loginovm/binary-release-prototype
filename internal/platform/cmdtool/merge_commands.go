package cmdtool

import (
	"maps"
	"slices"
)

func MergeCommands(commands []Command) []Command {
	if len(commands) == 0 {
		return nil
	}

	registry := make(map[string]*Command)
	for _, cmd := range commands {
		name := cmd.Name()
		if other, ok := registry[name]; ok {
			other.SubCommands = append(other.SubCommands, cmd.SubCommands...)
		} else {
			registry[name] = &cmd
		}

		registry[name].SubCommands = MergeCommands(registry[name].SubCommands)
	}

	result := make([]Command, 0, len(commands))
	for _, name := range slices.Sorted(maps.Keys(registry)) {
		result = append(result, *registry[name])
	}

	return result
}
