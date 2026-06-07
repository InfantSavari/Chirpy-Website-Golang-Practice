package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func CheckPasswordHash(password, hash string) (bool, error) {
	result, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}
	return result, nil
}

func GetBearerToken(header http.Header) (string, error) {
	bearer := header.Get("Authorization")

	if bearer == "" {
		return "", errors.New("no header found")
	}

	prefix := "Bearer "

	if !strings.HasPrefix(bearer, prefix) {
		return "", errors.New("no bearer found")
	}

	token := strings.TrimSpace(strings.TrimPrefix(bearer, prefix))

	if token == "" {
		return "", errors.New("invalid token")
	}
	return token, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.RegisteredClaims{
			Issuer:    "chirpy-access",
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
			Subject:   userID.String(),
		},
	)

	signedToken, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&jwt.RegisteredClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(tokenSecret), nil
		},
	)

	if err != nil || !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return uuid.Nil, fmt.Errorf("invalid claims")
	}

	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, err
	}

	return id, nil
}

func MakeRefreshToken() string {
	data := make([]byte, 32)

	rand.Read(data)

	return hex.EncodeToString(data)
}

func GetAPI(headers http.Header) (string, error) {
	rawAPI := headers.Get("Authorization")

	ProcessedAPI := strings.TrimSpace(strings.TrimPrefix(rawAPI, "ApiKey"))

	if ProcessedAPI == "" {
		return "", errors.New("Empty api")
	}

	return ProcessedAPI, nil
}
