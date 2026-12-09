package localized

import "fmt"

type CompletionTexts struct {
	CommandShort string
	CommandLong  string
	Bash         CommandText
	Zsh          CommandText
	Fish         CommandText
	PowerShell   CommandText
}

func Completion(lang Language, appName string) CompletionTexts {
	switch lang {
	case LanguageRussian:
		return CompletionTexts{
			CommandShort: "Сгенерировать скрипт автодополнения для выбранной оболочки",
			CommandLong: fmt.Sprintf(
				`Сгенерировать скрипт автодополнения для %[1]s для указанной оболочки.
Изучите описание соответствующей подкоманды, чтобы узнать, как подключить сгенерированный скрипт.
`,
				appName,
			),
			Bash: CommandText{
				Short: "Сгенерировать скрипт автодополнения для bash",
				Long: fmt.Sprintf(
					`Сгенерировать скрипт автодополнения для оболочки bash.

Скрипт зависит от пакета 'bash-completion'.
Если он ещё не установлен, установите его через менеджер пакетов вашей ОС.

Чтобы загрузить автодополнение в текущей сессии:

	source <(%[1]s completion bash)

Чтобы подключить автодополнение во всех новых сессиях, выполните один раз:

#### Linux:

	%[1]s completion bash > /etc/bash_completion.d/%[1]s

#### macOS:

	%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s

Перезапустите оболочку, чтобы изменения вступили в силу.
`,
					appName,
				),
			},
			Zsh: CommandText{
				Short: "Сгенерировать скрипт автодополнения для zsh",
				Long: fmt.Sprintf(
					`Сгенерировать скрипт автодополнения для оболочки zsh.

Если автодополнение ещё не включено в вашей среде, выполните один раз:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

Чтобы загрузить автодополнение в текущей сессии:

	source <(%[1]s completion zsh)

Чтобы подключить автодополнение во всех новых сессиях, выполните один раз:

#### Linux:

	%[1]s completion zsh > "${fpath[1]}/_%[1]s"

#### macOS:

	%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s

Перезапустите оболочку, чтобы изменения вступили в силу.
`,
					appName,
				),
			},
			Fish: CommandText{
				Short: "Сгенерировать скрипт автодополнения для fish",
				Long: fmt.Sprintf(
					`Сгенерировать скрипт автодополнения для оболочки fish.

Чтобы загрузить автодополнение в текущей сессии:

	%[1]s completion fish | source

Чтобы подключить автодополнение во всех новых сессиях, выполните один раз:

	%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish

Перезапустите оболочку, чтобы изменения вступили в силу.
`,
					appName,
				),
			},
			PowerShell: CommandText{
				Short: "Сгенерировать скрипт автодополнения для PowerShell",
				Long: fmt.Sprintf(
					`Сгенерировать скрипт автодополнения для PowerShell.

Чтобы загрузить автодополнение в текущей сессии:

	%[1]s completion powershell | Out-String | Invoke-Expression

Чтобы подключить автодополнение во всех новых сессиях, добавьте вывод команды выше
в ваш профиль PowerShell.
`,
					appName,
				),
			},
		}
	default:
		return CompletionTexts{
			CommandShort: "Generate the autocompletion script for the specified shell",
			CommandLong: fmt.Sprintf(
				"Generate the autocompletion script for %[1]s for the specified shell.\nSee each sub-command's help for details on how to use the generated script.\n",
				appName,
			),
			Bash: CommandText{
				Short: "Generate the autocompletion script for bash",
				Long: fmt.Sprintf(
					`Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(%[1]s completion bash)

To load completions for every new session, execute once:

#### Linux:

	%[1]s completion bash > /etc/bash_completion.d/%[1]s

#### macOS:

	%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s

You will need to start a new shell for this setup to take effect.
`,
					appName,
				),
			},
			Zsh: CommandText{
				Short: "Generate the autocompletion script for zsh",
				Long: fmt.Sprintf(
					`Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(%[1]s completion zsh)

To load completions for every new session, execute once:

#### Linux:

	%[1]s completion zsh > "${fpath[1]}/_%[1]s"

#### macOS:

	%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s

You will need to start a new shell for this setup to take effect.
`,
					appName,
				),
			},
			Fish: CommandText{
				Short: "Generate the autocompletion script for fish",
				Long: fmt.Sprintf(
					`Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	%[1]s completion fish | source

To load completions for every new session, execute once:

	%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish

You will need to start a new shell for this setup to take effect.
`,
					appName,
				),
			},
			PowerShell: CommandText{
				Short: "Generate the autocompletion script for powershell",
				Long: fmt.Sprintf(
					`Generate the autocompletion script for powershell.

To load completions in your current shell session:

	%[1]s completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
in your powershell profile.
`,
					appName,
				),
			},
		}
	}
}
