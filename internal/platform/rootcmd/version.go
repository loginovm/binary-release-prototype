package rootcmd

import (
	"context"
	"fmt"

	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/localized"
)

func VersionCMD() cmdtool.Command {
	return LocalizedVersionCMD(DefaultLanguage)
}

func LocalizedVersionCMD(lang Language) cmdtool.Command {
	texts := localized.Version(lang)

	return cmdtool.Command{
		Use:   "version",
		Short: texts.Short,
		Long:  texts.Long,
		Action: cmdtool.SimpleRun(func(ctx context.Context, _ []string) error {
			_, err := fmt.Fprintln(cmdtool.Output(ctx), Version)

			return err
		}),
	}
}
