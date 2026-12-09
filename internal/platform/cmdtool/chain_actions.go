package cmdtool

import "context"

// ChainActions chains a set of actions:
// - Non-nil BindFlags are called in the natural order.
// - Non-nil OnParsed are called in the natural order.
// - Non-nil OnDone are called in the reverse order.
// - Run is set to nil in the resulting Action.
// If any of the actions passed to ChainActions contain non-nil Run, it will panic.
func ChainActions(actions ...Action) Action {
	for _, action := range actions {
		if action.Run != nil {
			panic("Run must not be set for chaining actions")
		}
	}

	return Action{
		BindFlags: func(set FlagSet) {
			for _, action := range actions {
				if action.BindFlags != nil {
					action.BindFlags(set)
				}
			}
		},
		OnParsed: func(cm ContextManager) error {
			for _, action := range actions {
				if action.OnParsed != nil {
					if err := action.OnParsed(cm); err != nil {
						return err
					}
				}
			}

			return nil
		},
		OnDone: func(ctx context.Context, args []string, err error) error {
			for i := len(actions) - 1; i >= 0; i-- {
				action := actions[i]
				if action.OnDone != nil {
					err = action.OnDone(ctx, args, err)
				}
			}

			return err
		},
	}
}
