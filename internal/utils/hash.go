package utils

import (
	"crypto/sha1"
	"fmt"
)

func Sha1Hash(text string) string {
	h := sha1.New()
	h.Write([]byte(text))

	return fmt.Sprintf("%x", h.sum(nil))
}