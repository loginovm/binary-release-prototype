package cobra

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool"
	"github.com/loginovm/binary-release-prototype/internal/platform/consterr"
	"github.com/loginovm/binary-release-prototype/internal/platform/ptr"
)

func Main(root cmdtool.Command) {
	if err := MainE(root); err != nil {
		os.Exit(1)
	}
}

func MainE(root cmdtool.Command) error {
	return MainArgs(root, nil)
}

func MainArgs(root cmdtool.Command, args []string) error {
	return MainArgsContext(context.Background(), root, args)
}

func MainArgsContext(ctx context.Context, root cmdtool.Command, args []string) error {
	c := fromCommand(root, true)
	c.SetArgs(args)
	return executeContext(ctx, c)
}

func executeContext(ctx context.Context, cmd *cobra.Command) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: %v", cmdtool.ErrPanicRecovered, r)
			cmd.PrintErrln(err)
		}
	}()
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	err = cmd.ExecuteContext(ctx)
	if err != nil && !errors.Is(err, cmdtool.ErrShowHelp) {
		cmd.PrintErrln(err)
	}
	return err
}

func fromCommand(cmd cmdtool.Command, root bool) *cobra.Command {
	out := &cobra.Command{
		Use:           cmd.Use,
		Aliases:       cmd.Aliases,
		Short:         cmd.Short,
		Long:          cmd.Long,
		Hidden:        cmd.Hidden,
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	out.SetHelpFunc(helpFunc(out.HelpFunc()))

	if cmd.ArgsCompletions != nil {
		registerArgsCompletionFunc(out, cmd.ArgsCompletions)
	}

	if err := registerFlags(cmd, out, root); err != nil {
		panic(err)
	}

	a := cmd.Action
	if x := a.OnParsed; x != nil {
		preRunE := func(c *cobra.Command, _ []string) error {
			c.SetContext(contextWithIO(c))
			return x(c)
		}
		if root {
			out.PersistentPreRunE = preRunE
		} else {
			out.PreRunE = preRunE
		}
	}
	if x := a.Run; x != nil {
		out.RunE = func(c *cobra.Command, args []string) error {
			ctx := cmdtool.WithShellCompleter(contextWithCMDMetadata(contextWithCMDName(contextWithIO(c), c), c), shellCompleter{cmd: c})
			err := x(ctx, args)
			if cb := a.OnDone; cb != nil {
				err = cb(ctx, args, err)
			}

			if errors.Is(err, cmdtool.ErrShowHelp) {
				c.HelpFunc()(c, args)
			}
			if errors.As(err, &cmdtool.ShowUsageError{}) {
				err = errors.Join(err, consterr.Error(c.UsageString()))
			}

			return err
		}
	}

	registerGroups(cmd, out, root)
	registerSubCommands(cmd, out)
	registerHelpCompletionGroup(cmd, out, root)

	return out
}

func contextWithIO(c *cobra.Command) context.Context {
	ctx := c.Context()
	if !cmdtool.HasInput(ctx) {
		ctx = cmdtool.WithInput(ctx, c.InOrStdin)
	}
	if !cmdtool.HasOutput(ctx) {
		ctx = cmdtool.WithOutput(ctx, c.OutOrStdout)
	}
	if !cmdtool.HasErrOutput(ctx) {
		ctx = cmdtool.WithErrOutput(ctx, c.ErrOrStderr)
	}
	return ctx
}

func contextWithCMDName(ctx context.Context, c *cobra.Command) context.Context {
	return cmdtool.WithCMDName(ctx, c.Name())
}

func contextWithCMDMetadata(ctx context.Context, c *cobra.Command) context.Context {
	var fls []cmdtool.FlagMetadata

	c.Flags().VisitAll(func(f *pflag.Flag) {
		fl := cmdtool.FlagMetadata{
			Name:    f.Name,
			Changed: f.Changed,
		}
		fls = append(fls, fl)
	})
	args := c.Flags().Args()

	var fullName []string
	for c != nil {
		fullName = append(fullName, c.Name())
		c = c.Parent()
	}
	slices.Reverse(fullName)

	mt := cmdtool.CommandMetadata{
		Path:  fullName,
		Flags: fls,
		Args:  args,
	}
	return cmdtool.WithCMDMetadata(ctx, mt)
}

func registerGroups(cmd cmdtool.Command, out *cobra.Command, root bool) {
	if !root && !cmd.Hidden {
		out.GroupID = cmd.Group
	}

	used := usedGroups(cmd)
	for _, group := range cmd.Groups {
		if _, ok := used[group]; !ok || out.ContainsGroup(group) {
			continue
		}
		out.AddGroup(&cobra.Group{ID: group, Title: group})
	}
}

func usedGroups(cmd cmdtool.Command) map[string]struct{} {
	used := make(map[string]struct{})
	for _, sub := range cmd.SubCommands {
		if sub.Group != "" && !sub.Hidden {
			used[sub.Group] = struct{}{}
		}
	}
	return used
}

func registerHelpCompletionGroup(cmd cmdtool.Command, out *cobra.Command, root bool) {
	helpCompletionGroup := cmd.HelpCompletionGroup
	if helpCompletionGroup == "" || !root {
		return
	}

	if !out.ContainsGroup(helpCompletionGroup) {
		out.AddGroup(&cobra.Group{ID: helpCompletionGroup, Title: helpCompletionGroup})
	}
	out.SetHelpCommandGroupID(helpCompletionGroup)
	out.SetCompletionCommandGroupID(helpCompletionGroup)
}

func registerArgsCompletionFunc(cmd *cobra.Command, fc cmdtool.ArgsCompletionFunc) {
	cmd.ValidArgsFunction = func(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		xs, directive := fc(args, toComplete)
		return xs, cobra.ShellCompDirective(directive)
	}
}

func registerFlags(cmd cmdtool.Command, out *cobra.Command, root bool) error {
	if bind := cmd.Action.BindFlags; bind != nil {
		var flags *pflag.FlagSet
		if root {
			flags = out.PersistentFlags()
		} else {
			flags = out.Flags()
		}
		bind(WrapFlagSet(flags))
		for _, flag := range cmd.HiddenFlags {
			if err := flags.MarkHidden(flag); err != nil {
				return fmt.Errorf("mark flag %q hidden: %w", flag, err)
			}
		}
	}
	for _, fc := range cmd.FlagCompletions {
		registerFlagCompletionFunc(out, fc)
	}

	return nil
}

func registerFlagCompletionFunc(cmd *cobra.Command, fc cmdtool.FlagCompletion) {
	fn := func(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		xs, directive := fc.Func(args, toComplete)
		return xs, cobra.ShellCompDirective(directive)
	}
	if err := cmd.RegisterFlagCompletionFunc(fc.Flag, fn); err != nil {
		cmd.PrintErrf("Failed to register flag completion for %q: %v\n", fc.Flag, err)
	}
}

func registerSubCommands(cmd cmdtool.Command, out *cobra.Command) {
	for _, sub := range cmd.SubCommands {
		if cmdOnDone := cmd.Action.OnDone; cmdOnDone != nil {
			if subOnDone := sub.Action.OnDone; subOnDone != nil {
				sub.Action.OnDone = func(ctx context.Context, args []string, err error) error {
					err = errors.Join(err, subOnDone(ctx, args, err))
					return errors.Join(err, cmdOnDone(ctx, args, err))
				}
			} else {
				sub.Action.OnDone = cmdOnDone
			}
		}

		subCommand := fromCommand(sub, false)
		out.AddCommand(subCommand)
		if group := sub.Group; !sub.Hidden && group != "" && !out.ContainsGroup(group) {
			out.AddGroup(&cobra.Group{ID: group, Title: group})
		}
	}
}

func helpFunc(help func(*cobra.Command, []string)) func(*cobra.Command, []string) {
	return func(cmd *cobra.Command, args []string) {
		help(commandWithGroupedSubcommands(cmd), args)
	}
}

// commandWithGroupedSubcommands prepares command list for help message using this algorithm:
// - commands that have aliases have their name concatenated with their aliases using '|' separator.
// - commands that are some other command's aliases are removed.
//
// for example:
// mws compute virtual-machine (aliases: vm)
// mws compute image (aliases: img, images)
// mws compute img
// mws compute vm
//
// will lead to following help for mws compute:
//
//	virtual-machine|vm
//	image|img|images
func commandWithGroupedSubcommands(cmd *cobra.Command) *cobra.Command {
	aliases := map[string]struct{}{}
	for _, c := range cmd.Commands() {
		for _, alias := range c.Aliases {
			aliases[alias] = struct{}{}
		}
	}

	clone := ptr.Clone(cmd)
	for _, c := range clone.Commands() {
		clone.RemoveCommand(c)
		if _, ok := aliases[c.Name()]; ok {
			continue
		}

		newCmd := ptr.Clone(c)
		newCmd.Use = newCmd.Name()
		for _, alias := range newCmd.Aliases {
			newCmd.Use += "|" + alias
		}
		clone.AddCommand(newCmd)
	}
	return clone
}
