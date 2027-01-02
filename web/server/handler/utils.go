package handler

import (
	"syredb/lib"

	"github.com/labstack/echo/v5"
)

func userId(c *echo.Context) lib.UserId {
	return c.Get(UserIdKey).(lib.UserId)
}

func requestId(c *echo.Context) string {
	id := c.Request().Header.Get(echo.HeaderXRequestID)
	if id == "" {
		id = c.Response().Header().Get(echo.HeaderXRequestID)
	}
	return id
}
