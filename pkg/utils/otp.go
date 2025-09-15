package utils

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
)

// GenerateOTP creates a random 6-digit number.
func GenerateOTP() (string, error) {
	b := make([]byte, 4)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	// Using a modulo operator to ensure the number is within 6 digits (0-999999)
	otp := (int(b[0])<<24 | int(b[1])<<16 | int(b[2])<<8 | int(b[3])) % 1000000
	return fmt.Sprintf("%06d", otp), nil
}

// --- NEW FUNCTION STARTS HERE ---

// HashOTP creates an HMAC-SHA256 hash of the OTP using a secret key.
func HashOTP(otp string, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(otp))
	return hex.EncodeToString(h.Sum(nil))
}
