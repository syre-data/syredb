package handler

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func userId(c *echo.Context) uuid.UUID {
	return c.Get(UserIdKey).(uuid.UUID)
}

func requestId(c *echo.Context) string {
	id := c.Request().Header.Get(echo.HeaderXRequestID)
	if id == "" {
		id = c.Response().Header().Get(echo.HeaderXRequestID)
	}
	return id
}
