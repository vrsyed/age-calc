package service

import (
	"context"
	"errors"
	"time"

	db "github.com/example/user-api/db/sqlc"
	"github.com/example/user-api/internal/models"
	"github.com/example/user-api/internal/repository"
	"github.com/jackc/pgx/v5"
)

// ErrUserNotFound is returned by service methods when a user with the
// given ID does not exist.
var ErrUserNotFound = errors.New("user not found")

// UserService defines the business operations available for users.
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context, limit, offset int32) ([]models.UserWithAgeResponse, int64, error)
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a new UserService backed by the given repository.
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := models.ParseDob(req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.CreateUser(ctx, db.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *userService) GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.UserWithAgeResponse{}, ErrUserNotFound
		}
		return models.UserWithAgeResponse{}, err
	}

	return toUserWithAgeResponse(user, time.Now()), nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := models.ParseDob(req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.UserResponse{}, ErrUserNotFound
		}
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	// Ensure the user exists first so we can return a 404 rather than a
	// generic error when deleting a non-existent user.
	if _, err := s.repo.GetUser(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		return err
	}

	return s.repo.DeleteUser(ctx, id)
}

func (s *userService) ListUsers(ctx context.Context, limit, offset int32) ([]models.UserWithAgeResponse, int64, error) {
	users, err := s.repo.ListUsers(ctx, db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountUsers(ctx)
	if err != nil {
		return nil, 0, err
	}

	now := time.Now()
	result := make([]models.UserWithAgeResponse, 0, len(users))
	for _, u := range users {
		result = append(result, toUserWithAgeResponse(u, now))
	}

	return result, total, nil
}

func toUserResponse(u db.User) models.UserResponse {
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		Dob:  models.FormatDob(u.Dob),
	}
}

func toUserWithAgeResponse(u db.User, now time.Time) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   u.ID,
		Name: u.Name,
		Dob:  models.FormatDob(u.Dob),
		Age:  models.CalculateAge(u.Dob, now),
	}
}
