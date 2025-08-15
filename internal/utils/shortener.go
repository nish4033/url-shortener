package utils

import (
	"crypto/sha1"
	"encoding/base64"
)

func GenerateShortURL(input string) string {
	hash := sha1.Sum([]byte(input))
	return base64.URLEncoding.EncodeToString(hash[:])[:8]
}
