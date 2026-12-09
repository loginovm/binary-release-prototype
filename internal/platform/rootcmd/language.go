package rootcmd

import "github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/localized"

// Language re-exports localized.Language
type Language = localized.Language

const (
	LanguageEnglish = localized.LanguageEnglish
	LanguageRussian = localized.LanguageRussian
)

const DefaultLanguage = localized.DefaultLanguage
