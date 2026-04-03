package api

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const tokenCookieName = "token"

func passwordDigest(pass string) string {
	sum := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(sum[:])
}

func createJWT(pass string) (string, error) {
	claims := jwt.MapClaims{
		"pwd": passwordDigest(pass),
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(8 * time.Hour).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(pass))
}

func validateJWT(tokenString, pass string) (bool, error) {
	if tokenString == "" {
		return false, errors.New("empty token")
	}

	t, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(pass), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return false, err
	}
	if !t.Valid {
		return false, errors.New("invalid token")
	}

	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return false, errors.New("invalid claims")
	}

	// проверяем, что токен выпущен под текущий пароль
	got, _ := claims["pwd"].(string)
	if got == "" || got != passwordDigest(pass) {
		return false, errors.New("password mismatch")
	}

	// exp проверяется парсером, но оставим дополнительную явную проверку как страховку
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return false, errors.New("expired")
		}
	}

	return true, nil
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			var tokenString string
			cookie, err := r.Cookie(tokenCookieName)
			if err == nil {
				tokenString = cookie.Value
			}

			valid, _ := validateJWT(tokenString, pass)
			if !valid {
				http.Error(w, "Authentification required", http.StatusUnauthorized)
				return
			}
		}
		next(w, r)
	})
}

