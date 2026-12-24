// Command hello is a test CLI for the binary release prototype.
//
// Version, update and the update check come from the platform rootcmd:
// the releaser sets rootcmd.Version, DownloadURL, AppName and StorageType
// at build time, so `hello version` and `hello update` work as in other
// platform CLIs.
package main

import (
	"context"
	"fmt"

	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool"
	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool/cobra"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd"
)

func main() {
	cobra.Main(rootcmd.NewRootCommand(
		cmdtool.Command{
			Use:   "hello",
			Short: "Test CLI for the binary release prototype",
			SubCommands: []cmdtool.Command{
				greetCMD(),
			},
		},
		rootcmd.CMDOptions{
			WithUpdate:      true,
			WithVersion:     true,
			WithCheckUpdate: true,
		},
	))
}

func greetCMD() cmdtool.Command {
	return cmdtool.Command{
		Use:   "greet",
		Short: "Print a greeting and the build-time rootcmd variables",
		Action: cmdtool.SimpleRun(func(ctx context.Context, _ []string) error {
			_, err := fmt.Fprintf(cmdtool.Output(ctx),
				"Hello from %s %s!!!!\nDownloadURL: %s\nStorageType: %s\n",
				rootcmd.AppName, rootcmd.Version, rootcmd.DownloadURL, rootcmd.StorageType)

			return err
		}),
	}
}
