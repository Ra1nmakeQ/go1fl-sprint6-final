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
	if strings.ContainsAny(data, "абвгдеёжзийклмнопрстуфхцчшщъыьэюяabcdefghijklmnopqrstuvwxyz0123456789") {
		return morse.ToMorse(s), nil
	}
	cleaned := strings.ReplaceAll(data, " ", "")
	if strings.ContainsAny(cleaned, ".-") && !strings.ContainsAny(cleaned, "абвгдеёжзийклмнопрстуфхцчшщъыьэюяabcdefghijklmnopqrstuvwxyz0123456789") {
		return morse.ToText(s), nil
	}
	return "", errors.New("Неизвестный формат данных")
}
