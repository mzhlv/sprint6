package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("empty input")
	}

	isMorse := true
	for _, r := range trimmed {
		if r == '.' || r == '-' || r == '/' || unicode.IsSpace(r) {
			continue
		}
		isMorse = false
		break
	}

	if isMorse {
		res := morse.ToText(trimmed)
		if strings.TrimSpace(res) == "" {
			return "", errors.New("failed to convert Morse to text")
		}
		return res, nil
	}

	res := morse.ToMorse(trimmed)
	if strings.TrimSpace(res) == "" {
		return "", errors.New("failed to convert text to Morse")
	}
	return res, nil
}
