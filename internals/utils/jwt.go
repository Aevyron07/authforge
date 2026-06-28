package utils

import (
	"os"
	"time"
	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userId int64, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userId,
		"email": email,
		"exp": time.Now().Add(
			24 * time.Hour,
		).Unix(),
	}

	token:= jwt.NewWithClaims(jwt.SigningMethodHS256,claims)

	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func ValidateToken(token string) (*jwt.Token,error){
	return jwt.Parse(
		token,
		func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		},)
}