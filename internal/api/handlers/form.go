package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/goandval/gh-back/internal/domain"
	"github.com/labstack/echo/v4"
)

type Storage interface {
	Save(context.Context, domain.Person) error
}

func NewFormHandler(log *slog.Logger, storage Storage) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req FormRequest
		err := c.Bind(&req)
		if err != nil {
			return fmt.Errorf("failed to bind request: %w", err)
		}

		err = storage.Save(c.Request().Context(), req.Person)
		if err != nil {
			return fmt.Errorf("failed to save person: %w", err)
		}

		return nil
	}
}

type FormRequest struct {
	domain.Person
}
