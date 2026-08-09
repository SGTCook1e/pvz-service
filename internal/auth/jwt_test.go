package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	token, err := GenerateToken("employee")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if token == "" {
		t.Fatal("want no empty token")
	}
	role, err := ParseToken(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if role != "employee" {
		t.Fatalf("want employee got %q", role)
	}
}

func TestGenerateTokenNoSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	if _, err := GenerateToken("employee"); err == nil {
		t.Fatal("want error without secret")
	}
}

func TestParseTokenInvalid(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	valid, _ := GenerateToken("employee")
	tampered := valid[:len(valid)-2] + "xx"
	if _, err := ParseToken(tampered); err == nil {
		t.Error("want error for tampered token")
	}

	c := jwt.MapClaims{"role": "employee", "exp": time.Now().Add(time.Hour).Unix()}
	hs384, _ := jwt.NewWithClaims(jwt.SigningMethodHS384, c).SignedString([]byte("test-secret"))
	if _, err := ParseToken(hs384); err == nil {
		t.Error("want error for HS384 token")
	}

	expired, _ := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{"role": "employee", "exp": time.Now().Add(-time.Hour).Unix()}).SignedString([]byte("test-secret"))
	if _, err := ParseToken(expired); err == nil {
		t.Error("want error fo expired token")
	}

	noRole, _ := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{"exp": time.Now().Add(time.Hour).Unix()}).SignedString([]byte("test-secret"))
	if _, err := ParseToken(noRole); err == nil {
		t.Error("want error for token without role")
	}
}
