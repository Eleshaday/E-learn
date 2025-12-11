package random

import (
	"crypto/rand"
	"fmt"
)

// NumericOTP generates a zero-padded numeric OTP of the desired length.
func NumericOTP(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length must be positive")
	}

	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	digits := make([]byte, length)
	for i, b := range bytes {
		digits[i] = byte('0' + (int(b) % 10))
	}
	return string(digits), nil
}
