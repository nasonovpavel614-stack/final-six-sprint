package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// ErrEmptyInput is returned when an empty string is passed to Convert.
var ErrEmptyInput = errors.New("empty input")

// Convert automatically detects whether the input is Morse code or plain text
// and converts it to the opposite representation.
//
// If the input looks like Morse code (it consists only of dots, dashes and
// whitespace), it will be converted to text.
// Otherwise the input is treated as text and converted to Morse code.
func Convert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", ErrEmptyInput
	}

	isMorse := true
	for _, r := range trimmed {
		switch r {
		case '.', '-':
			// valid Morse characters
		default:
			// allow any whitespace characters
			if !strings.ContainsRune(" \t\r\n", r) {
				isMorse = false
				break
			}
		}
	}

	if isMorse {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}

