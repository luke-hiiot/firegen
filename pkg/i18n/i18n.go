package i18n

import (
	"os"
	"strings"
)

var IsChineseSystem bool

func init() {
	DetectLanguage()
}

func DetectLanguage() {
	lang := strings.ToLower(os.Getenv("LANG"))
	if strings.Contains(lang, "zh") || strings.Contains(lang, "cn") ||
		strings.Contains(lang, "chinese") {
		IsChineseSystem = true
	}
}

func GetLocalizedString(en, zh string) string {
	if IsChineseSystem {
		return zh
	}
	return en
}