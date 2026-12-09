package localized

func Update(lang Language) CommandText {
	switch lang {
	case LanguageRussian:
		return CommandText{
			Short: "Обновить утилиту до последней версии",
			Long:  "Обновить утилиту до последней версии",
		}
	default:
		return CommandText{
			Short: "Update app to a new version",
			Long:  "Update app to a new version",
		}
	}
}
