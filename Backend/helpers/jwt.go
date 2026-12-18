package helpers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/invon/inventory/infra"
)

func GenerateJWT(userID uint, role, sub string, expiresIn time.Time, isRefreshToken bool) (string, error) {
	secret := []byte(infra.Configurations.AccessJwtTokenSecret)
	if isRefreshToken {
		secret = []byte(infra.Configurations.RefreshJwtTokenSecret)
	}
	claims := jwt.MapClaims{
		"userId":         userID,
		"sub":            sub,
		"role":           role,
		"nbf":            time.Now().Unix(),
		"exp":            expiresIn.Unix(),
		"isRefreshToken": isRefreshToken,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func RandomToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
