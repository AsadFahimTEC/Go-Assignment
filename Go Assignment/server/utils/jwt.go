package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	ID   uint
	Role string
	jwt.RegisteredClaims
}

func GenerateToken(id uint, role, secret string) (string, error) {

	claims := JWTClaims{

		ID: id,

		Role: role,

		RegisteredClaims: jwt.RegisteredClaims{

			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(24 * time.Hour),
			),

			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(secret))
}

func ParseToken(tokenString string, secret string) (*JWTClaims, error) {

	token, err := jwt.ParseWithClaims(

		tokenString,

		&JWTClaims{},

		func(token *jwt.Token) (interface{}, error) {

			return []byte(secret), nil

		},
	)

	if err != nil {

		return nil, err

	}

	claims := token.Claims.(*JWTClaims)

	return claims, nil
}
