package utils

import (
	"crypto/rand"
	"math/big"
)

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

func GenerateShortCode(length int) (string, error) {
	code := make([]byte, length)

	alphabetLen := big.NewInt(int64(len(alphabet)))

	for i := range code {
		num, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			return "", err
		}

		code[i] = alphabet[num.Int64()]
	}

	return string(code), nil
}