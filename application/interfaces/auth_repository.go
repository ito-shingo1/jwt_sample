package interfaces

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"

	"jwt_sample/application/entities"
	"jwt_sample/application/usecases"
)

const mysqlDuplicateEntryCode = 1062

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (entities.User, error) {
	var user entities.User
	err := r.db.QueryRowContext(ctx,
		"SELECT id, username, password_hash FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return entities.User{}, fmt.Errorf("failed auth interfaces UserRepository.FindByUsername(): user not found: %s", username)
	}
	if err != nil {
		return entities.User{}, fmt.Errorf("failed auth interfaces UserRepository.FindByUsername(): %w", err)
	}
	return user, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, username, passwordHash string) (entities.User, error) {
	result, err := r.db.ExecContext(ctx,
		"INSERT INTO users (username, password_hash) VALUES (?, ?)",
		username, passwordHash,
	)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntryCode {
			return entities.User{}, fmt.Errorf("failed auth interfaces UserRepository.CreateUser(): %w", usecases.ErrUsernameAlreadyExists)
		}
		return entities.User{}, fmt.Errorf("failed auth interfaces UserRepository.CreateUser(): %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return entities.User{}, fmt.Errorf("failed auth interfaces UserRepository.CreateUser() get last insert id: %w", err)
	}

	return entities.User{ID: uint(id), Username: username}, nil
}
