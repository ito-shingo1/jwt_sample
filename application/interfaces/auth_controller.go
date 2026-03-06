package interfaces

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"jwt_sample/application/entities"
	"jwt_sample/application/usecases"
)

const jwtClaimsContextKey = "jwtClaims"

type AuthController struct {
	AuthInteractor usecases.AuthInteractor
}

func (ac *AuthController) Login() echo.HandlerFunc {
	return func(c echo.Context) error {
		var req LoginRequest
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
		}
		if !req.isFilledRequirement() {
			return echo.NewHTTPError(http.StatusBadRequest, "username and password are required")
		}

		token, err := ac.AuthInteractor.Login(c.Request().Context(), req.Username, req.Password)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
		}

		return c.JSON(http.StatusOK, LoginResponse{Token: token})
	}
}

func (ac *AuthController) Register() echo.HandlerFunc {
	return func(c echo.Context) error {
		var req RegisterRequest
		if err := c.Bind(&req); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
		}
		if !req.isFilledRequirement() {
			return echo.NewHTTPError(http.StatusBadRequest, "username and password are required")
		}

		user, err := ac.AuthInteractor.Register(c.Request().Context(), req.Username, req.Password)
		if err != nil {
			if errors.Is(err, usecases.ErrUsernameAlreadyExists) {
				return echo.NewHTTPError(http.StatusConflict, "username already exists")
			}
			return echo.NewHTTPError(http.StatusInternalServerError, "failed to register user")
		}

		return c.JSON(http.StatusCreated, RegisterResponse{
			UserID:   user.ID,
			Username: user.Username,
		})
	}
}

func (ac *AuthController) Me() echo.HandlerFunc {
	return func(c echo.Context) error {
		claims, ok := c.Get(jwtClaimsContextKey).(*entities.JWTClaims)
		if !ok || claims == nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
		}

		return c.JSON(http.StatusOK, MeResponse{
			UserID:   claims.UserID,
			Username: claims.Username,
		})
	}
}
