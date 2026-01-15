package usecases

import (
	"crypto/rand"
	"encoding/base64"
)

// generateRefreshToken creates a random refresh token
func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
