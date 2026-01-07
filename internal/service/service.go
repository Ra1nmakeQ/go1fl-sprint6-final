package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(data string) (string, error) {
	if data == "" {
		return "", errors.New("пустой вход")
	}

	s := strings.TrimSpace(strings.ToLower(data))

	if strings.ContainsAny(s, ".-") {
		return morse.ToText(s), nil
	}

	if strings.ContainsAny(s, "абвгдеёжзийклмнопрстуфхцчшщъыьэюя") {
		return morse.ToMorse(s), nil
	}

	return "", errors.New("Неизвестный формат")
}
