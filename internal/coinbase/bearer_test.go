package coinbase

import (
	"strings"
	"testing"
)

const (
	testKeyName    = "test-key"
	testHost       = "api.coinbase.com"
	testPath       = "/api/v3/brokerage/accounts"
	testMethod     = "GET"
	validKeySecret = `-----BEGIN EC PRIVATE KEY-----
MHcCAQEEIHM9BZ5GejqiZqrW8kBKpwmmvLn0WyPybp/xElXt/bYXoAoGCCqGSM49
AwEHoUQDQgAEFM6FQsx3l7nYfwhX1HqyOdXEzmR1VQ/35DZk3q7RNIQxWNGEo2iq
5A7SFk2eQlv95a7XNl3YC8S6j/KpVBJd0Q==
-----END EC PRIVATE KEY-----`
)

func TestCreateBearer_ValidInput(t *testing.T) {
	token, err := CreateBearer(testKeyName, validKeySecret, testMethod, testHost, testPath)
	if err != nil {
		t.Fatalf("CreateBearer() unexpected error = %v", err)
	}

	parts := strings.Split(token, ".")

	if len(parts) != 3 {
		t.Errorf("CreateBearer() invalid token format, got %v parts, want 3", len(parts))
	}
}

func TestCreateBearer_EmptySecret(t *testing.T) {
	_, err := CreateBearer(testKeyName, "", testMethod, testHost, testPath)
	if err == nil {
		t.Error("CreateBearer() expected error with empty key secret, got nil")
	}
}

func TestCreateBearer_InvalidPEMFormat(t *testing.T) {
	_, err := CreateBearer(testKeyName, "invalid-key-secret", testMethod, testHost, testPath)
	if err == nil {
		t.Error("CreateBearer() expected error with invalid PEM format, got nil")
	}
}

func TestCreateBearer_InvalidECKey(t *testing.T) {
	invalidECKey := `-----BEGIN EC PRIVATE KEY-----
MHcCAQEEIHM9invalidkeydatathatshouldnotwork1234567890abcdefghijklmnop
AwEHoUQDQgAEFM6FQsx3l7nYfwhX1HqyOdXEzmR1VQ/35DZk3q7RNIQxWNGEo2iq
-----END EC PRIVATE KEY-----`

	_, err := CreateBearer(testKeyName, invalidECKey, testMethod, testHost, testPath)
	if err == nil {
		t.Error("CreateBearer() expected error with invalid EC key data, got nil")
	}
}
