package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"jwt_sample/application/entities"
)

const jwtExpiration = 24 * time.Hour

type AuthInteractor struct {
	UserRepository UserRepository
	JWTSecret      string
}

func (ai *AuthInteractor) Login(ctx context.Context, username, password string) (string, error) {
	user, err := ai.UserRepository.FindByUsername(ctx, username)
	if err != nil {
		return "", fmt.Errorf("failed auth usecases AuthInteractor.Login(): %w", err)
	}

	if !user.IsValidPassword(password) {
		return "", fmt.Errorf("failed auth usecases AuthInteractor.Login(): invalid credentials")
	}

	claims := entities.JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtExpiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(ai.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("failed auth usecases AuthInteractor.Login() sign token: %w", err)
	}

	return signed, nil
}

func (ai *AuthInteractor) Register(ctx context.Context, username, password string) (entities.User, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return entities.User{}, fmt.Errorf("failed auth usecases AuthInteractor.Register() hash password: %w", err)
	}

	user, err := ai.UserRepository.CreateUser(ctx, username, string(hashed))
	if err != nil {
		return entities.User{}, fmt.Errorf("failed auth usecases AuthInteractor.Register(): %w", err)
	}

	return user, nil
}

func (ai *AuthInteractor) ValidateToken(ctx context.Context, tokenString string) (entities.JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &entities.JWTClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(ai.JWTSecret), nil
	})
	if err != nil {
		return entities.JWTClaims{}, fmt.Errorf("failed auth usecases AuthInteractor.ValidateToken(): %w", err)
	}

	claims, ok := token.Claims.(*entities.JWTClaims)
	if !ok || !token.Valid {
		return entities.JWTClaims{}, fmt.Errorf("failed auth usecases AuthInteractor.ValidateToken(): invalid token claims")
	}

	return *claims, nil
}
