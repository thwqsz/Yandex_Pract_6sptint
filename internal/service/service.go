package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Translate(s string) (news string) {
	if strings.Count(s, " ")+strings.Count(s, "-")+strings.Count(s, ".") == len(s) {
		return morse.ToText(s)
	}
	return morse.ToMorse(s)
}
