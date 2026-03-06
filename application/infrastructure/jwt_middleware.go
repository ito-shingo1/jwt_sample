package infrastructure

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"jwt_sample/application/usecases"
)

const jwtClaimsContextKey = "jwtClaims"

func CreateJWTMiddleware(interactor *usecases.AuthInteractor) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid Authorization header")
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := interactor.ValidateToken(c.Request().Context(), tokenString)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token")
			}

			c.Set(jwtClaimsContextKey, &claims)
			return next(c)
		}
	}
}
