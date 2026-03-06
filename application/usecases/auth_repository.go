package usecases

import (
	"context"
	"errors"

	"jwt_sample/application/entities"
)

var ErrUsernameAlreadyExists = errors.New("username already exists")

type UserRepository interface {
	FindByUsername(ctx context.Context, username string) (entities.User, error)
	CreateUser(ctx context.Context, username, passwordHash string) (entities.User, error)
}
