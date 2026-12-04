package services

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"library-management-api/internal/models"
)

const testSecret = "test-secret-key-with-at-least-32-characters"

func TestTokenGenerateAndParse(t *testing.T) {
	tm := NewTokenManager(testSecret, time.Hour)
	token, expiresAt, err := tm.Generate(&models.User{ID: 7, Role: models.RoleAdmin})
	if err != nil {
		t.Fatalf("токен жасау қатесі: %v", err)
	}
	if time.Until(expiresAt) <= 0 {
		t.Fatalf("expiresAt болашақта болуы керек")
	}
	claims, err := tm.Parse(token)
	if err != nil {
		t.Fatalf("токен жарамды болуы керек: %v", err)
	}
	if claims.UserID != 7 || claims.Role != models.RoleAdmin || claims.Subject != "7" {
		t.Fatalf("claims қате: %+v", claims)
	}
}

func TestTokenExpired(t *testing.T) {
	tm := NewTokenManager(testSecret, time.Minute)
	token, _, err := tm.GenerateAt(&models.User{ID: 1, Role: models.RoleUser}, time.Now().Add(-2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = tm.Parse(token)
	assertAppError(t, err, http.StatusUnauthorized, "TOKEN_EXPIRED")
}

func TestTokenInvalid(t *testing.T) {
	tm := NewTokenManager(testSecret, time.Hour)
	other := NewTokenManager("another-secret-key-with-at-least-32-chars", time.Hour)
	foreign, _, _ := other.Generate(&models.User{ID: 1, Role: models.RoleAdmin})

	token, _, _ := tm.Generate(&models.User{ID: 1, Role: models.RoleUser})
	parts := strings.Split(token, ".")
	tampered := parts[0] + "." + parts[1] + "x." + parts[2]

	for _, tok := range []string{"", "abc.def.ghi", foreign, tampered} {
		_, err := tm.Parse(tok)
		assertAppError(t, err, http.StatusUnauthorized, "TOKEN_INVALID")
	}
}

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("Secret123")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "Secret123" || !strings.HasPrefix(hash, "$2a$") {
		t.Fatalf("құпиясөз bcrypt хеші түрінде сақталуы керек: %s", hash)
	}
	if !CheckPassword(hash, "Secret123") || CheckPassword(hash, "Wrong123") {
		t.Fatalf("bcrypt тексерісі қате жұмыс істейді")
	}
}
