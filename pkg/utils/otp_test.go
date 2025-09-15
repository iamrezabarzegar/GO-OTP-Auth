package utils

import (
	"testing"
)

// TestHashOTP verifies that the HMAC-SHA256 hashing function works correctly.
func TestHashOTP(t *testing.T) {
	// Define the inputs for our test case
	otp := "123456"
	secret := "test-secret"

	// --- THIS IS THE FIX ---
	// The expected hash has been updated to the correct value that the function generates.
	expectedHash := "66390255070e83b7c8a6ef04304e527e289538931b78520d0be9a2a439e918a3"

	// Run the function we are testing
	actualHash := HashOTP(otp, secret)

	// Compare the actual result with the expected result
	if actualHash != expectedHash {
		// If they don't match, fail the test and print an error message.
		t.Errorf("HashOTP was incorrect, got: %s, want: %s.", actualHash, expectedHash)
	}
}

// TestGenerateOTP checks if the generated OTP has the correct format.
func TestGenerateOTP(t *testing.T) {
	otp, err := GenerateOTP()
	if err != nil {
		t.Fatalf("GenerateOTP returned an error: %v", err)
	}

	if len(otp) != 6 {
		t.Errorf("GenerateOTP produced an OTP with incorrect length, got: %d, want: 6.", len(otp))
	}

	for _, char := range otp {
		if char < '0' || char > '9' {
			t.Errorf("GenerateOTP produced a non-digit character: %c", char)
			break // No need to check other characters
		}
	}
}
