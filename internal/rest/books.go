package rest

import (
	"fmt"
	"net/http"

	"github.com/firu11/demo-library/internal/library"
	"github.com/labstack/echo/v5"
)

func (h handler) listBooks(c *echo.Context) error {
	books, err := h.lib.Books(c.Request().Context(), c.QueryParam("q"))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, books)
}

func (h handler) getBook(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	book, err := h.lib.Book(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, book)
}

func (h handler) createBook(c *echo.Context) error {
	var in library.BookInput
	if err := c.Bind(&in); err != nil {
		return err
	}

	book, err := h.lib.CreateBook(c.Request().Context(), in)
	if err != nil {
		return err
	}

	c.Response().Header().Set(echo.HeaderLocation, fmt.Sprintf("/books/%d", book.ID))
	return c.JSON(http.StatusCreated, book)
}

func (h handler) updateBook(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	var in library.BookInput
	if err := c.Bind(&in); err != nil {
		return err
	}

	book, err := h.lib.UpdateBook(c.Request().Context(), id, in)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, book)
}

func (h handler) deleteBook(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	if err := h.lib.DeleteBook(c.Request().Context(), id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
