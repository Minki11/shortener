package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	}

	method := os.Getenv("JWT_METHOD")
	if method == "" {
		method = "HS256"
	}
	

	// hs256
	if method == "HS256" {
		secretKey := []byte(os.Getenv("JWT_SECRET"))
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		return token.SignedString(secretKey)
	}

	//rs256
	if method == "RS256" {
		privateKeyBytes, err := os.ReadFile("private.pem")
		if err != nil {
			return "", errors.New("Error read file private.pem")
		}

		privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyBytes)  
		if err != nil {
			return "", errors.New("Error private.pem")
		}

		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		return token.SignedString(privateKey)
	}

	return "", errors.New("Error method JWT")
}

func ParseToken(tokenString string) (int, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() == "HS256" {
			return []byte(os.Getenv("JWT_SECRET")), nil
		}

		if t.Method.Alg() == "RS256" {
			publicKeyBytes, err := os.ReadFile("public.pem")
			if err != nil {
				return "", errors.New("Error read public.pem")
			}
			return jwt.ParseRSAPublicKeyFromPEM(publicKeyBytes)
		}

		return "", errors.New("Error method JWT")
	}, jwt.WithValidMethods([]string{"RS256", "HS256"}))

	if err != nil || !token.Valid {
		return 0, errors.New("not valid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("Error read claims")
	}

	userIDfloat, ok := claims["user_id"].(float64)
	if !ok {
		return -1, errors.New("Not found user id")
	}

	return int(userIDfloat), nil
}
