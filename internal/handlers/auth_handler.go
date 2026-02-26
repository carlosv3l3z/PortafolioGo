package handlers

import (
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"portfolio-go/internal/dto"
	"portfolio-go/internal/services"
	"portfolio-go/internal/utils"
)

type AuthHandler struct {
	authService services.AuthService
	validate    *validator.Validate
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validate:    validator.New(),
	}
}

// Login godoc
// @Summary      User login
// @Description  Authenticate a user and return a JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginRequest  true  "Login credentials"
// @Success      200   {object}  utils.APIResponse{data=dto.AuthResponse}
// @Failure      400   {object}  utils.APIResponse
// @Failure      401   {object}  utils.APIResponse
// @Failure      500   {object}  utils.APIResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, formatValidationErrors(err))
	}

	resp, err := h.authService.Login(req)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			return utils.SendError(c, fiber.StatusUnauthorized, err.Error())
		}
		return utils.SendError(c, fiber.StatusInternalServerError, "Internal server error")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Login successful", resp)
}

// Register godoc
// @Summary      Register a new user
// @Description  Create a new user account and return a JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RegisterRequest  true  "Registration data"
// @Success      201   {object}  utils.APIResponse{data=dto.AuthResponse}
// @Failure      400   {object}  utils.APIResponse
// @Failure      409   {object}  utils.APIResponse
// @Failure      500   {object}  utils.APIResponse
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, formatValidationErrors(err))
	}

	resp, err := h.authService.Register(req)
	if err != nil {
		if errors.Is(err, services.ErrEmailAlreadyExists) {
			return utils.SendError(c, fiber.StatusConflict, err.Error())
		}
		return utils.SendError(c, fiber.StatusInternalServerError, "Internal server error")
	}

	return utils.SendSuccess(c, fiber.StatusCreated, "User registered successfully", resp)
}
