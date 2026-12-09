package cmdtool

import "context"

type cmdName struct{}
type cmdMetadata struct{}

type CommandMetadata struct {
	// Path is a command path including binary name and all subcommands.
	Path []string
	// Flags is command flag data.
	Flags []FlagMetadata
	// Args is a list of positional arguments not including flags.
	Args []string
}

type FlagMetadata struct {
	Name string
	// Changed is true when the user changed default flag value.
	Changed bool
}

// CMDName returns the name of the command.
//
// Deprecated: use CMDMetadata() and CommandMetadata.Name() instead.
func CMDName(ctx context.Context) *string {
	if ctx == nil {
		panic("nil context passed to CMDName")
	}
	if name, _ := ctx.Value(cmdName{}).(*string); name != nil {
		return name
	}
	panic("no name on context")
}

// Deprecated: use WithCMDMetadata instead.
func WithCMDName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, cmdName{}, &name)
}

func CMDMetadata(ctx context.Context) CommandMetadata {
	if ctx == nil {
		panic("nil context passed to CMDMetadata")
	}
	if mt, ok := ctx.Value(cmdMetadata{}).(CommandMetadata); ok {
		return mt
	}
	panic("no command metadata on context")
}

func WithCMDMetadata(ctx context.Context, mt CommandMetadata) context.Context {
	return context.WithValue(ctx, cmdMetadata{}, mt)
}

// Name is a last command name
func (m CommandMetadata) Name() string {
	if len(m.Path) == 0 {
		return ""
	}
	return m.Path[len(m.Path)-1]
}
