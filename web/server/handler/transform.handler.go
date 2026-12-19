package handler

import (
	"errors"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"syredb/database"
	"syredb/service"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type TransformHandler struct {
	db                *database.DBConnection
	transform_service *service.TransformService
	data_service      *service.DataService
	user_service      *service.UserService
}

func NewTransformHandler(
	db *database.DBConnection,
	transform_service *service.TransformService,
	data_service *service.DataService,
	user_service *service.UserService,
) *TransformHandler {
	return &TransformHandler{
		db:                db,
		transform_service: transform_service,
		data_service:      data_service,
		user_service:      user_service,
	}
}

func (h *TransformHandler) DataTypeTransformsGetAll(c *echo.Context) error {
	user_id := userId(c)
	transforms, err := h.transform_service.DataTypeTransformsGetAll()
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get data type transforms")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data type transforms",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, transforms)
}

func (h *TransformHandler) DataTypeTransformCreate(c *echo.Context) error {
	type transformData struct {
		Source      uuid.UUID             `form:"source"`
		Destination uuid.UUID             `form:"destination"`
		Script      *multipart.FileHeader `form:"script"`
		Label       string                `form:"label"`
		Description string                `form:"description"`
	}

	user_id := userId(c)
	has_permission, err := h.user_service.UserHasDbPermission(
		user_id,
		service.DbPermissionDataTypeTransformCreate,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get user role")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create data type transform",
			Payload:   nil,
		})
	}
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permissions to create transform")
		return c.NoContent(http.StatusForbidden)
	}

	var data transformData
	err = c.Bind(&data)
	if err != nil {
		c.Logger().With(
			"user", user_id,
		).Error("could not bind data type transform")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	cmd, err := dataTypeTransformCommandFromFileExt(filepath.Ext(data.Script.Filename))
	if err != nil {
		c.Logger().With(
			"user", user_id,
			"file name", data.Script.Filename,
		).Error("could not get data type transform command")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Unsupported transform script",
			Payload:   nil,
		})
	}

	transform := service.DataTypeTransformCreate{
		Creator:     user_id,
		Source:      data.Source,
		Destination: data.Destination,
		Label:       data.Label,
		Description: data.Description,
		Cmd:         cmd,
		Args:        []string{},
		Script:      data.Script,
	}
	id, err := h.transform_service.DataTypeTransformCreate(transform)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not create transform")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create data type transform",
			Payload:   nil,
		})
	}

	// TODO: If add endpoint to get single data type transform, add Location header.
	return c.JSON(http.StatusCreated, ResourceCreated{Id: id})
}

func dataTypeTransformCommandFromFileExt(ext string) (string, error) {
	switch ext {
	case ".py":
		return "python", nil
	default:
		return "", errors.New("unknown file type")
	}
}
