package rest

import (
	"fmt"
	"net/http"

	"github.com/firu11/demo-library/internal/library"
	"github.com/labstack/echo/v5"
)

func (h handler) listAuthors(c *echo.Context) error {
	authors, err := h.lib.Authors(c.Request().Context(), c.QueryParam("q"))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, authors)
}

func (h handler) getAuthor(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	author, err := h.lib.Author(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, author)
}

func (h handler) createAuthor(c *echo.Context) error {
	var in library.AuthorInput
	if err := c.Bind(&in); err != nil {
		return err
	}

	author, err := h.lib.CreateAuthor(c.Request().Context(), in)
	if err != nil {
		return err
	}

	c.Response().Header().Set(echo.HeaderLocation, fmt.Sprintf("/authors/%d", author.ID))
	return c.JSON(http.StatusCreated, author)
}

func (h handler) updateAuthor(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	var in library.AuthorInput
	if err := c.Bind(&in); err != nil {
		return err
	}

	author, err := h.lib.UpdateAuthor(c.Request().Context(), id, in)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, author)
}

func (h handler) deleteAuthor(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	if err := h.lib.DeleteAuthor(c.Request().Context(), id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
