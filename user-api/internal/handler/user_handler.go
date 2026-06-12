package handler

import (
	"errors"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/example/user-api/internal/models"
	"github.com/example/user-api/internal/service"
)

const (
	defaultPageLimit = 10
	maxPageLimit     = 100
)

// UserHandler exposes HTTP handlers for the users resource.
type UserHandler struct {
	service  service.UserService
	logger   *zap.Logger
	validate *validator.Validate
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(s service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service:  s,
		logger:   logger,
		validate: validator.New(),
	}
}

// CreateUser handles POST /users.
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("invalid request body", zap.Error(err))
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(req); err != nil {
		h.logger.Warn("validation failed", zap.Error(err))
		return fiber.NewError(fiber.StatusBadRequest, formatValidationError(err))
	}

	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		if isInvalidDateError(err) {
			return fiber.NewError(fiber.StatusBadRequest, "invalid dob format, expected YYYY-MM-DD")
		}
		h.logger.Error("failed to create user", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create user")
	}

	h.logger.Info("user created", zap.Int32("id", user.ID))
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser handles GET /users/:id.
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	user, err := h.service.GetUser(c.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "user not found")
		}
		h.logger.Error("failed to get user", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get user")
	}

	return c.JSON(user)
}

// UpdateUser handles PUT /users/:id.
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("invalid request body", zap.Error(err))
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(req); err != nil {
		h.logger.Warn("validation failed", zap.Error(err))
		return fiber.NewError(fiber.StatusBadRequest, formatValidationError(err))
	}

	user, err := h.service.UpdateUser(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "user not found")
		}
		if isInvalidDateError(err) {
			return fiber.NewError(fiber.StatusBadRequest, "invalid dob format, expected YYYY-MM-DD")
		}
		h.logger.Error("failed to update user", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to update user")
	}

	h.logger.Info("user updated", zap.Int32("id", user.ID))
	return c.JSON(user)
}

// DeleteUser handles DELETE /users/:id.
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	if err := h.service.DeleteUser(c.Context(), id); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "user not found")
		}
		h.logger.Error("failed to delete user", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete user")
	}

	h.logger.Info("user deleted", zap.Int32("id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

// ListUsers handles GET /users with optional ?limit= and ?offset= pagination
// query parameters. The total record count is returned in the
// X-Total-Count response header.
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	limit, offset := parsePagination(c)

	users, total, err := h.service.ListUsers(c.Context(), limit, offset)
	if err != nil {
		h.logger.Error("failed to list users", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to list users")
	}

	c.Set("X-Total-Count", strconv.FormatInt(total, 10))
	return c.JSON(users)
}

// parseID extracts and validates the :id path parameter.
func parseID(c *fiber.Ctx) (int32, error) {
	idParam := c.Params("id")
	id, err := strconv.ParseInt(idParam, 10, 32)
	if err != nil {
		return 0, fiber.NewError(fiber.StatusBadRequest, "invalid user id")
	}
	return int32(id), nil
}

// parsePagination extracts limit/offset query parameters, applying
// sensible defaults and bounds.
func parsePagination(c *fiber.Ctx) (int32, int32) {
	limit := int64(defaultPageLimit)
	offset := int64(0)

	if l := c.Query("limit"); l != "" {
		if v, err := strconv.ParseInt(l, 10, 32); err == nil && v > 0 {
			limit = v
		}
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}

	if o := c.Query("offset"); o != "" {
		if v, err := strconv.ParseInt(o, 10, 32); err == nil && v >= 0 {
			offset = v
		}
	}

	return int32(limit), int32(offset)
}

// formatValidationError converts a validator error into a human-readable
// message describing the first failing field.
func formatValidationError(err error) string {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) && len(ve) > 0 {
		fe := ve[0]
		return fe.Field() + " failed on the '" + fe.Tag() + "' validation"
	}
	return "validation failed"
}

// isInvalidDateError reports whether err originates from time.Parse failing
// to parse a date string.
func isInvalidDateError(err error) bool {
	var pe *time.ParseError
	return errors.As(err, &pe)
}
