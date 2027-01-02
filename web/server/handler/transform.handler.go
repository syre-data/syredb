package handler

import (
	"encoding/json"
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"syredb/database"
	"syredb/lib"
	"syredb/service"

	"github.com/labstack/echo/v5"
)

type TransformHandler struct {
	db                *database.DBConnection
	transform_service *service.TransformService
	user_service      *service.UserService
	data_service      *service.DataService
}

func NewTransformHandler(
	db *database.DBConnection,
	transform_service *service.TransformService,
	user_service *service.UserService,
	data_service *service.DataService,
) *TransformHandler {
	return &TransformHandler{
		db:                db,
		transform_service: transform_service,
		user_service:      user_service,
		data_service:      data_service,
	}
}

func (h *TransformHandler) DataTypeTransformsAll(c *echo.Context) error {
	user_id := userId(c)
	transforms, err := h.transform_service.DataTypeTransformsAll()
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

type DataTypeTransformCreateForm struct {
	Source      lib.DataTypeId        `form:"source"`
	Destination lib.DataTypeId        `form:"destination"`
	Script      *multipart.FileHeader `form:"script"`
	Label       string                `form:"label"`
	Description string                `form:"description"`
}

func (h *TransformHandler) DataTypeTransformCreate(c *echo.Context) error {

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

	var data DataTypeTransformCreateForm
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
	return c.JSON(http.StatusCreated, ResourceCreated[lib.DataTypeTransformId]{Id: id})
}

func dataTypeTransformCommandFromFileExt(ext string) (string, error) {
	switch ext {
	case ".py":
		return "python", nil
	default:
		return "", errors.New("unknown file type")
	}
}

// DataTypes are of type DataTypeTable or DataTypeFiles
type DataTypeTransformResources struct {
	Transform           service.DataTypeTransformRx
	Cmds                []service.DataTypeTransformCmdRx
	DataTypeSource      service.DataType
	DataTypeDestination service.DataType
	Users               []service.User
}

func (h *TransformHandler) DataTypeTransform(c *echo.Context) error {
	const errMsg = "Could not get transform resources"

	user_id := userId(c)
	transform_id, err := lib.ParseId[lib.DataTypeTransformId](c.QueryParam("id"))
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

	transform_rx, err := h.transform_service.DataTypeTransformRx(transform_id)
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

	dtype_ids := []lib.DataTypeId{transform_rx.Source, transform_rx.Destination}
	dtypes, err := h.data_service.DataTypesById(dtype_ids)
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

	var dtype_src service.DataType
	var dtype_dst service.DataType
	var dtype_src_user lib.UserId
	var dtype_dst_user lib.UserId
	for _, dtype := range dtypes {
		switch dtype.DataStorage() {
		case service.DataStorageFiles:
			dtype_f := dtype.(service.DataTypeFiles)
			switch dtype_f.Id {
			case transform_rx.Source:
				dtype_src = dtype
				dtype_src_user = dtype_f.Creator
			case transform_rx.Destination:
				dtype_dst = dtype
				dtype_dst_user = dtype_f.Creator
			default:
				panic("invalid data type")
			}
		case service.DataStorageTable:
			dtype_t := dtype.(service.DataTypeTable)
			switch dtype_t.Id {
			case transform_rx.Source:
				dtype_src = dtype
				dtype_src_user = dtype_t.Creator
			case transform_rx.Destination:
				dtype_dst = dtype
				dtype_dst_user = dtype_t.Creator
			default:
				panic("invalid data type")
			}
		default:
			panic("unexpected service.DataStorage")
		}
	}

	user_ids := make([]lib.UserId, 1, len(cmd_rxs)+3)
	user_ids[0] = transform_rx.Creator
	if !slices.Contains(user_ids, dtype_dst_user) {
		user_ids = append(user_ids, dtype_dst_user)
	}
	if !slices.Contains(user_ids, dtype_src_user) {
		user_ids = append(user_ids, dtype_src_user)
	}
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
		Transform:           transform_rx,
		Cmds:                cmd_rxs,
		DataTypeSource:      dtype_src,
		DataTypeDestination: dtype_dst,
		Users:               users,
	}

	return c.JSON(http.StatusOK, resources)
}

