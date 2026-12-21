package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(data string) (string, error) {
	str := strings.TrimSpace(data)
	if str == "" {
		return "", errors.New("пустые данные, нечего конвертировать")
	}

	rest := strings.Trim(str, ".- \n\r\t")
	if rest == "" {
		res := morse.ToText(str)
		return res, nil
	}

	res := morse.ToMorse(str)
	return res, nil
}
