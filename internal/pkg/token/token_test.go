package token

import (
	"errors"
	"testing"
	"time"
)

func TestGenerateAndParse(t *testing.T) {
	secret := []byte("test-secret")
	raw, err := Generate(secret, 42, time.Hour)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	claims, err := Parse(secret, raw)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.Sub != 42 {
		t.Fatalf("Sub = %d, want 42", claims.Sub)
	}
	if claims.Exp <= claims.Iat {
		t.Fatalf("Exp should be after Iat")
	}
}

func TestParseRejectsWrongSignature(t *testing.T) {
	raw, err := Generate([]byte("one"), 1, time.Hour)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if _, err := Parse([]byte("two"), raw); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Parse() error = %v, want ErrInvalid", err)
	}
}
