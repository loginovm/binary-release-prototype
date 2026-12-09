package localized

func Version(lang Language) CommandText {
	switch lang {
	case LanguageRussian:
		return CommandText{
			Short: "Вывести версию утилиты",
			Long:  "Вывести версию утилиты",
		}
	default:
		return CommandText{
			Short: "Print application version",
			Long:  "Print application version",
		}
	}
}
