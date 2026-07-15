package utils

import (
	"testing"
	"time"
)

func TestPasswordHashing(t *testing.T) {
	password := "SecurePass123!"
	
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	if hash == password {
		t.Errorf("hash should not match plain password")
	}

	if !CheckPasswordHash(password, hash) {
		t.Errorf("password verification should succeed")
	}

	if CheckPasswordHash("wrong_password", hash) {
		t.Errorf("password verification should fail for incorrect password")
	}
}

func TestSHA256Hashing(t *testing.T) {
	data := "123456"
	expectedHash := "8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92"

	hash := GenerateSHA256Hash(data)
	if hash != expectedHash {
		t.Errorf("expected hash %s, got %s", expectedHash, hash)
	}
}

func TestGenerateRandomOTP(t *testing.T) {
	otp, err := GenerateRandomOTP()
	if err != nil {
		t.Fatalf("failed to generate OTP: %v", err)
	}

	if len(otp) != 6 {
		t.Errorf("expected OTP length 6, got %d", len(otp))
	}

	for _, char := range otp {
		if char < '0' || char > '9' {
			t.Errorf("OTP should only contain numeric digits, found %c", char)
		}
	}
}

func TestGenerateRandomToken(t *testing.T) {
	token, err := GenerateRandomToken()
	if err != nil {
		t.Fatalf("failed to generate random token: %v", err)
	}

	// 32 bytes represented in hex should be 64 characters long
	if len(token) != 64 {
		t.Errorf("expected token length 64, got %d", len(token))
	}
}

func TestJWTTokenSigningAndVerification(t *testing.T) {
	secret := "my_test_secret_key"
	uuid := "a4f89d5f-9726-47b2-bdcf-884c6efcf05c"
	name := "John Doe"
	phone := "9876543210"
	email := "john@example.com"
	duration := 5 * time.Minute

	token, err := GenerateJWT(uuid, name, phone, email, secret, duration)
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	claims, err := VerifyJWT(token, secret)
	if err != nil {
		t.Fatalf("failed to verify JWT: %v", err)
	}

	if claims.UserUUID != uuid {
		t.Errorf("expected UUID %s, got %s", uuid, claims.UserUUID)
	}
	if claims.FullName != name {
		t.Errorf("expected Name %s, got %s", name, claims.FullName)
	}
	if claims.PhoneNumber != phone {
		t.Errorf("expected Phone %s, got %s", phone, claims.PhoneNumber)
	}
	if claims.Email != email {
		t.Errorf("expected Email %s, got %s", email, claims.Email)
	}

	// Verify with wrong secret
	_, err = VerifyJWT(token, "wrong_secret")
	if err == nil {
		t.Errorf("verification should fail with incorrect secret key")
	}
}
