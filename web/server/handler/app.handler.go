package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"syredb/service"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
)

type AppHandler struct {
	app_service *service.AppService
}

func NewAppHandler(app_service *service.AppService) *AppHandler {
	return &AppHandler{app_service: app_service}
}

func (h AppHandler) Index(c *echo.Context) error {
	isProd := c.Get("env") == "production"
	_, err := echo.ContextGet[*jwt.Token](c, SessionTokenKey)
	if err != nil {
		return h.indexUnauthenticatedHandler(c)
	}

	if isProd {
		return c.HTML(200, "<div>Hi</div>")
	} else {
		panic("unreachable: session token validity checked in middleware")
	}
}

func (h *AppHandler) indexUnauthenticatedHandler(c *echo.Context) error {
	const StaticFilePrefix = "public"

	account, err := h.app_service.AccountInfo()
	if err != nil {
		c.Logger().With("error", err).Error("could not read app account configuration")
		return err
	}

	account_name := account.Name
	logo_path := filepath.Join(StaticFilePrefix, account.Logo)
	title := "SyreDB"
	if account_name != "" {
		title += " | " + account_name
	}

	data := struct {
		Title       string
		AccountName string
		IconPath    template.HTMLAttr
		LogoPath    template.HTMLAttr
	}{
		Title:       title,
		AccountName: account_name,
		IconPath:    template.HTMLAttr(fmt.Sprintf(`href="%s"`, logo_path)),
		LogoPath:    template.HTMLAttr(fmt.Sprintf(`src="%s"`, logo_path)),
	}
	return c.Render(http.StatusOK, "index", data)
}

func (h *AppHandler) DbPermissions(c *echo.Context) error {
	permissions, err := h.app_service.DbPermissionsAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not retrieve permissions",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, permissions)
}

func (h *AppHandler) ProjectPermissions(c *echo.Context) error {
	permissions, err := h.app_service.ProjectPermissionsAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not retrieve permissions",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, permissions)
}
