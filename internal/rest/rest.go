// Package rest exposes the library over a JSON REST API.
package rest

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/firu11/demo-library/internal/config"
	"github.com/firu11/demo-library/internal/library"
	"github.com/firu11/demo-library/internal/rest/middleware"
	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

type handler struct {
	lib *library.Library
}

// New builds the Echo router with all routes and middleware.
func New(lib *library.Library, cfg config.Config, logger *slog.Logger) *echo.Echo {
	e := echo.NewWithConfig(echo.Config{
		Logger:           logger,
		HTTPErrorHandler: errorHandler(echo.DefaultHTTPErrorHandler(false)),
	})

	e.Pre(
		echomiddleware.RequestID(),
		middleware.RequestLogger(),
	)
	e.Use(
		echomiddleware.Recover(),
		middleware.CORS(cfg.CORSOrigins),
		echomiddleware.BodyLimit(1<<20),
	)

	h := handler{lib: lib}

	e.GET("/books", h.listBooks)
	e.POST("/books", h.createBook)
	e.GET("/books/:id", h.getBook)
	e.PUT("/books/:id", h.updateBook)
	e.DELETE("/books/:id", h.deleteBook)

	e.GET("/authors", h.listAuthors)
	e.POST("/authors", h.createAuthor)
	e.GET("/authors/:id", h.getAuthor)
	e.PUT("/authors/:id", h.updateAuthor)
	e.DELETE("/authors/:id", h.deleteAuthor)

	return e
}

// errorHandler maps library errors to HTTP errors and passes everything to next.
func errorHandler(next echo.HTTPErrorHandler) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		switch {
		case errors.Is(err, library.ErrNotFound):
			err = echo.NewHTTPError(http.StatusNotFound, err.Error())
		case errors.Is(err, library.ErrInvalid):
			err = echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		next(c, err)
	}
}
