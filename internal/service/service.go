package service

import (
	"strings"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)



func Autodetect(text string) string {
	if strings.Contains(text, ".") && strings.Contains(text, "-") {
		return morse.ToText(text)
	}
	return morse.ToMorse(text)
}