func (h *TransformHandler) DataTypeTransformDownloadScript(c *echo.Context) error {
	user_id := userId(c)
	transform_id, err := lib.ParseId[lib.DataTypeTransformId](c.QueryParam("id"))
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

type DataTypeTransformCmdEditData struct {
	Cmd         string   `json:"cmd"`
	Args        []string `json:"args"`
	File        *multipart.FileHeader
	Description string `json:"description"`
}

type DataTypeTransformEditData struct {
	Id          lib.DataTypeTransformId      `json:"id"`
	Active      bool                         `json:"active"`
	Label       string                       `json:"label"`
	Description string                       `json:"description"`
	Cmd         DataTypeTransformCmdEditData `json:"cmd"`
}

type DataTypeTransformEditForm struct {
	Update string                `form:"update"`
	File   *multipart.FileHeader `form:"file"`
}

func (h *TransformHandler) DataTypeTransformUpdate(c *echo.Context) error {
	const msgErr = "Could not update transform"
	const msgLater = "Try again later"
	user := userId(c)

	var form DataTypeTransformEditForm
	err := c.Bind(&form)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("invalid request")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid form data",
			Payload:   nil,
		})
	}

	var update DataTypeTransformEditData
	err = json.Unmarshal([]byte(form.Update), &update)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("invalid request")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid form data",
			Payload:   nil,
		})
	}
	update.Cmd.File = form.File

	hasPermission, err := h.user_service.UserHasDbPermission(user, service.DbPermissionDataTypeTransformModify)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user,
		).Error("could not get user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	if !hasPermission {
		c.Logger().With(
			"user", user,
		).Info("insufficient permissions")
		return c.JSON(http.StatusForbidden, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
			Message:   "You do not have sufficient permissions",
			Payload:   nil,
		})
	}

	ctx := c.Request().Context()
	tx, err := h.db.Conn.Begin(ctx)
	if err != nil {
		c.Logger().With("error", err).Error("could not begin transaction")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	defer tx.Rollback(ctx)

	acq, ok, err := h.transform_service.DataTypeTransformLock(tx, update.Id)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not acquire lock")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_LOCK_CONTENTION,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	if !ok {
		c.Logger().With(
			"transfomr", update.Id,
		).Info("transform does not exist")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_ENTITY_NOT_FOUND,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	if !acq {
		return c.JSON(http.StatusLocked, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_LOCK_CONTENTION,
			Message:   msgLater,
			Payload:   nil,
		})
	}

	acq, ok, err = h.transform_service.DataTypeTransformCmdLock(tx, update.Id)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not acquire lock")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_LOCK_CONTENTION,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	if !ok {
		c.Logger().With(
			"transfomr", update.Id,
		).Info("transform cmd does not exist")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_ENTITY_NOT_FOUND,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	if !acq {
		return c.JSON(http.StatusLocked, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_LOCK_CONTENTION,
			Message:   msgLater,
			Payload:   nil,
		})
	}

	var rx_description *string
	var cmd_description *string
	if update.Description != "" {
		rx_description = &update.Description
	}
	if update.Cmd.Description != "" {
		cmd_description = &update.Cmd.Description
	}
	cmd_args := update.Cmd.Args
	if cmd_args == nil {
		cmd_args = make([]string, 0)
	}
	update_rx := service.DataTypeTransformUpdate{
		Id:          update.Id,
		Active:      update.Active,
		Label:       update.Label,
		Description: rx_description,
	}
	update_cmd := service.DataTypeTransformCmdUpdate{
		Id:          update.Id,
		Creator:     user,
		Cmd:         update.Cmd.Cmd,
		Args:        cmd_args,
		File:        update.Cmd.File,
		Description: cmd_description,
	}

	err = h.transform_service.DataTypeTransformUpdate(tx, update_rx)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not update data type transform")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	rev, err := h.transform_service.DataTypeTransformCmdUpdate(tx, update_cmd)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not update data type transform command")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	err = tx.Commit(ctx)
	if err != nil {
		c.Logger().With("error", err).Error("could not commit transaction")
		return c.JSON(http.StatusForbidden, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
			Message:   "You do not have sufficient permissions",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusCreated, RevisionCreated{Revision: rev})
}
