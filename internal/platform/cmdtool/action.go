package cmdtool

type Action struct {
	// BindFlags function describes flags for parsing.
	BindFlags BindFlagsFunc

	// Run function executed after OnParsed.
	Run RunFunc

	// OnParsed executed after flag parsing and before Run.
	OnParsed OnParsedFunc

	// OnDone executed after Run.
	OnDone OnDoneFunc
}

// Action constructor with flag parsing.
func RunAction(x Runner) Action {
	return Action{
		Run:       x.Run,
		BindFlags: x.BindFlags,
	}
}

// Action constructor for primitive function calls.
func SimpleRun(x RunFunc) Action {
	return Action{
		Run: x,
	}
}
