package cmdtool

import "strings"

type Command struct {
	Action Action

	// Use is the one-line usage message.
	// Recommended syntax is as follows:
	//   [ ] identifies an optional argument. Arguments that are not enclosed in brackets are required.
	//   ... indicates that you can specify multiple values for the previous argument.
	//   |   indicates mutually exclusive information. You can use the argument to the left of the separator or the
	//       argument to the right of the separator. You cannot use both arguments in a single use of the command.
	//   { } delimits a set of mutually exclusive arguments when one of the arguments is required. If the arguments are
	//       optional, they are enclosed in brackets ([ ]).
	// Example: add [-F file | -D dir]... [-f format] profile
	Use string

	// Short is the short description shown in the 'help' output.
	Short string

	// Long is the long message shown in the 'help <this-command>' output.
	Long string

	// Aliases is an array of aliases that can be used instead of the first word in Use.
	Aliases []string

	// Hidden defines, if this command is hidden and should NOT show up in the list of available commands.
	Hidden bool

	// ArgsCompletions is an optional function that provides valid non-flag arguments for shell completion.
	ArgsCompletions ArgsCompletionFunc

	// FlagCompletions is an array of flag completion functions.
	FlagCompletions []FlagCompletion

	// HiddenFlags is an array of flags that are hidden in the help and usage
	// messages. All flags MUST be defined in the action flagset.
	HiddenFlags []string

	// SubCommands is an array of commands that nested in this command.
	SubCommands []Command

	// Group is name under which this subcommand is grouped in the 'help' output of its parent.
	Group string

	// Groups is an explicit list of group names that defines the order of groups in the 'help' output.
	// If not set, groups are derived from SubCommands. Declared groups without visible (non-hidden) subcommands are not shown in help.
	Groups []string

	// HelpCompletionGroup is name for 'help' and 'completion' group. This needs to be set only for root command.
	HelpCompletionGroup string
}

// ArgsCompletionFunc is a function to provide completion for a non-flag arguments.
type ArgsCompletionFunc func(args []string, toComplete string) ([]string, ShellCompDirective)

// FlagCompletion contains a function to provide completion for a flag.
type FlagCompletion struct {
	Flag string
	Func FlagCompletionFunc
}

// FlagCompletionFunc is a function to provide completion for a flag.
type FlagCompletionFunc func(args []string, toComplete string) ([]string, ShellCompDirective)

// Name returns the command's name: the first word in the Use line.
func (c *Command) Name() string {
	name := c.Use
	i := strings.Index(name, " ")
	if i >= 0 {
		name = name[:i]
	}
	return name
}
