// Package middleware holds the HTTP middleware used by the REST API.
package middleware

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// CORS allows cross-origin requests from the given origins and lets browsers cache preflights for an hour.
func CORS(origins []string) echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: origins,
		MaxAge:       3600,
	})
}
