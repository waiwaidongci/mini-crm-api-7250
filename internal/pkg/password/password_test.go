package password

import "testing"

func TestHashAndVerify(t *testing.T) {
	hash, err := Hash("password123")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !Verify(hash, "password123") {
		t.Fatal("Verify() = false for correct password")
	}
	if Verify(hash, "wrong-password") {
		t.Fatal("Verify() = true for wrong password")
	}
}
