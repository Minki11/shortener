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
		privateKeyPath := os.Getenv("JWT_PRIVATE_KEY_PATH")
		if privateKeyPath == "" {
		    privateKeyPath = "private.pem"
		}
		privateKeyBytes, err := os.ReadFile(privateKeyPath)
		if err != nil {
			return "", errors.New("error read file private.pem")
		}

		privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyBytes)  
		if err != nil {
			return "", errors.New("error private.pem")
		}

		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		return token.SignedString(privateKey)
	}

	return "", errors.New("error method JWT")
}

func ParseToken(tokenString string) (int, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() == "HS256" {
			return []byte(os.Getenv("JWT_SECRET")), nil
		}

		if t.Method.Alg() == "RS256" {
			publicKeyPath := os.Getenv("JWT_PUBLIC_KEY_PATH")
			if publicKeyPath == "" {
			    publicKeyPath = "public.pem"
			}
			publicKeyBytes, err := os.ReadFile(publicKeyPath)
			if err != nil {
				return "", errors.New("error read public.pem")
			}
			return jwt.ParseRSAPublicKeyFromPEM(publicKeyBytes)
		}

		return "", errors.New("error method JWT")
	}, jwt.WithValidMethods([]string{"RS256", "HS256"}))

	if err != nil || !token.Valid {
		return 0, errors.New("not valid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("error read claims")
	}

	userIDfloat, ok := claims["user_id"].(float64)
	if !ok {
		return -1, errors.New("not found user id")
	}

	return int(userIDfloat), nil
}
