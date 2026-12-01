package auth

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	password := "correct horse battery staple"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}

	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}

	valid, err := VerifyPassword(password, hash)
	if err != nil {
		t.Fatalf("VerifyPassword returned an error: %v", err)
	}

	if !valid {
		t.Fatal("correct password was rejected")
	}
}

func TestVerifyWrongPassword(t *testing.T) {
	hash, err := HashPassword("correct password")
	if err != nil {
		t.Fatalf("HashPassword returned an error: %v", err)
	}

	valid, err := VerifyPassword("wrong password", hash)
	if err != nil {
		t.Fatalf("VerifyPassword returned an error: %v", err)
	}

	if valid {
		t.Fatal("incorrect password was accepted")
	}
}

func TestHashesUseDifferentSalts(t *testing.T) {
	password := "same password"

	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash1 == hash2 {
		t.Fatal("identical passwords produced identical hashes")
	}
}

func TestRejectMalformedHash(t *testing.T) {
	_, err := VerifyPassword("password", "not a valid hash")
	if err == nil {
		t.Fatal("expected an error for malformed hash")
	}
}

func TestRejectPasswordTooLong(t *testing.T) {
	password := strings.Repeat("a", maxPasswordBytes+1)

	_, err := HashPassword(password)
	if err != ErrPasswordTooLong {
		t.Fatalf("expected ErrPasswordTooLong, got %v", err)
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "password too short",
			password: "short",
			wantErr:  true,
		},
		{
			name:     "password exactly minimum length",
			password: strings.Repeat("a", MinPasswordLength),
			wantErr:  false,
		},
		{
			name:     "password longer than minimum",
			password: strings.Repeat("a", MinPasswordLength+1),
			wantErr:  false,
		},
		{
			name:     "password exactly maximum length",
			password: strings.Repeat("a", MaxPasswordLength),
			wantErr:  false,
		},
		{
			name:     "password longer than maximum",
			password: strings.Repeat("a", MaxPasswordLength+1),
			wantErr:  true,
		},

		{
			name:     "unicode password",
			password: strings.Repeat("ä", MinPasswordLength),
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)

			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePassword() error = %v, wantErr %v",
					err, tt.wantErr)
			}
		})
	}
}

func TestGenerateSessionToken(t *testing.T) {
	token := GenerateSessionToken()

	if token == "" {
		t.Fatal("expected a session token, got empty string")
	}

	decodedToken, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatalf("failed to decode session token: %v", err)
	}

	if len(decodedToken) != sessionTokenSize {
		t.Errorf("expected token to contain %d bytes, got %d",
			sessionTokenSize, len(decodedToken))
	}

	expectedLength := base64.RawURLEncoding.EncodedLen(sessionTokenSize)

	if len(token) != expectedLength {
		t.Errorf("expected encoded token length %d, got %d",
			expectedLength, len(token))
	}
}

func TestGenerateSessionTokenProducesDifferentTokens(t *testing.T) {
	token1 := GenerateSessionToken()
	token2 := GenerateSessionToken()

	if token1 == token2 {
		t.Error("expected independently generated tokens to be different")
	}
}

func TestHashSessionToken(t *testing.T) {
	token := "abc"

	expectedHash := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

	hash := HashSessionToken(token)

	if hash != expectedHash {
		t.Errorf("expected hash %q, got %q", expectedHash, hash)
	}

	if len(hash) != 64 {
		t.Errorf("expected hash length 64, got %d", len(hash))
	}
}

func TestHashSessionTokenReproducibility(t *testing.T) {
	token := "some-session-token"

	hash1 := HashSessionToken(token)
	hash2 := HashSessionToken(token)

	if hash1 != hash2 {
		t.Error("expected identical tokens to produce identical hashes")
	}
}
