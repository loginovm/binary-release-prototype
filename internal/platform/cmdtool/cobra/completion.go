package cobra

import (
	"bytes"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool"
	"github.com/loginovm/binary-release-prototype/internal/platform/consterr"
)

const (
	bashCompletionGuard = "if ! type -t _get_comp_words_by_ref >/dev/null 2>/dev/null ; then\n    return\nfi\n"
	errUnsupportedShell = consterr.Error("unsupported shell")
)

type shellCompleter struct {
	cmd *cobra.Command
}

func (s shellCompleter) WriteCompletion(shell string, w io.Writer, includeDesc bool) error {
	root := s.cmd.Root()
	switch shell {
	case cmdtool.ShellBash:
		return genBashCompletion(root, w, includeDesc)
	case cmdtool.ShellZsh:
		if includeDesc {
			return root.GenZshCompletion(w)
		}
		return root.GenZshCompletionNoDesc(w)
	case cmdtool.ShellFish:
		return root.GenFishCompletion(w, includeDesc)
	case cmdtool.ShellPowerShell:
		if includeDesc {
			return root.GenPowerShellCompletionWithDesc(w)
		}
		return root.GenPowerShellCompletion(w)
	default:
		return fmt.Errorf("%w: %q", errUnsupportedShell, shell)
	}
}

func genBashCompletion(root *cobra.Command, w io.Writer, includeDesc bool) error {
	var buf bytes.Buffer
	if err := root.GenBashCompletionV2(&buf, includeDesc); err != nil {
		return err
	}
	if _, err := io.WriteString(w, bashCompletionGuard); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}
