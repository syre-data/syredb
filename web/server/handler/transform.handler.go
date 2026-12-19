package handler

import (
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"syredb/database"
	"syredb/service"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type TransformHandler struct {
	db                *database.DBConnection
	transform_service *service.TransformService
	user_service      *service.UserService
}

func NewTransformHandler(
	db *database.DBConnection,
	transform_service *service.TransformService,
	user_service *service.UserService,
) *TransformHandler {
	return &TransformHandler{
		db:                db,
		transform_service: transform_service,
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

type DataTypeTransformResources struct {
	Transform service.DataTypeTransformRx
	Cmds      []service.DataTypeTransformCmdRx
	Users     []service.User
}

func (h *TransformHandler) DataTypeTransform(c *echo.Context) error {
	const errMsg = "Could not get transform resources"

	user_id := userId(c)
	transform_id, err := uuid.Parse(c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Info("invalid data query")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}

	transform_rx, err := h.transform_service.DataTypeTransformRxGet(transform_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"transform", transform_id,
		).Error("could not get data type transform resources")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   errMsg,
			Payload:   nil,
		})
	}

	cmd_rxs, err := h.transform_service.DataTypeTransformCmdAllRevisions(transform_rx.Id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"transform", transform_id,
		).Error("could not get data type transform resources")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   errMsg,
			Payload:   nil,
		})
	}
	for idx := range cmd_rxs {
		cmd_rxs[idx].Path = ""
	}

	user_ids := make(uuid.UUIDs, 1, len(cmd_rxs)+1)
	user_ids[0] = transform_rx.Creator
	for _, cmd := range cmd_rxs {
		if !slices.Contains(user_ids, cmd.Creator) {
			user_ids = append(user_ids, cmd.Creator)
		}
	}
	users, err := h.user_service.UsersById(user_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"users", user_ids,
		).Error("could not get users")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   errMsg,
			Payload:   nil,
		})
	}

	resources := DataTypeTransformResources{
		Transform: transform_rx,
		Cmds:      cmd_rxs,
		Users:     users,
	}

	return c.JSON(http.StatusOK, resources)
}

func (h *TransformHandler) DataTypeTransformDownloadScript(c *echo.Context) error {
	user_id := userId(c)
	transform_id, err := uuid.Parse(c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"id", c.QueryParam("id"),
		).Info("could not parse transform id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}

	var cmd service.DataTypeTransformCmdRx
	revision_str := c.QueryParam("rev")
	if revision_str == "" {
		rx, err := h.transform_service.DataTypeTransformCmdCurrent(transform_id)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user_id,
				"id", c.QueryParam("id"),
			).Info("could not parse transform id")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get transform script path",
				Payload:   nil,
			})
		}
		cmd = rx
	} else {
		panic("TODO")
	}

	script, err := os.ReadFile(cmd.Path)
	if err != nil {
		c.Logger().With(
			"error", err,
			"file", cmd.Path,
			"transform", transform_id,
		).Error("could not read data type transform script")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data type transform script",
			Payload:   nil,
		})
	}

	filename := filepath.Base(cmd.Filename)
	if filename == "." || filename == string(filepath.Separator) || filename == "" {
		filename = filepath.Base(cmd.Path)
	}
	if disposition := mime.FormatMediaType("attachment", map[string]string{
		"filename": filename,
	}); disposition != "" {
		c.Response().Header().Set(echo.HeaderContentDisposition, disposition)
	}
	return c.Blob(http.StatusOK, "application/octet-stream", script)
}
