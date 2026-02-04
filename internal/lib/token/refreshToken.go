package token

import (
	"crypto/rand"
	"encoding/base64"
)

func RefreshToken() (string, error) {

	b := make([]byte, 128)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	plain := base64.RawURLEncoding.EncodeToString(b)

	return plain, nil

}
