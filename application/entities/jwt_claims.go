package entities

import "github.com/golang-jwt/jwt/v5"

type JWTClaims struct {
	UserID   uint   `json:"userId"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}
