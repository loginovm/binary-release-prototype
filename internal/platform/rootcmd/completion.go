package rootcmd

import (
	"context"
	"fmt"

	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool"
	"github.com/loginovm/binary-release-prototype/internal/platform/consterr"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/localized"
)

const (
	completionCommandName   = "completion"
	noDescriptionsFlag      = "no-descriptions"
	noDescriptionsFlagUsage = "disable completion descriptions"
	errNoArguments          = consterr.Error("command accepts no arguments")
	errNoShellCompleter     = consterr.Error("completion must run under a CLI backend")
)

type completionRunner struct {
	shell      string
	noDescFlag bool
}

func (r *completionRunner) BindFlags(fs cmdtool.FlagSet) {
	fs.BoolVar(&r.noDescFlag, noDescriptionsFlag, false, noDescriptionsFlagUsage)
}

func (r *completionRunner) Run(ctx context.Context, args []string) error {
	if len(args) > 0 {
		return cmdtool.ShowUsage(fmt.Errorf("%s %w", completionCommandName+" "+r.shell, errNoArguments))
	}

	comp := cmdtool.ShellCompleterFromContext(ctx)
	if comp == nil {
		return fmt.Errorf("%s %s: %w", completionCommandName, r.shell, errNoShellCompleter)
	}

	includeDesc := !r.noDescFlag
	return comp.WriteCompletion(r.shell, cmdtool.Output(ctx), includeDesc)
}

func CompletionCMD(root *cmdtool.Command, lang Language) cmdtool.Command {
	appName := root.Name()
	texts := localized.Completion(lang, appName)

	return cmdtool.Command{
		Use:   completionCommandName,
		Short: texts.CommandShort,
		Long:  texts.CommandLong,
		SubCommands: []cmdtool.Command{
			newCompletionCommand(cmdtool.ShellBash, texts.Bash),
			newCompletionCommand(cmdtool.ShellZsh, texts.Zsh),
			newCompletionCommand(cmdtool.ShellFish, texts.Fish),
			newCompletionCommand(cmdtool.ShellPowerShell, texts.PowerShell),
		},
		Group: root.HelpCompletionGroup,
	}
}

func newCompletionCommand(shell string, text localized.CommandText) cmdtool.Command {
	return cmdtool.Command{
		Use:    shell,
		Short:  text.Short,
		Long:   text.Long,
		Action: cmdtool.RunAction(&completionRunner{shell: shell}),
	}
}
