package shortener

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
)

const (
	alphabet      = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLength    = 8
	entropyBits   = 48
	minCustomLen  = 5
	maxCustomLen  = 16
)

var (
	ErrCodeExists    = errors.New("short code already exists")
	ErrInvalidLength = errors.New("invalid short code length")
)

type Generator struct{}

func NewGenerator() *Generator {
	return &Generator{}
}

func (g *Generator) Generate(existsFunc func(string) bool) (string, error) {
	for attempts := 0; attempts < 10; attempts++ {
		code, err := g.generateCode()
		if err != nil {
			return "", err
		}

		if !existsFunc(code) {
			return code, nil
		}
	}

	return "", ErrCodeExists
}

func (g *Generator) generateCode() (string, error) {
	bytesNeeded := (entropyBits + 7) / 8
	bytes := make([]byte, bytesNeeded)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	encoded := base64.RawURLEncoding.EncodeToString(bytes)

	result := strings.Builder{}
	for i := 0; i < codeLength && i < len(encoded); i++ {
		char := encoded[i]
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			result.WriteByte(char)
		} else {
			idx := int(char) % len(alphabet)
			result.WriteByte(alphabet[idx])
		}
	}

	return result.String(), nil
}

func (g *Generator) ValidateShortCode(code string) error {
	if len(code) < minCustomLen || len(code) > maxCustomLen {
		return ErrInvalidLength
	}

	for _, c := range code {
		if !strings.ContainsRune(alphabet, c) {
			return ErrInvalidLength
		}
	}

	return nil
}
