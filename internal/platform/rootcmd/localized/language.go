package localized

type Language int

const (
	LanguageEnglish Language = iota
	LanguageRussian
)

const DefaultLanguage = LanguageEnglish

type CommandText struct {
	Short string
	Long  string
}
