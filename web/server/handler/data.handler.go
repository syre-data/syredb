package handler

import (
	"archive/zip"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syredb/database"
	"syredb/query"
	"syredb/service"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type DataHandler struct {
	db                *database.DBConnection
	app_ctx           *service.AppContext
	data_service      *service.DataService
	app_service       *service.AppService
	user_service      *service.UserService
	project_service   *service.ProjectService
	transform_service *service.TransformService
	query_service     *service.QueryService
}

func NewDataHandler(
	db *database.DBConnection,
	app_ctx *service.AppContext,
	data_service *service.DataService,
	app_service *service.AppService,
	user_service *service.UserService,
	project_service *service.ProjectService,
	transform_service *service.TransformService,
	query_service *service.QueryService,
) *DataHandler {
	return &DataHandler{
		db:                db,
		app_ctx:           app_ctx,
		data_service:      data_service,
		app_service:       app_service,
		user_service:      user_service,
		project_service:   project_service,
		transform_service: transform_service,
		query_service:     query_service,
	}
}

func (h *DataHandler) DataTypeCreate(c *echo.Context) error {
	storage := c.QueryParam("storage")
	switch storage {
	case string(service.DataStorageTable):
		return h.DataTypeCreateInternal(c)
	case string(service.DataStorageFiles):
		return h.DataTypeCreateExternal(c)
	default:
		c.Logger().With(
			"storage", storage,
		).Warn("invalid storage")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid storage query",
			Payload:   nil,
		})
	}
}

func (h *DataHandler) DataTypeCreateInternal(c *echo.Context) error {
	type dataTypeCreateInternal struct {
		Label       string
		Description string
		Schema      uuid.UUID
	}

	user_id := userId(c)
	sufficient_permission, err := h.user_service.UserHasDbPermission(
		user_id,
		service.DbPermissionDataTypeCreate,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not validate user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create data type",
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to create raw data type")
		return c.NoContent(http.StatusForbidden)
	}

	var data dataTypeCreateInternal
	err = c.Bind(&data)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not bind data")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	var description *string
	if len(data.Description) > 0 {
		description = &data.Description
	}
	id, err := h.data_service.DataTypeCreateTable(user_id, data.Label, description, data.Schema)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not create data type")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create data type",
			Payload:   nil,
		})
	}

	res := ResourceCreated{Id: id}
	loc := url.URL{Path: "/api/data-type"}
	loc.RawQuery = res.ToUrlQuery().Encode()
	c.Response().Header().Set(echo.HeaderLocation, loc.String())
	return c.JSON(http.StatusCreated, res)
}

func (h *DataHandler) DataTypeCreateExternal(c *echo.Context) error {
	type dataTypeCreateExternal struct {
		Label       string
		Description string
		Sources     []service.DataTypeSourceCreate
	}

	user_id := userId(c)
	sufficient_permission, err := h.user_service.UserHasDbPermission(
		user_id,
		service.DbPermissionDataTypeCreate,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not validate user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create data type",
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to create raw data type")
		return c.NoContent(http.StatusForbidden)
	}

	var data dataTypeCreateExternal
	err = c.Bind(&data)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not bind data")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	var description *string
	if len(data.Description) > 0 {
		description = &data.Description
	}

	id, err := h.data_service.DataTypeCreateFiles(user_id, data.Label, description, data.Sources)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not create data type")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create data type",
			Payload:   nil,
		})
	}

	res := ResourceCreated{Id: id}
	loc := url.URL{Path: "/api/data-type"}
	loc.RawQuery = res.ToUrlQuery().Encode()
	c.Response().Header().Set(echo.HeaderLocation, loc.String())
	return c.JSON(http.StatusCreated, res)
}

func (h *DataHandler) DataType(c *echo.Context) error {
	user_id := userId(c)
	data_type_id, err := uuid.Parse(c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Info("could not parse data type id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid data type id query",
			Payload:   nil,
		})
	}

	data_type, valid, err := h.data_service.DataTypeById(data_type_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data type", data_type_id,
		).Error("could not get data type resources")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data type",
			Payload:   nil,
		})
	}
	if !valid {
		return c.NoContent(http.StatusNotFound)
	}

	return c.JSON(http.StatusOK, data_type)
}

func (h *DataHandler) DataTypeUpdate(c *echo.Context) error {
	user_id := userId(c)
	var update service.DataTypeUpdate
	err := c.Bind(&update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"payload", c.Request().Body,
		).Info("could not bind update")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	err = h.data_service.DataTypeUpdate(update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"udpate", update,
		).Error("could not update data type")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update data",
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)
}

func (h *DataHandler) DataTypeResources(c *echo.Context) error {
	user_id := userId(c)
	data_type_id, err := uuid.Parse(c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Info("could not parse data type id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid data type id query",
			Payload:   nil,
		})
	}
	data_limit, err := strconv.Atoi(c.QueryParam("data-limit"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Info("could not parse data limit")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Invalid data limit query",
			Payload:   nil,
		})
	}

	resources, valid, err := h.data_service.DataTypeResources(data_type_id, user_id, data_limit)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data type", data_type_id,
		).Error("could not get data type resources")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data type resources",
			Payload:   nil,
		})
	}
	if !valid {
		return c.NoContent(http.StatusNotFound)
	}

	return c.JSON(http.StatusOK, resources)
}

func (h *DataHandler) DataTypesGetAll(c *echo.Context) error {
	user_id := userId(c)
	schemas, err := h.data_service.DataTypesAll()
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get data types")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data types",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, schemas)

}

func (h *DataHandler) DataSchemasGetAll(c *echo.Context) error {
	user_id := userId(c)
	schemas, err := h.data_service.DataSchemasGetAll()
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get data schemas")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data schemas",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, schemas)

}

func (h *DataHandler) DataSchemaCreate(c *echo.Context) error {
	user_id := userId(c)
	var data_schema service.DataSchemaCreate
	err := c.Bind(&data_schema)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"payload", c.Request().Body,
		).Error("could not bind data")
	}

	has_permission, err := h.user_service.UserHasDbPermission(
		user_id,
		service.DbPermissionDataSchemaCreate,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get user permission")
	}
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permissions to create data schema")
		return c.NoContent(http.StatusForbidden)
	}

	id, err := h.data_service.DataSchemaCreate(user_id, data_schema)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not create data schema")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not create data schema",
			Payload:   nil,
		})
	}

	res := ResourceCreated{Id: id}
	loc := url.URL{Path: "/api/data-schema"}
	loc.RawQuery = res.ToUrlQuery().Encode()
	c.Response().Header().Set(echo.HeaderLocation, loc.String())
	return c.JSON(http.StatusCreated, res)
}

func (h *DataHandler) DataSchema(c *echo.Context) error {
	user_id := userId(c)
	data_schema_id, err := uuid.Parse(c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"data schema id", c.QueryParam("id"),
		).Info("could not parse data schema id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}

	resources, err := h.data_service.DataSchema(data_schema_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data schema", data_schema_id,
		).Error("could not get data schema resources")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data schema",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, resources)
}

func (h *DataHandler) DataSchemaUpdate(c *echo.Context) error {
	user_id := userId(c)

	var update service.DataSchemaUpdate
	err := c.Bind(&update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"request", c.Request().Body,
		).Info("could not bind request to update")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid request payload",
			Payload:   nil,
		})
	}

	err = h.data_service.DataSchemaUpdate(update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"update", update,
		).Error("could not update data schema")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update data schema",
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)
}

func (h *DataHandler) DownloadDataValuesSingle(c *echo.Context) error {
	user_id := userId(c)
	data_id, err := uuid.Parse(c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"id", c.QueryParam("id"),
		).Info("could not parse id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}
	var project_id uuid.UUID
	project_id_str := c.QueryParam("project")
	if project_id_str != "" {
		project_id, err = uuid.Parse(project_id_str)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", project_id_str,
			).Info("could not parse project id")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_UUID,
				Message:   "Invalid project query",
				Payload:   nil,
			})
		}
	}

	data_rx, valid, err := h.data_service.DataById(data_id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	if !valid {
		return c.NoContent(http.StatusNotFound)
	}

	if data_rx.Visibility != service.VisibilityPublic {
		permissions, err := h.data_service.DataUserPermissions(
			user_id,
			uuid.UUIDs{data_id},
		)
		if err != nil {
			c.Logger().With(
				"error", err,
				"data", data_id,
				"user", user_id,
			).Error("could not get data user permissions")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get data",
				Payload:   nil,
			})
		}
		if permissions[0].Data != data_id {
			c.Logger().With(
				"user", user_id,
				"data", data_id,
				"permissions", permissions,
			).Error("invalid data user permissions")
			panic("invalid data user permissions")
		}
		user_permissions := permissions[0].Permissions
		if len(user_permissions) == 0 {
			c.Logger().With(
				"data", data_id,
				"user", user_id,
			).Info("insufficient permissions")
			return c.NoContent(http.StatusForbidden)
		}
	}

	var data_type_label string
	data_type, valid, err := h.data_service.DataTypeById(data_rx.Type)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_rx,
		).Error("could not get data type")
	} else if !valid {
		c.Logger().With(
			"data", data_rx,
		).Error("data type not found")
	} else {
		switch data_type.DataStorage() {
		case service.DataStorageFiles:
			dt := data_type.(service.DataTypeFiles)
			data_type_label = dt.Label
		case service.DataStorageTable:
			dt := data_type.(service.DataTypeTable)
			data_type_label = dt.Label
		default:
			panic("unexpected service.DataStorage")
		}
	}

	values, err := h.data_service.DataValuesById(data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
		).Error("could not get data values")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	switch values.Storage {
	case service.DataStorageFiles:
		vals := values.Values.([]service.DataSource)
		return h.downloadDataValuesSingleExternal(
			c,
			project_id,
			data_id,
			vals,
			data_type_label,
			data_rx.Timestamp,
		)
	case service.DataStorageTable:
		filename := h.downloadDataValuesInternalFilename(
			c.Logger(),
			project_id,
			data_id,
			data_type_label,
			data_rx.Timestamp,
		)
		vals := values.Values.([]service.SchemaFieldValues)
		return h.downloadDataValuesSingleInternal(c, data_id, filename, vals)
	default:
		panic(fmt.Sprintf("unexpected service.DataStorage: %#v", values.Storage))
	}
}

// Create file name for the given data.
// If project_id is nil, project info is not included in the file name.
func (h *DataHandler) downloadDataValuesInternalFilename(
	logger *slog.Logger,
	project_id uuid.UUID,
	data_id uuid.UUID,
	data_type_label string,
	timestamp time.Time,
) string {
	if project_id == uuid.Nil {
		if data_type_label != "" {
			return fmt.Sprintf(
				"%s.%s.csv",
				sanitizeStringForFilename(data_type_label),
				formatTimeForFilename(timestamp),
			)
		} else {
			return fmt.Sprintf("%s.csv", data_id)
		}
	}

	project, project_valid, project_err := h.project_service.ProjectById(project_id)
	if project_err != nil {
		logger.With(
			"error", project_err,
			"project", project_id,
			"data", data_id,
		).Error("could not get project data membership")
	}

	membership, membership_valid, membership_err := h.project_service.DataMembership(project_id, data_id)
	if membership_err != nil {
		logger.With(
			"error", membership_err,
			"project", project_id,
			"data", data_id,
		).Error("could not get project data membership")

		return fmt.Sprintf("%s.csv", data_id)
	} else if !membership_valid {
		logger.With(
			"project", project_id,
			"data", data_id,
		).Error("project data membership not found")

		return fmt.Sprintf("%s.csv", data_id)
	}

	if project_valid && membership_valid && membership.Label != nil {
		return fmt.Sprintf(
			"%s.%s.csv",
			sanitizeStringForFilename(project.Label),
			sanitizeStringForFilename(*membership.Label),
		)
	} else if membership_valid && membership.Label != nil {
		return fmt.Sprintf(
			"%s.csv",
			sanitizeStringForFilename(*membership.Label),
		)
	} else if data_type_label != "" {
		return fmt.Sprintf(
			"%s.%s.csv",
			sanitizeStringForFilename(data_type_label),
			formatTimeForFilename(timestamp),
		)
	} else {
		return fmt.Sprintf("%s.csv", data_id)
	}
}

func (h *DataHandler) downloadDataValuesSingleInternal(
	c *echo.Context,
	data_id uuid.UUID,
	filename string,
	fields []service.SchemaFieldValues,
) error {
	if len(fields) == 0 {
		c.Logger().With(
			"data", data_id,
		).Error("invalid data schema")
		panic("invalid data schema")
	}

	data, err := h.data_service.TableValuesToCsv(fields)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not transform values to csv")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	c.Response().Header().Set(
		echo.HeaderContentDisposition,
		fmt.Sprintf(`attachment; filename="%s"`, filename),
	)

	return c.Blob(
		http.StatusOK,
		"text/csv; charset=utf-8",
		[]byte(data),
	)
}

func (h *DataHandler) downloadDataValuesSingleExternal(
	c *echo.Context,
	project_id uuid.UUID,
	data_id uuid.UUID,
	values []service.DataSource,
	data_type_label string,
	timestamp time.Time,
) error {
	const err_msg = "Could not get data"

	if len(values) == 0 {
		panic("no data sources")
	}

	var project *service.Project
	var membership *service.ProjectDataMembershipRx
	if project_id != uuid.Nil {
		project_rx, project_valid, err := h.project_service.ProjectById(project_id)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", project_id,
				"data", data_id,
			).Error("could not get project")
		} else if !project_valid {
			c.Logger().With(
				"project", project_id,
			).Info("project not found")
		} else {
			project = &project_rx
		}

		membership_rx, membership_valid, err := h.project_service.DataMembership(project_id, data_id)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", project_id,
				"data", data_id,
			).Error("could not get project data membership")
		} else if !membership_valid {
			c.Logger().With(
				"project", project_id,
				"data", data_id,
			).Info("project data membership not found")
		} else {
			membership = &membership_rx

			if !project_valid {
				c.Logger().With(
					"project", project_id,
					"data", data_id,
				).Warn("project data membership exists for invalid project")
			}
		}
	}

	if len(values) == 1 {
		value := values[0]
		if value.Cardinality == service.DataSourceCardinalitySingle {
			src := value.Source.(service.SourceFileInfo)
			data, err := os.ReadFile(src.Path)
			if err != nil {
				c.Logger().With(
					"error", err,
					"file", src.Path,
				).Error("could not read file")
				return c.JSON(http.StatusInternalServerError, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_FS_ERROR,
					Message:   err_msg,
					Payload:   nil,
				})
			}

			var project_label string
			if project != nil {
				project_label = project.Label
			}
			var project_data_label string
			if membership != nil {
				project_data_label = *membership.Label
			}
			filename := downloadDataValuesExternalIndividualFilename(
				project_label,
				project_data_label,
				data_type_label,
				timestamp,
				filepath.Ext(src.Filename),
			)
			c.Response().Header().Set(
				echo.HeaderContentDisposition,
				fmt.Sprintf(`attachment; filename="%s"`, filename),
			)
			return c.Blob(
				http.StatusOK,
				"application/octet-stream",
				[]byte(data),
			)
		}
	}

	tmpfile, err := os.CreateTemp("", "")
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not create temporary data file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   err_msg,
			Payload:   nil,
		})
	}
	defer tmpfile.Close()

	archive := zip.NewWriter(tmpfile)
	defer archive.Close()

	if len(values) == 1 {
		srcs := values[0].Source.([]service.SourceFileInfo)
		for idx, src := range srcs {
			ext := filepath.Ext(src.Filename)
			filename := strconv.Itoa(idx) + ext
			err = copyFileToZipArchive(
				c.Logger(),
				archive,
				src.Path,
				filename,
			)
			if err != nil {
				c.Logger().With(
					"error", err,
				).Error("could not create zip archive")
				return c.JSON(http.StatusInternalServerError, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_FS_ERROR,
					Message:   err_msg,
					Payload:   nil,
				})
			}
		}
	} else {
		for _, val := range values {
			switch val.Cardinality {
			case service.DataSourceCardinalitySingle:
				src := val.Source.(service.SourceFileInfo)
				ext := filepath.Ext(src.Filename)
				filename := val.Label + ext
				err = copyFileToZipArchive(
					c.Logger(),
					archive,
					src.Path,
					filename,
				)
				if err != nil {
					c.Logger().With(
						"error", err,
					).Error("could not create zip archive")
					return c.JSON(http.StatusInternalServerError, AppError{
						RequestId: requestId(c),
						Code:      APP_ERR_FS_ERROR,
						Message:   err_msg,
						Payload:   nil,
					})
				}
			case service.DataSourceCardinalityMultiple:
				srcs := val.Source.([]service.SourceFileInfo)
				for idx, src := range srcs {
					ext := filepath.Ext(src.Filename)
					filename := filepath.Join(val.Label, strconv.Itoa(idx)+ext)
					err = copyFileToZipArchive(
						c.Logger(),
						archive,
						src.Path,
						filename,
					)
					if err != nil {
						c.Logger().With(
							"error", err,
						).Error("could not create zip archive")
						return c.JSON(http.StatusInternalServerError, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_FS_ERROR,
							Message:   err_msg,
							Payload:   nil,
						})
					}
				}
			default:
				panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", val.Cardinality))
			}
		}
	}

	archive_name := "data.zip"
	if project != nil && membership != nil && membership.Label != nil {
		archive_name = fmt.Sprintf(
			"%s.%s.zip",
			sanitizeStringForFilename(project.Label),
			sanitizeStringForFilename(*membership.Label),
		)
	} else if project != nil {
		archive_name = fmt.Sprintf(
			"%s.%s.zip",
			sanitizeStringForFilename(project.Label),
			formatTimeForFilename(timestamp),
		)
	} else {
		archive_name = fmt.Sprintf(
			"%s.data.zip",
			formatTimeForFilename(timestamp),
		)
	}

	err = archive.Close()
	if err != nil {
		c.Logger().With(
			"error", err,
			"project", project_id,
		).Error("could not close archive")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	stat, err := tmpfile.Stat()
	if err != nil {
		c.Logger().With(
			"error", err,
			"project", project_id,
		).Error("could not stat archive")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	buf := make([]byte, stat.Size())
	_, err = tmpfile.ReadAt(buf, 0)
	if err != nil {
		c.Logger().With(
			"error", err,
			"project", project_id,
		).Error("could not read archive file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	c.Response().Header().Set(
		echo.HeaderContentDisposition,
		fmt.Sprintf(`attachment; filename="%s"`, archive_name),
	)
	return c.Blob(
		http.StatusOK,
		"application/zip; charset=utf-8",
		buf,
	)
}

// `ext` is the file extension including the dot.
func downloadDataValuesExternalIndividualFilename(
	project_label string,
	project_data_label string,
	data_type_label string,
	timestamp time.Time,
	ext string,
) string {
	if data_type_label == "" {
		panic("empty data type label")
	}

	if project_label != "" && project_data_label != "" {
		return fmt.Sprintf(
			"%s.%s%s",
			sanitizeStringForFilename(project_label),
			sanitizeStringForFilename(project_data_label),
			ext,
		)
	} else if project_label != "" && project_data_label == "" {
		return fmt.Sprintf(
			"%s.%s.%s%s",
			sanitizeStringForFilename(project_label),
			sanitizeStringForFilename(data_type_label),
			formatTimeForFilename(timestamp),
			ext,
		)
	} else if project_label == "" && project_data_label != "" {
		return fmt.Sprintf(
			"%s.%s%s",
			sanitizeStringForFilename(data_type_label),
			formatTimeForFilename(timestamp),
			ext,
		)
	} else if project_label == "" && project_data_label == "" {
		return fmt.Sprintf(
			"%s.%s%s",
			sanitizeStringForFilename(data_type_label),
			formatTimeForFilename(timestamp),
			ext,
		)
	}

	panic("unreachable")
}

func (h *DataHandler) DownloadProjectDataValuesAll(c *echo.Context) error {
	user_id := userId(c)
	project_id, err := uuid.Parse(c.QueryParam("project"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"project", c.QueryParam("project"),
		).Info("could not parse project id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid project query",
			Payload:   nil,
		})
	}

	tmpfile, err := os.CreateTemp("", "")
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not create temporary data file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	defer tmpfile.Close()

	var project_label string
	project, project_valid, err := h.project_service.ProjectById(project_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"project", project_id,
		).Error("could not get project")
	} else if !project_valid {
		c.Logger().With("project", project_id).Info("project not found")
	} else {
		project_label = project.Label
	}

	data, err := h.data_service.ProjectDataAll(project_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"project", project_id,
		).Error("could not get user data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	data_ids := make(uuid.UUIDs, len(data))
	for idx, d := range data {
		data_ids[idx] = d.Data.Id
	}

	data_permissions, err := h.data_service.DataUserPermissions(user_id, data_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"project", project_id,
			"data", data_ids,
		).Error("could not get data user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	filtered := make([]service.ProjectDataWithMembership, 0, len(data))
	for _, d := range data {
		if d.Data.Visibility == service.VisibilityPublic {
			filtered = append(filtered, d)
		} else {
			perm_idx := slices.IndexFunc(data_permissions, func(perm service.DataUserPermissions) bool {
				return perm.Data == d.Data.Id
			})
			if perm_idx < 0 {
				c.Logger().With(
					"data", d.Data.Id,
					"user", user_id,
				).Debug("data user permission not found")
				continue
			}

			has_permission := false
			for _, perm := range data_permissions[perm_idx].Permissions {
				if perm == service.DataPermissionOwner ||
					perm == service.DataPermissionReadValues {
					has_permission = true
					break
				}
			}

			if has_permission {
				filtered = append(filtered, d)
			}
		}
	}

	filtered_ids := make(uuid.UUIDs, len(filtered))
	for idx, d := range filtered {
		filtered_ids[idx] = d.Data.Id
	}

	values, err := h.data_service.DataValuesByIds(filtered_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", filtered_ids,
		).Error("could not get data values")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	data_type_ids := make(uuid.UUIDs, 0, len(filtered))
	for _, d := range filtered {
		if !slices.Contains(data_type_ids, d.Data.Type) {
			data_type_ids = append(data_type_ids, d.Data.Type)
		}
	}
	data_types, data_types_err := h.data_service.DataTypesById(data_type_ids)
	if data_types_err != nil {
		c.Logger().With(
			"error", data_types_err,
			"data types", data_type_ids,
		).Error("could not get data types")
	}

	if len(filtered_ids) == 1 {
		data_id := filtered_ids[0]
		value := values[0]

		data_idx := slices.IndexFunc(data, func(d service.ProjectDataWithMembership) bool {
			return d.Data.Id == data_id
		})
		if data_idx < 0 {
			c.Logger().With(
				"data", data_id,
			).Error("invalid data")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_ENTITY_NOT_FOUND,
				Message:   "Could not get data",
				Payload:   nil,
			})
		}
		timestamp := data[data_idx].Data.Timestamp

		var data_type_label string
		if data_types_err == nil {
			data_type := data_types[0]
			switch data_type.DataStorage() {
			case service.DataStorageFiles:
				dt := data_type.(service.DataTypeFiles)
				data_type_label = dt.Label
			case service.DataStorageTable:
				dt := data_type.(service.DataTypeTable)
				data_type_label = dt.Label
			default:
				panic("unexpected service.DataStorage")
			}
		}

		switch value.Storage {
		case service.DataStorageFiles:
			vals := value.Values.([]service.DataSource)
			return h.downloadDataValuesSingleExternal(
				c,
				project_id,
				data_id,
				vals,
				data_type_label,
				timestamp,
			)
		case service.DataStorageTable:
			filename := h.downloadDataValuesInternalFilename(
				c.Logger(),
				project_id,
				data_id,
				data_type_label,
				timestamp,
			)
			vals := value.Values.([]service.SchemaFieldValues)
			return h.downloadDataValuesSingleInternal(c, data_id, filename, vals)
		default:
			panic(fmt.Sprintf("unexpected service.DataStorage: %#v", value.Storage))
		}
	}

	archive := zip.NewWriter(tmpfile)
	defer archive.Close()
	for _, vals := range values {
		data_idx := slices.IndexFunc(filtered, func(d service.ProjectDataWithMembership) bool {
			return d.Data.Id == vals.Data
		})
		if data_idx < 0 {
			c.Logger().With(
				"data", vals.Data,
			).Error("could not find data")
			panic("could not find data")
		}
		vdata := filtered[data_idx]

		type_idx := slices.IndexFunc(data_types, func(t service.DataType) bool {
			switch t.DataStorage() {
			case service.DataStorageFiles:
				text := t.(service.DataTypeFiles)
				return text.Id == vdata.Data.Type
			case service.DataStorageTable:
				tint := t.(service.DataTypeTable)
				return tint.Id == vdata.Data.Type
			default:
				panic("unexpected service.DataStorage")
			}
		})
		if type_idx < 0 {
			c.Logger().With(
				"data", vdata.Data.Id,
				"type", vdata.Data.Type,
			).Error("could not find data type")
			panic("could not find data type")
		}

		switch vals.Storage {
		case service.DataStorageFiles:
			data_type := data_types[type_idx].(service.DataTypeFiles)
			sources := vals.Values.([]service.DataSource)
			if len(sources) == 0 {
				panic("invalid data sources")
			}
			if len(sources) == 1 {
				src := sources[0]
				if src.Cardinality == service.DataSourceCardinalitySingle {
					info := src.Source.(service.SourceFileInfo)

					var filename string
					if vdata.ProjectLabel != nil && *vdata.ProjectLabel != "" {
						filename = sanitizeStringForFilename(*vdata.ProjectLabel)
					} else {
						filename = fmt.Sprintf(
							"%s.%s",
							data_type.Label,
							formatTimeForFilename(vdata.Data.Timestamp),
						)
						if info.Label != "" {
							filename = sanitizeStringForFilename(info.Label)
						}
					}

					ext := filepath.Ext(info.Filename)
					if ext != "" && !strings.HasSuffix(filename, ext) {
						filename += ext
					}
					err := copyFileToZipArchive(c.Logger(), archive, info.Path, filename)
					if err != nil {
						c.Logger().With(
							"error", err,
							"data", vals.Data,
						).Error("zip archive could not create file")
						return c.JSON(http.StatusInternalServerError, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_FS_ERROR,
							Message:   "Could not get data",
							Payload:   nil,
						})
					}

					continue
				}
			}

			var data_name string
			if vdata.ProjectLabel != nil && *vdata.ProjectLabel != "" {
				data_name = sanitizeStringForFilename(*vdata.ProjectLabel)
			} else {
				data_name = fmt.Sprintf(
					"%s.%s",
					data_type.Label,
					formatTimeForFilename(vdata.Data.Timestamp),
				)
			}

			for _, src := range sources {
				var filename string
				switch src.Cardinality {
				case service.DataSourceCardinalitySingle:
					info := src.Source.(service.SourceFileInfo)
					filename = fmt.Sprintf(
						"%s/%s",
						data_name,
						src.Label,
					)

					ext := filepath.Ext(info.Filename)
					if ext != "" && !strings.HasSuffix(filename, ext) {
						filename += ext
					}
					err := copyFileToZipArchive(c.Logger(), archive, info.Path, filename)
					if err != nil {
						c.Logger().With(
							"error", err,
							"source", src,
						).Error("zip archive could not create file")
						return c.JSON(http.StatusInternalServerError, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_FS_ERROR,
							Message:   "Could not get data",
							Payload:   nil,
						})
					}
				case service.DataSourceCardinalityMultiple:
					infos := src.Source.([]service.SourceFileInfo)
					for _, info := range infos {
						filename = fmt.Sprintf(
							"%s/%s.%d",
							data_name,
							src.Label,
							info.Index,
						)

						ext := filepath.Ext(info.Filename)
						if ext != "" {
							filename += ext
						}
						err := copyFileToZipArchive(c.Logger(), archive, info.Path, filename)
						if err != nil {
							c.Logger().With(
								"error", err,
								"data", vals.Data,
							).Error("zip archive could not create file")
							return c.JSON(http.StatusInternalServerError, AppError{
								RequestId: requestId(c),
								Code:      APP_ERR_FS_ERROR,
								Message:   "Could not get data",
								Payload:   nil,
							})
						}
					}
				default:
					panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", src.Cardinality))
				}
			}

		case service.DataStorageTable:
			data_type := data_types[type_idx].(service.DataTypeTable)
			fields := vals.Values.([]service.SchemaFieldValues)
			csv, err := h.data_service.TableValuesToCsv(fields)
			if err != nil {
				c.Logger().With(
					"error", err,
					"data", vals.Data,
				).Error("could not convert data values to csv")
				return c.JSON(http.StatusInternalServerError, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_OTHER,
					Message:   "Could not get data",
					Payload:   nil,
				})
			}

			filename := fmt.Sprintf(
				"%s.%s.csv",
				sanitizeStringForFilename(data_type.Label),
				formatTimeForFilename(vdata.Data.Timestamp),
			)
			if vdata.ProjectLabel != nil && *vdata.ProjectLabel != "" {
				filename = fmt.Sprintf(
					"%s.csv",
					sanitizeStringForFilename(*vdata.ProjectLabel),
				)
			}

			err = writeBytesToZipArchive(c.Logger(), archive, []byte(csv), filename)
			if err != nil {
				c.Logger().With(
					"error", err,
					"data", vals.Data,
				).Error("could not write data to archive file")
				return c.JSON(http.StatusInternalServerError, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_FS_ERROR,
					Message:   "Could not get data",
					Payload:   nil,
				})
			}
		default:
			panic(fmt.Sprintf("unexpected service.DataStorage: %#v", vals.Storage))
		}
	}

	archive_name := "data.zip"
	if project_label != "" {
		archive_name = fmt.Sprintf("%s.data.zip", project_label)
	}

	err = archive.Close()
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", project_id,
		).Error("could not close archive")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	stat, err := tmpfile.Stat()
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", project_id,
		).Error("could not stat archive")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	buf := make([]byte, stat.Size())
	_, err = tmpfile.ReadAt(buf, 0)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", project_id,
		).Error("could not read archive file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	c.Response().Header().Set(
		echo.HeaderContentDisposition,
		fmt.Sprintf(`attachment; filename="%s"`, archive_name),
	)
	return c.Blob(
		http.StatusOK,
		"application/zip; charset=utf-8",
		buf,
	)
}

func (h *DataHandler) DownloadDataValues(c *echo.Context) error {
	type payloadInfo struct {
		Project uuid.UUID  `json:"project"`
		Data    uuid.UUIDs `json:"data"`
	}

	const err_msg = "Could not get data"

	user_id := userId(c)
	var payload payloadInfo
	err := c.Bind(&payload)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Info("invalid payload")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	data, err := h.data_service.DataByIds(payload.Data)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", payload.Data,
		).Error("could not get user data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	data_permissions, err := h.data_service.DataUserPermissions(user_id, payload.Data)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", payload.Data,
		).Error("could not get data user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	insufficientPermission := make(uuid.UUIDs, 0, len(data))
	for _, d := range data {
		if d.Visibility == service.VisibilityPublic {
			continue
		}

		perm_idx := slices.IndexFunc(data_permissions, func(perm service.DataUserPermissions) bool {
			return perm.Data == d.Id
		})
		if perm_idx < 0 {
			c.Logger().With(
				"data", d.Id,
				"user", user_id,
			).Info("data user permission not found")
			insufficientPermission = append(insufficientPermission, d.Id)
		}

		has_permission := false
		for _, perm := range data_permissions[perm_idx].Permissions {
			if perm == service.DataPermissionOwner ||
				perm == service.DataPermissionReadValues {
				has_permission = true
				break
			}
		}

		if !has_permission {
			insufficientPermission = append(insufficientPermission, d.Id)
		}
	}

	if len(insufficientPermission) > 0 {
		c.Logger().With(
			"user", user_id,
			"insufficiecnt", insufficientPermission,
		).Info("insufficient data permissions")
		return c.JSON(http.StatusForbidden, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
			Message:   err_msg,
			Payload:   insufficientPermission,
		})
	}

	values, err := h.data_service.DataValuesByIds(payload.Data)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", payload.Data,
		).Error("could not get data values")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}
	data_type_ids := make(uuid.UUIDs, 0, len(payload.Data))
	for _, d := range data {
		if !slices.Contains(data_type_ids, d.Type) {
			data_type_ids = append(data_type_ids, d.Type)
		}
	}
	data_types, data_types_err := h.data_service.DataTypesById(data_type_ids)
	if data_types_err != nil {
		c.Logger().With(
			"error", data_types_err,
			"data types", data_type_ids,
		).Error("could not get data types")
	}

	if len(payload.Data) == 1 {
		data_id := payload.Data[0]
		value := values[0]

		data_idx := slices.IndexFunc(data, func(d service.DataRx) bool {
			return d.Id == data_id
		})
		if data_idx < 0 {
			c.Logger().With(
				"data", data_id,
			).Error("invalid data")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_ENTITY_NOT_FOUND,
				Message:   err_msg,
				Payload:   nil,
			})
		}
		timestamp := data[data_idx].Timestamp

		var data_type_label string
		if data_types_err == nil {
			data_type := data_types[0]
			switch data_type.DataStorage() {
			case service.DataStorageFiles:
				dt := data_type.(service.DataTypeFiles)
				data_type_label = dt.Label
			case service.DataStorageTable:
				dt := data_type.(service.DataTypeTable)
				data_type_label = dt.Label
			default:
				panic("unexpected service.DataStorage")
			}
		}

		switch value.Storage {
		case service.DataStorageFiles:
			vals := value.Values.([]service.DataSource)
			return h.downloadDataValuesSingleExternal(
				c,
				payload.Project,
				data_id,
				vals,
				data_type_label,
				timestamp,
			)
		case service.DataStorageTable:
			filename := h.downloadDataValuesInternalFilename(
				c.Logger(),
				payload.Project,
				data_id,
				data_type_label,
				timestamp,
			)
			vals := value.Values.([]service.SchemaFieldValues)
			return h.downloadDataValuesSingleInternal(c, data_id, filename, vals)
		default:
			panic(fmt.Sprintf("unexpected service.DataStorage: %#v", value.Storage))
		}
	}

	project_label := ""
	var project_memberships []service.ProjectDataMembershipRx
	if payload.Project != uuid.Nil {
		project, project_valid, err := h.project_service.ProjectById(payload.Project)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", payload.Project,
			).Error("could not get project")
		} else if !project_valid {
			c.Logger().With("project", payload.Project).Info("project not found")
		} else {
			project_label = project.Label
		}

		memberships, err := h.project_service.ProjectDataMemberships(payload.Project, payload.Data)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", payload.Project,
				"data", payload.Data,
			).Error("could not get project data memberships")
		} else {
			project_memberships = memberships
		}
	}

	tmpfile, err := os.CreateTemp("", "")
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not create temporary data file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   err_msg,
			Payload:   nil,
		})
	}
	defer tmpfile.Close()

	archive := zip.NewWriter(tmpfile)
	defer archive.Close()
	for _, vals := range values {
		data_idx := slices.IndexFunc(data, func(d service.DataRx) bool {
			return d.Id == vals.Data
		})
		if data_idx < 0 {
			c.Logger().With(
				"data", vals.Data,
			).Error("could not find data")
			panic("could not find data")
		}
		vdata := data[data_idx]

		type_idx := slices.IndexFunc(data_types, func(t service.DataType) bool {
			switch t.DataStorage() {
			case service.DataStorageFiles:
				text := t.(service.DataTypeFiles)
				return text.Id == vdata.Type
			case service.DataStorageTable:
				tint := t.(service.DataTypeTable)
				return tint.Id == vdata.Type
			default:
				panic("unexpected service.DataStorage")
			}
		})
		if type_idx < 0 {
			c.Logger().With(
				"data", vdata.Id,
				"type", vdata.Type,
			).Error("could not find data type")
			panic("could not find data type")
		}

		var project_data_label *string
		if project_memberships != nil {
			membership_idx := slices.IndexFunc(project_memberships, func(membership service.ProjectDataMembershipRx) bool {
				return membership.Data == vdata.Id
			})
			if membership_idx < 0 {
				c.Logger().With(
					"data", vdata.Id,
					"project", payload.Project,
				).Error("invalid project data membership")
				panic("invalid project data membership")
			} else {
				project_data_label = project_memberships[membership_idx].Label
			}

		}

		switch vals.Storage {
		case service.DataStorageFiles:
			data_type := data_types[type_idx].(service.DataTypeFiles)
			sources := vals.Values.([]service.DataSource)
			if len(sources) == 0 {
				panic("invalid data sources")
			}
			if len(sources) == 1 {
				src := sources[0]
				if src.Cardinality == service.DataSourceCardinalitySingle {
					info := src.Source.(service.SourceFileInfo)

					var filename string
					if project_data_label != nil && *project_data_label != "" {
						filename = sanitizeStringForFilename(*project_data_label)
					} else {
						filename = fmt.Sprintf(
							"%s.%s",
							data_type.Label,
							formatTimeForFilename(vdata.Timestamp),
						)
						if info.Label != "" {
							filename = sanitizeStringForFilename(info.Label)
						}
					}

					ext := filepath.Ext(info.Filename)
					if ext != "" && !strings.HasSuffix(filename, ext) {
						filename += ext
					}
					err := copyFileToZipArchive(c.Logger(), archive, info.Path, filename)
					if err != nil {
						c.Logger().With(
							"error", err,
							"data", vals.Data,
						).Error("zip archive could not create file")
						return c.JSON(http.StatusInternalServerError, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_FS_ERROR,
							Message:   err_msg,
							Payload:   nil,
						})
					}

					continue
				}
			}

			var data_name string
			if project_data_label != nil && *project_data_label != "" {
				data_name = sanitizeStringForFilename(*project_data_label)
			} else {
				data_name = fmt.Sprintf(
					"%s.%s",
					data_type.Label,
					formatTimeForFilename(vdata.Timestamp),
				)
			}

			for _, src := range sources {
				var filename string
				switch src.Cardinality {
				case service.DataSourceCardinalitySingle:
					info := src.Source.(service.SourceFileInfo)
					filename = fmt.Sprintf(
						"%s/%s",
						data_name,
						src.Label,
					)

					ext := filepath.Ext(info.Filename)
					if ext != "" && !strings.HasSuffix(filename, ext) {
						filename += ext
					}
					err := copyFileToZipArchive(c.Logger(), archive, info.Path, filename)
					if err != nil {
						c.Logger().With(
							"error", err,
							"source", src,
						).Error("zip archive could not create file")
						return c.JSON(http.StatusInternalServerError, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_FS_ERROR,
							Message:   err_msg,
							Payload:   nil,
						})
					}
				case service.DataSourceCardinalityMultiple:
					infos := src.Source.([]service.SourceFileInfo)
					for _, info := range infos {
						filename = fmt.Sprintf(
							"%s/%s.%d",
							data_name,
							src.Label,
							info.Index,
						)

						ext := filepath.Ext(info.Filename)
						if ext != "" {
							filename += ext
						}
						err := copyFileToZipArchive(c.Logger(), archive, info.Path, filename)
						if err != nil {
							c.Logger().With(
								"error", err,
								"data", vals.Data,
							).Error("zip archive could not create file")
							return c.JSON(http.StatusInternalServerError, AppError{
								RequestId: requestId(c),
								Code:      APP_ERR_FS_ERROR,
								Message:   err_msg,
								Payload:   nil,
							})
						}
					}
				default:
					panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", src.Cardinality))
				}
			}

		case service.DataStorageTable:
			data_type := data_types[type_idx].(service.DataTypeTable)
			fields := vals.Values.([]service.SchemaFieldValues)
			csv, err := h.data_service.TableValuesToCsv(fields)
			if err != nil {
				c.Logger().With(
					"error", err,
					"data", vals.Data,
				).Error("could not convert data values to csv")
				return c.JSON(http.StatusInternalServerError, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_OTHER,
					Message:   err_msg,
					Payload:   nil,
				})
			}

			filename := fmt.Sprintf(
				"%s.%s.csv",
				sanitizeStringForFilename(data_type.Label),
				formatTimeForFilename(vdata.Timestamp),
			)
			if project_data_label != nil && *project_data_label != "" {
				filename = fmt.Sprintf(
					"%s.csv",
					sanitizeStringForFilename(*project_data_label),
				)
			}

			err = writeBytesToZipArchive(c.Logger(), archive, []byte(csv), filename)
			if err != nil {
				c.Logger().With(
					"error", err,
					"data", vals.Data,
				).Error("could not write data to archive file")
				return c.JSON(http.StatusInternalServerError, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_FS_ERROR,
					Message:   err_msg,
					Payload:   nil,
				})
			}
		default:
			panic(fmt.Sprintf("unexpected service.DataStorage: %#v", vals.Storage))
		}
	}

	archive_name := "data.zip"
	if project_label != "" {
		archive_name = fmt.Sprintf("%s.data.zip", project_label)
	}

	err = archive.Close()
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", payload.Project,
		).Error("could not close archive")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	stat, err := tmpfile.Stat()
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", payload.Project,
		).Error("could not stat archive")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	buf := make([]byte, stat.Size())
	_, err = tmpfile.ReadAt(buf, 0)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"project", payload.Project,
		).Error("could not read archive file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	c.Response().Header().Set(
		echo.HeaderContentDisposition,
		fmt.Sprintf(`attachment; filename="%s"`, archive_name),
	)
	return c.Blob(
		http.StatusOK,
		"application/zip; charset=utf-8",
		buf,
	)
}

func (h *DataHandler) DownloadDataSource(c *echo.Context) error {
	user_id := userId(c)
	data_id, err := uuid.Parse(c.QueryParam("data"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data", c.QueryParam("data"),
		).Info("could not parse id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid data query",
			Payload:   nil,
		})
	}
	source_label := c.QueryParam("source")
	if source_label == "" {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Warn("source not present")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Missing source query",
			Payload:   nil,
		})
	}
	index := -1
	index_str := c.QueryParam("index")
	if index_str != "" {
		index_val, err := strconv.Atoi(index_str)
		if err != nil {
			c.Logger().With(
				"error", err,
				"index", index_str,
			).Warn("invalid index")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   "Invalid index query",
				Payload:   nil,
			})
		}
		if index_val < 0 {
			c.Logger().With(
				"error", err,
				"index", index_val,
			).Warn("invalid index")
			return c.JSON(http.StatusBadRequest, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   "Invalid index query",
				Payload:   nil,
			})
		}
		index = index_val
	}

	var project_id uuid.UUID
	project_id_str := c.QueryParam("project")
	if project_id_str != "" {
		project_id, err = uuid.Parse(project_id_str)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", project_id_str,
			).Info("could not parse project id")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_UUID,
				Message:   "Invalid project query",
				Payload:   nil,
			})
		}
	}

	data_rx, valid, err := h.data_service.DataById(data_id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	if !valid {
		return c.NoContent(http.StatusNotFound)
	}

	if data_rx.Visibility != service.VisibilityPublic {
		permissions, err := h.data_service.DataUserPermissions(
			user_id,
			uuid.UUIDs{data_id},
		)
		if err != nil {
			c.Logger().With(
				"error", err,
				"data", data_id,
				"user", user_id,
			).Error("could not get data user permissions")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get data",
				Payload:   nil,
			})
		}
		if permissions[0].Data != data_id {
			c.Logger().With(
				"user", user_id,
				"data", data_id,
				"permissions", permissions,
			).Error("invalid data user permissions")
			panic("invalid data user permissions")
		}
		user_permissions := permissions[0].Permissions
		if len(user_permissions) == 0 {
			c.Logger().With(
				"data", data_id,
				"user", user_id,
			).Info("insufficient permissions")
			return c.NoContent(http.StatusForbidden)
		}
	}

	data_source, err := h.data_service.DataSourceByLabel(data_id, source_label)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
		).Error("could not get data values")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	var data_type_label string
	data_type, valid, err := h.data_service.DataTypeById(data_rx.Type)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_rx,
		).Error("could not get data type")
	} else if !valid {
		c.Logger().With(
			"data", data_rx,
		).Error("data type not found")
	} else {
		switch data_type.DataStorage() {
		case service.DataStorageFiles:
			dt := data_type.(service.DataTypeFiles)
			data_type_label = dt.Label
		case service.DataStorageTable:
			dt := data_type.(service.DataTypeTable)
			data_type_label = dt.Label
		default:
			panic("unexpected service.DataStorage")
		}
	}

	var project *service.Project
	var membership *service.ProjectDataMembershipRx
	if project_id != uuid.Nil {
		project_rx, project_valid, err := h.project_service.ProjectById(project_id)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", project_id,
				"data", data_id,
			).Error("could not get project data membership")
		} else if !project_valid {
			c.Logger().With(
				"project", project_id,
			).Info("project not found")
		} else {
			project = &project_rx
		}

		membership_rx, membership_valid, err := h.project_service.DataMembership(project_id, data_id)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", project_id,
				"data", data_id,
			).Error("could not get project data membership")
		} else if !membership_valid {
			c.Logger().With(
				"project", project_id,
				"data", data_id,
			).Info("project data membership not found")
		} else {
			membership = &membership_rx
		}
	}

	var project_label string
	if project != nil {
		project_label = project.Label
	}
	var project_data_label string
	if membership != nil {
		project_data_label = *membership.Label
	}
	switch data_source.Cardinality {
	case service.DataSourceCardinalitySingle:
		src := data_source.Source.(service.SourceFileInfo)
		return h.downloadDataSourceSingle(
			c,
			src,
			project_label,
			project_data_label,
			data_type_label,
			data_rx.Timestamp,
			source_label,
		)
	case service.DataSourceCardinalityMultiple:
		srcs := data_source.Source.([]service.SourceFileInfo)
		if len(srcs) == 1 {
			return h.downloadDataSourceSingle(
				c,
				srcs[0],
				project_label,
				project_data_label,
				data_type_label,
				data_rx.Timestamp,
				source_label,
			)
		} else if index > -1 {
			src_idx := slices.IndexFunc(srcs, func(src service.SourceFileInfo) bool {
				return src.Index == uint(index)
			})
			if src_idx < 0 {
				c.Logger().With(
					"data", data_id,
					"sources", srcs,
					"index", index,
				).Error("source with index not found")
				return c.JSON(http.StatusBadRequest, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_ENTITY_NOT_FOUND,
					Message:   "Could not get data",
					Payload:   nil,
				})
			}

			return h.downloadDataSourceSingle(
				c,
				srcs[src_idx],
				project_label,
				project_data_label,
				data_type_label,
				data_rx.Timestamp,
				source_label,
			)
		} else {
			return h.downloadDataSourceMultiple(
				c,
				srcs,
				project_label,
				project_data_label,
				data_type_label,
				data_rx.Timestamp,
				source_label,
			)
		}
	default:
		panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", data_source.Cardinality))
	}
}

func (h *DataHandler) downloadDataSourceSingle(
	c *echo.Context,
	src service.SourceFileInfo,
	project_label string,
	project_data_label string,
	data_type_label string,
	timestamp time.Time,
	source_label string,
) error {
	data, err := os.ReadFile(src.Path)
	if err != nil {
		c.Logger().With(
			"error", err,
			"file", src.Path,
		).Error("could not read file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	filename := downloadDataSourceSingleFilename(
		project_label,
		project_data_label,
		data_type_label,
		timestamp,
		source_label,
		src.Label,
		filepath.Ext(src.Filename),
	)
	c.Response().Header().Set(
		echo.HeaderContentDisposition,
		fmt.Sprintf(`attachment; filename="%s"`, filename),
	)
	return c.Blob(
		http.StatusOK,
		"application/octet-stream",
		data,
	)
}

func (h *DataHandler) downloadDataSourceMultiple(
	c *echo.Context,
	srcs []service.SourceFileInfo,
	project_label string,
	project_data_label string,
	data_type_label string,
	timestamp time.Time,
	source_label string,
) error {
	tmpfile, err := os.CreateTemp("", "")
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not create temporary data file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	defer tmpfile.Close()

	archive := zip.NewWriter(tmpfile)
	defer archive.Close()

	for _, src := range srcs {
		idx := src.Index + 1
		filename := fmt.Sprintf(
			"%d.%s",
			idx,
			src.Filename,
		)
		if src.Label == "" {
			ext := filepath.Ext(src.Filename)
			filename = fmt.Sprintf(
				"%d.%s%s",
				idx,
				src.Label,
				ext,
			)
		}

		err = copyFileToZipArchive(
			c.Logger(),
			archive,
			src.Path,
			filename,
		)
		if err != nil {
			c.Logger().With(
				"error", err,
				"source", src,
			).Error("could not write file to archive")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_FS_ERROR,
				Message:   "Could not get data",
				Payload:   nil,
			})
		}
	}

	err = archive.Close()
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not close archive")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	stat, err := tmpfile.Stat()
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not stat archive")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	buf := make([]byte, stat.Size())
	_, err = tmpfile.ReadAt(buf, 0)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not read archive file")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_FS_ERROR,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	filename := downloadDataSourceMultipleArchiveName(
		project_label,
		project_data_label,
		data_type_label,
		timestamp,
		source_label,
	)
	c.Response().Header().Set(
		echo.HeaderContentDisposition,
		fmt.Sprintf(`attachment; filename="%s"`, filename),
	)
	return c.Blob(
		http.StatusOK,
		"application/octet-stream",
		buf,
	)
}

func downloadDataSourceSingleFilename(
	project_label string,
	project_data_label string,
	data_type_label string,
	timestamp time.Time,
	source_label string,
	file_label string,
	ext string,
) string {
	if data_type_label == "" {
		panic("empty data type label")
	}
	if source_label == "" {
		panic("empty source label")
	}

	dataname := ext
	if file_label != "" {
		dataname = "." + sanitizeStringForFilename(file_label)
	}
	if !strings.HasSuffix(file_label, ext) {
		dataname += ext
	}

	if project_label != "" && project_data_label != "" {
		return fmt.Sprintf(
			"%s.%s.%s%s",
			sanitizeStringForFilename(project_label),
			sanitizeStringForFilename(project_data_label),
			sanitizeStringForFilename(source_label),
			dataname,
		)
	} else if project_label == "" && project_data_label != "" {
		return fmt.Sprintf(
			"%s.%s%s",
			sanitizeStringForFilename(project_data_label),
			sanitizeStringForFilename(source_label),
			dataname,
		)
	} else if project_label != "" && project_data_label == "" {
		return fmt.Sprintf(
			"%s.%s.%s.%s%s",
			sanitizeStringForFilename(project_label),
			sanitizeStringForFilename(data_type_label),
			formatTimeForFilename(timestamp),
			sanitizeStringForFilename(source_label),
			dataname,
		)
	} else if project_label == "" && project_data_label == "" {
		return fmt.Sprintf(
			"%s.%s.%s%s",
			sanitizeStringForFilename(data_type_label),
			formatTimeForFilename(timestamp),
			sanitizeStringForFilename(source_label),
			dataname,
		)
	}

	panic("unreachable")
}

func downloadDataSourceMultipleArchiveName(
	project_label string,
	project_data_label string,
	data_type_label string,
	timestamp time.Time,
	source_label string,
) string {
	if data_type_label == "" {
		panic("empty data type label")
	}
	if source_label == "" {
		panic("empty source label")
	}

	if project_label != "" && project_data_label != "" {
		return fmt.Sprintf(
			"%s.%s.%s.zip",
			sanitizeStringForFilename(project_label),
			sanitizeStringForFilename(project_data_label),
			sanitizeStringForFilename(source_label),
		)
	} else if project_label == "" && project_data_label != "" {
		return fmt.Sprintf(
			"%s.%s.zip",
			sanitizeStringForFilename(project_data_label),
			sanitizeStringForFilename(source_label),
		)
	} else if project_label != "" && project_data_label == "" {
		return fmt.Sprintf(
			"%s.%s.%s.%s.zip",
			sanitizeStringForFilename(project_label),
			sanitizeStringForFilename(data_type_label),
			formatTimeForFilename(timestamp),
			sanitizeStringForFilename(source_label),
		)
	} else if project_label == "" && project_data_label == "" {
		return fmt.Sprintf(
			"%s.%s.%s.zip",
			sanitizeStringForFilename(data_type_label),
			formatTimeForFilename(timestamp),
			sanitizeStringForFilename(source_label),
		)
	}

	panic("unreachable")
}

// # Notes
// + `Values` is only valid for internal storage.
// `Sources` is only valid for external storage.
// If source is single cardinality value is `string`,
// If multiple cardinality it is `[]string`
// with each string being the name of the file.
type DataIngest struct {
	Type       uuid.UUID
	Creator    uuid.UUID
	Origin     uuid.UUID
	Timestamp  time.Time
	Visibility service.Visibility
	Properties []service.Property
	Notes      []service.DataNoteCreate
	Values     map[string]any
	Sources    map[uuid.UUID]any
}

type DataIngestSourceInfo struct {
	Cardinality service.DataSourceCardinality
	Files       any
	Paths       any
}

func (h *DataHandler) DataIngest(c *echo.Context) error {
	type appErrPayload struct {
		details string
	}

	user_id := userId(c)
	sufficient_permission, err := h.user_service.UserHasDbPermission(
		user_id,
		service.DbPermissionDataCreate,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not ingest data",
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to create data")
		return c.NoContent(http.StatusForbidden)
	}

	project_id := uuid.Nil
	project_id_str := c.QueryParam("project")
	if project_id_str != "" {
		project_id, err = uuid.Parse(project_id_str)
		if err != nil {
			c.Logger().With(
				"error", err,
				"id", c.Param("id"),
			).Info("could not parse project id")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_UUID,
				Message:   "Invalid project query",
				Payload:   nil,
			})
		}

		sufficient_permission_project, err := h.project_service.UserHasProjectPermission(
			service.ProjectPermissionDataCreate,
			user_id,
			project_id,
		)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user_id,
				"project", project_id,
			).Error("could not get user project permissions")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not ingest data",
				Payload:   nil,
			})
		}
		if !sufficient_permission_project {
			c.Logger().With(
				"user", user_id,
				"project", project_id,
			).Info("insufficient permission to create project data")
			return c.NoContent(http.StatusForbidden)
		}
	}

	var info []DataIngest
	err = json.Unmarshal([]byte(c.FormValue("data")), &info)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", c.FormValue("data"),
		).Debug("could not parse data")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Could not ingest data",
			Payload:   appErrPayload{details: "Data is invalid"},
		})
	}

	var project_labels []string
	if project_id != uuid.Nil {
		err = json.Unmarshal([]byte(c.FormValue("project_labels")), &project_labels)
		if err != nil {
			c.Logger().With(
				"error", err,
				"data", c.FormValue("data"),
			).Debug("could not parse data")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   "Could not ingest data",
				Payload:   appErrPayload{details: "Project labels are invalid"},
			})
		}
		if len(project_labels) != len(info) {
			c.Logger().With(
				"user", user_id,
				"data", info,
				"project labels", project_labels,
			).Debug("invalid project labels")
			return c.JSON(http.StatusBadRequest, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not get data",
				Payload:   appErrPayload{details: "Project labels are invalid"},
			})
		}
	}

	data_type_ids := make(uuid.UUIDs, 0, len(info))
	for _, datum := range info {
		if !slices.Contains(data_type_ids, datum.Type) {
			data_type_ids = append(data_type_ids, datum.Type)
		}
	}
	data_types, err := h.data_service.DataTypesById(data_type_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data types", data_type_ids,
		).Error("could not get data types")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not ingest data",
			Payload:   nil,
		})
	}
	data_types_by_idx := make([]int, len(info))
	for idx, datum := range info {
		data_type_idx := slices.IndexFunc(data_types, func(dtype service.DataType) bool {
			switch dtype.DataStorage() {
			case service.DataStorageFiles:
				dt := dtype.(service.DataTypeFiles)
				return dt.Id == datum.Type
			case service.DataStorageTable:
				dt := dtype.(service.DataTypeTable)
				return dt.Id == datum.Type
			default:
				panic("unexpected service.DataStorage")
			}
		})
		if data_type_idx < 0 {
			panic(fmt.Sprintf("invalid data type `%s`", datum.Type))
		}
		data_types_by_idx[idx] = data_type_idx
	}

	source_base_path, err := h.app_service.AppDataDir(service.AppDataDirDataSource)
	if err != nil {
		c.Logger().With(
			"error", err,
		).Warn("could not get data source path")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not ingest data",
			Payload:   nil,
		})
	}

	form, err := c.MultipartForm()
	if err != nil {
		c.Logger().With(
			"error", err,
		).Error("could not cast request body to multipart form")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Could not ingest data",
			Payload:   appErrPayload{details: "Could not parse data"},
		})
	}

	source_info := make([]map[uuid.UUID]DataIngestSourceInfo, len(info))
	data := make([]service.DataCreate, len(info))
	for idx, datum := range info {
		data[idx].Type = datum.Type
		data[idx].Creator = service.DataCreatorUser{
			Id:         user_id,
			OriginType: service.UserOriginWebClient,
			Origin:     datum.Origin,
		}
		data[idx].Timestamp = datum.Timestamp
		data[idx].Visibility = datum.Visibility
		data[idx].Properties = datum.Properties
		data[idx].Notes = datum.Notes

		data_type := data_types[data_types_by_idx[idx]]
		switch data_type.DataStorage() {
		case service.DataStorageTable:
			// TODO: validate values
			data[idx].Values = service.DataCreateValues{
				Storage: service.DataStorageTable,
				Values:  datum.Values,
			}
		case service.DataStorageFiles:
			dtype := data_type.(service.DataTypeFiles)
			data_source_info := make(map[uuid.UUID]DataIngestSourceInfo)
			data_sources := make(map[uuid.UUID]service.DataCreateValuesSources, len(datum.Sources))
			for source_id, field := range datum.Sources {
				source_idx := slices.IndexFunc(dtype.Sources, func(s service.DataTypeFilesSourceRx) bool {
					return s.Id == source_id
				})
				if source_idx < 0 {
					panic(fmt.Sprintf("invalid data source `%s`", source_id))
				}
				source := dtype.Sources[source_idx]

				switch source.Cardinality {
				case service.DataSourceCardinalitySingle:
					name, ok := field.(string)
					if !ok {
						c.Logger().With(
							"source", source,
							"field", field,
						).Info("invalid source cardinality")
						return c.JSON(http.StatusUnprocessableEntity, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_INVALID_ITEM,
							Message:   "Could not ingest data",
							Payload:   appErrPayload{details: "Invalid field"},
						})
					}

					file, err := c.FormFile(name)
					if err != nil {
						c.Logger().With(
							"error", err,
							"source", source,
							"file", name,
						).Warn("could not get form file")
						return c.JSON(http.StatusUnprocessableEntity, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_ENTITY_NOT_FOUND,
							Message:   "Could not ingest data",
							Payload:   appErrPayload{details: "Missing data file"},
						})
					}

					filename := fmt.Sprintf("%s.%s", rand.Text(), file.Filename)
					path := filepath.Join(source_base_path, source_id.String(), filename)
					data_source_info[source_id] = DataIngestSourceInfo{
						Cardinality: service.DataSourceCardinalitySingle,
						Files:       file,
						Paths:       path,
					}
					data_sources[source_id] = service.DataCreateValuesSources{
						Cardinality: service.DataSourceCardinalitySingle,
						Source: service.SourceFileInfo{
							Path:     path,
							Filename: file.Filename,
							Label:    file.Filename,
							Index:    0,
						},
					}
				case service.DataSourceCardinalityMultiple:
					name, ok := field.(string)
					if !ok {
						c.Logger().With(
							"source", source,
							"field", field,
						).Warn("invalid source cardinality")
						return c.JSON(http.StatusUnprocessableEntity, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_INVALID_ITEM,
							Message:   "Could not ingest data",
							Payload:   appErrPayload{details: "Invalid field"},
						})
					}

					files, exists := form.File[name]
					if !exists {
						c.Logger().With(
							"source", source,
							"file", name,
						).Warn("could not get form file")
						return c.JSON(http.StatusUnprocessableEntity, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_ENTITY_NOT_FOUND,
							Message:   "Could not ingest data",
							Payload:   appErrPayload{details: "Data file not found"},
						})
					}

					source_file_info := make([]service.SourceFileInfo, 0, len(files))
					paths := make([]string, len(files))
					for idx, file := range files {
						filename := fmt.Sprintf("%s.%s", rand.Text(), file.Filename)
						path := filepath.Join(source_base_path, source_id.String(), filename)
						paths[idx] = path
						source_file_info = append(
							source_file_info,
							service.SourceFileInfo{
								Path:     path,
								Filename: file.Filename,
								Label:    file.Filename,
								Index:    uint(idx),
							},
						)
					}

					data_source_info[source_id] = DataIngestSourceInfo{
						Cardinality: service.DataSourceCardinalityMultiple,
						Files:       files,
						Paths:       paths,
					}
					data_sources[source_id] = service.DataCreateValuesSources{
						Cardinality: service.DataSourceCardinalityMultiple,
						Sources:     source_file_info,
					}
				default:
					panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", source.Cardinality))
				}
			}

			source_info[idx] = data_source_info
			data[idx].Values = service.DataCreateValues{
				Storage: service.DataStorageFiles,
				Sources: data_sources,
			}
		default:
			panic("unexpected service.DataStorage")
		}
	}

	schema_ids := make(uuid.UUIDs, 0, len(data_types))
	for _, dtype := range data_types {
		if dtype.DataStorage() == service.DataStorageTable {
			dt := dtype.(service.DataTypeTable)
			if !slices.Contains(schema_ids, dt.Schema) {
				schema_ids = append(schema_ids, dt.Schema)
			}
		}
	}
	schemas, err := h.data_service.DataSchemasById(schema_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"schemas", schema_ids,
		).Error("could not get data schemas")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not ingest data",
			Payload:   nil,
		})
	}

	for idx, datum := range data {
		data_type := data_types[data_types_by_idx[idx]]
		switch data_type.DataStorage() {
		case service.DataStorageFiles:
			dt := data_type.(service.DataTypeFiles)
			err = h.data_service.ValidateValuesAsSources(dt.Sources, datum.Values.Sources)
			if err != nil {
				c.Logger().With(
					"error", err,
				).Warn("invalid data sources")
				return c.JSON(http.StatusUnprocessableEntity, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_INVALID_ITEM,
					Message:   "Could not ingest data",
					Payload:   appErrPayload{details: "Invalid data values"},
				})
			}
		case service.DataStorageTable:
			dt := data_type.(service.DataTypeTable)
			schema_idx := slices.IndexFunc(schemas, func(s service.DataSchema) bool {
				return s.Id == dt.Schema
			})
			if schema_idx < 0 {
				panic(fmt.Sprintf("invalid data schema `%s` for data type `%s`", dt.Schema, dt.Id))
			}

			err = h.data_service.ValidateValuesAsSchema(schemas[schema_idx], datum.Values.Values)
			if err != nil {
				c.Logger().With(
					"error", err,
				).Warn("invalid data schema")
				return c.JSON(http.StatusUnprocessableEntity, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_INVALID_ITEM,
					Message:   "Could not ingest data",
					Payload:   appErrPayload{details: "Invalid data schema"},
				})
			}
		default:
			panic("unexpected service.DataStorage")
		}
	}

	saved_files := make([]string, 0)
	for _, s_info := range source_info {
		if s_info == nil {
			continue
		}
		for key, ds_info := range s_info {
			switch ds_info.Cardinality {
			case service.DataSourceCardinalitySingle:
				file := ds_info.Files.(*multipart.FileHeader)
				path := ds_info.Paths.(string)
				err = service.SaveFormFile(file, path)
				if err != nil {
					c.Logger().With(
						"error", err,
						"source", key,
					).Error("could nto save file")
					removeFiles(saved_files, c.Logger())
					return c.JSON(http.StatusInternalServerError, AppError{
						RequestId: requestId(c),
						Code:      APP_ERR_FS_ERROR,
						Message:   "Could not ingest data",
						Payload:   appErrPayload{details: "Could not save data file"},
					})
				}
				saved_files = append(saved_files, path)
			case service.DataSourceCardinalityMultiple:
				files := ds_info.Files.([]*multipart.FileHeader)
				paths := ds_info.Paths.([]string)
				for idx, file := range files {
					path := paths[idx]
					err = service.SaveFormFile(file, path)
					if err != nil {
						c.Logger().With(
							"error", err,
							"source", key,
						).Error("could nto save file")
						removeFiles(saved_files, c.Logger())
						return c.JSON(http.StatusInternalServerError, AppError{
							RequestId: requestId(c),
							Code:      APP_ERR_FS_ERROR,
							Message:   "Could not ingest data",
							Payload:   appErrPayload{details: "Could not save data file"},
						})
					}
					saved_files = append(saved_files, path)
				}
			default:
				panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", ds_info.Cardinality))
			}
		}
	}

	data_ids, err := h.data_service.DataCreate(data, user_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data", info,
		).Error("could not create data")
		removeFiles(saved_files, c.Logger())
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not ingest data",
			Payload:   appErrPayload{details: "Could not create data"},
		})
	}

	if project_id != uuid.Nil {
		memberships := make([]service.ProjectDataMembershipRx, len(data_ids))
		for idx, data_id := range data_ids {
			var label *string
			if project_labels[idx] != "" {
				label = &project_labels[idx]
			}
			memberships[idx] = service.ProjectDataMembershipRx{
				Project: project_id,
				Data:    data_id,
				Creator: user_id,
				Label:   label,
			}
		}
		err = h.project_service.DataMembershipsCreate(memberships)
		if err != nil {
			c.Logger().With(
				"error", err,
				"project", project_id,
				"data", data_ids,
			).Error("could not create project data memberships")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   "Could not ingest data",
				Payload:   appErrPayload{details: "Could not add data to project"},
			})
		}
	}

	return c.JSON(http.StatusCreated, ResourceCreatedMultiple{Ids: data_ids})
}

type OrphanedDataResources struct {
	Data       []service.DataRx
	Creators   service.DataCreatorRxs
	DataTypes  []service.DataType
	Children   map[uuid.UUID]uuid.UUIDs
	Origins    []service.DataOriginRx
	Users      []service.User
	Transforms []service.DataTypeTransformRx
}

func (h *DataHandler) OrphanedData(c *echo.Context) error {
	const msgErr = "Could not get orphaned data"
	user := userId(c)

	data, err := h.data_service.OrphanedDataOfUser(user)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user,
		).Error("could not get orphaned data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	ids_data_roots := make(uuid.UUIDs, len(data))
	ids_data_type := make(uuid.UUIDs, 0)
	for idx, rx := range data {
		ids_data_roots[idx] = rx.Id
		if !slices.Contains(ids_data_type, rx.Type) {
			ids_data_type = append(ids_data_type, rx.Type)
		}
	}

	data_types, err := h.data_service.DataTypesById(ids_data_type)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data types", ids_data_type,
		).Error("could not get data types")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	children, err := h.data_service.DataDescendantsTreeManyRoots(ids_data_roots)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", ids_data_roots,
		).Error("could not get data trees")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	ids_data_all := make(uuid.UUIDs, len(ids_data_roots))
	for idx, id := range ids_data_roots {
		ids_data_all[idx] = id
	}
	for _, p_children := range children {
		for _, child := range p_children {
			if !slices.Contains(ids_data_all, child) {
				ids_data_all = append(ids_data_all, child)
			}
		}
	}

	creators, err := h.data_service.DataCreators(ids_data_all)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", ids_data_roots,
		).Error("could not get data creators")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	var ids_user uuid.UUIDs
	var ids_origin uuid.UUIDs
	for _, creator := range creators.Users {
		if !slices.Contains(ids_user, creator.Creator) {
			ids_user = append(ids_user, creator.Creator)
		}
		if !slices.Contains(ids_origin, creator.Origin) {
			ids_origin = append(ids_origin, creator.Origin)
		}
	}
	origins, err := h.data_service.DataOriginRxsById(ids_origin)
	for _, origin := range origins {
		if !slices.Contains(ids_user, origin.Creator) {
			ids_user = append(ids_user, origin.Creator)
		}
	}

	var ids_tranforms uuid.UUIDs
	for _, creator := range creators.Transforms {
		if !slices.Contains(ids_tranforms, creator.Creator) {
			ids_tranforms = append(ids_tranforms, creator.Creator)
		}
	}
	transforms, err := h.transform_service.DataTypeTransformRxs(ids_tranforms)
	for _, transform := range transforms {
		if !slices.Contains(ids_user, transform.Creator) {
			ids_user = append(ids_user, transform.Creator)
		}
	}

	users, err := h.user_service.UsersById(ids_user)
	if err != nil {
		c.Logger().With(
			"error", err,
			"users", ids_user,
		).Error("could not get users")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	resources := OrphanedDataResources{
		Data:       data,
		DataTypes:  data_types,
		Creators:   creators,
		Children:   children,
		Origins:    origins,
		Users:      users,
		Transforms: transforms,
	}

	return c.JSON(http.StatusOK, resources)
}

// `Creator` is `service.DataCreatorTransformInfo` or `service.DataCreatorUserInfo`
type DataResources struct {
	Data             service.DataRx
	DataType         service.DataType
	Properties       []service.Property
	Notes            []service.DataNote
	Creator          service.DataCreator
	Permissions      []service.DataPermission
	ProjectResources []service.DataProjectResources
	Users            []service.User
}

func (h *DataHandler) Data(c *echo.Context) error {
	user := userId(c)
	const err_msg = "Could not get data"

	data_str := c.QueryParam("id")
	data_id, err := uuid.Parse(data_str)
	if err != nil {
		c.Logger().With(
			"user", user,
			"data", data_str,
		).Info("could not parse id as uuid")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}

	data_rx, valid, err := h.data_service.DataById(data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
		).Error("could not get data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}
	if !valid {
		return c.NoContent(http.StatusNotFound)
	}

	permissions, err := h.data_service.DataUserPermission(user, data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
		).Error("could not get data user permission")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	has_permission := slices.Contains(permissions, service.DataPermissionRead)
	if !has_permission {
		has_read_all, err := h.user_service.UserHasDbPermission(
			user,
			service.DbPermissionDataReadAll,
		)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user,
			).Error("could not get user permissions")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   err_msg,
				Payload:   nil,
			})
		}

		has_permission = has_read_all
	}

	if !has_permission {
		c.Logger().With(
			"user", user,
			"data", data_id,
		).Info("insufficient permission")
		return c.NoContent(http.StatusForbidden)
	}

	data_type, valid, err := h.data_service.DataTypeById(data_rx.Type)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_rx,
			"user", user,
		).Error("could not get data type")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}
	if !valid {
		c.Logger().With(
			"data", data_rx,
			"user", user,
		).Error("data type not found")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_ENTITY_NOT_FOUND,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	properties, err := h.data_service.DataProperties(data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"user", user,
		).Error("could not get data properties")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	notes, err := h.data_service.DataNotes(data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"user", user,
		).Error("could not get data notes")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	creator, err := h.data_service.DataCreator(data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"user", user,
		).Error("could not get data origin")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	project_resources, err := h.data_service.DataProjectsResources(data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"user", user,
		).Error("could not get data project resources")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	user_is_db_owner, err := h.user_service.IsDbOwner(user)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"user", user,
		).Error("could not get user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}
	if !user_is_db_owner {
		project_permission_ids := make(uuid.UUIDs, 0, len(project_resources))
		for _, project := range project_resources {
			if project.Project.Visibility != service.VisibilityPublic {
				project_permission_ids = append(project_permission_ids, project.Project.Id)
			}
		}

		perms, err := h.project_service.ProjectsUserPermissions(project_permission_ids, user)
		if err != nil {
			c.Logger().With(
				"error", err,
				"projects", project_permission_ids,
				"user", user,
			).Error("could not get project user permissions")
			return c.JSON(http.StatusInternalServerError, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_DB_QUERY,
				Message:   err_msg,
				Payload:   nil,
			})
		}

		filtered := make([]service.DataProjectResources, 0, len(project_resources))
		for _, resources := range project_resources {
			pperms := perms[resources.Project.Id]
			if slices.Contains(pperms, service.ProjectPermissionOwner) ||
				slices.Contains(pperms, service.ProjectPermissionRead) {
				filtered = append(filtered, resources)
			}
		}
		project_resources = filtered
	}

	user_ids := uuid.UUIDs{}
	for _, note := range notes {
		user_ids = append(user_ids, note.Creator)
	}
	for _, resource := range project_resources {
		if !slices.Contains(user_ids, resource.MembershipCreator) {
			user_ids = append(user_ids, resource.MembershipCreator)
		}

		if !slices.Contains(user_ids, resource.Project.Creator) {
			user_ids = append(user_ids, resource.Project.Creator)
		}

		for _, note := range resource.Notes {
			if !slices.Contains(user_ids, note.Creator) {
				user_ids = append(user_ids, note.Creator)
			}
		}
	}

	users, err := h.user_service.UsersById(user_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"user", user,
		).Error("could not get users")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	resources := DataResources{
		Data:             data_rx,
		DataType:         data_type,
		Properties:       properties,
		Notes:            notes,
		Creator:          creator,
		Permissions:      permissions,
		ProjectResources: project_resources,
		Users:            users,
	}
	return c.JSON(http.StatusOK, resources)
}

type DataUpdate struct {
	Id         uuid.UUID
	Visibility service.Visibility
}

func (h *DataHandler) DataUpdate(c *echo.Context) error {
	user_id := userId(c)
	var update DataUpdate
	err := c.Bind(&update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("invalid update")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Could not update data",
			Payload:   nil,
		})
	}

	sufficient_permission, err := h.data_service.UserHasDataPermission(
		user_id,
		update.Id,
		service.DataPermissionModify,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not validate user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update data",
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to modify data")
		return c.JSON(http.StatusForbidden, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
			Message:   "Insuffiecient permissions",
			Payload:   `{details: "Can not update data"}`,
		})
	}

	err = h.data_service.DataUpdate(update.Id, service.DataRxUpdate{Visibility: update.Visibility})
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"update", update,
		).Error("could not update data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update data",
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)

}

type DataUpdateProperties struct {
	Remove       []string
	Create       []service.Property
	ValuesUpdate []service.PropertyValueUpdate
}

type DataResourcesPatch struct {
	Id                 uuid.UUID
	Visibility         *service.Visibility
	Properties         *DataUpdateProperties
	Notes              []service.DataNoteCreate
	ProjectMemberships []service.DataProjectMembershipPatch
}

func (h *DataHandler) DataResourcesPatch(c *echo.Context) error {
	const msgErr = "Could not patch data"
	user_id := userId(c)

	var patch DataResourcesPatch
	err := c.Bind(&patch)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("invalid update")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	user_permissions, err := h.data_service.DataUserPermission(user_id, patch.Id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	if patch.Visibility != nil {
		if !UserHasDataPermission(service.DataPermissionModify, user_permissions) {
			c.Logger().With(
				"user", user_id,
			).Info("insufficient permission to modify data")
			return c.JSON(http.StatusForbidden, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
				Message:   "Insuffiecient permissions",
				Payload:   `{details: "Can not modify data"}`,
			})
		}
	}

	has_property_update := patch.Properties != nil &&
		len(patch.Properties.Create)+len(patch.Properties.Remove)+len(patch.Properties.ValuesUpdate) > 0
	if has_property_update {
		if !UserHasDataPermission(service.DataPermissionPropertiesModify, user_permissions) {
			c.Logger().With(
				"user", user_id,
			).Info("insufficient permission to update data properties")
			return c.JSON(http.StatusForbidden, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
				Message:   "Insuffiecient permissions",
				Payload:   `{details: "Can not modify data properties"}`,
			})
		}

		err = h.validatePropertiesUpdate(c, patch.Id, *patch.Properties)
		if err != nil {
			return err
		}

	}
	if patch.Notes != nil {
		if !UserHasDataPermission(service.DataPermissionNoteCreate, user_permissions) {
			c.Logger().With(
				"user", user_id,
			).Info("insufficient permission to create data notes")
			return c.JSON(http.StatusForbidden, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INSUFFICIENT_PERMISSIONS,
				Message:   "Insuffiecient permissions",
				Payload:   `{details: "Can not create data notes"}`,
			})
		}
	}

	var properties_remove []string
	var properties_create []service.Property
	var properties_value_update []service.PropertyValueUpdate
	if patch.Properties != nil {
		properties_remove = patch.Properties.Remove
		properties_create = patch.Properties.Create
		properties_value_update = patch.Properties.ValuesUpdate
	}

	result, err := h.data_service.DataResourcesPatch(
		patch.Id,
		user_id,
		patch.Visibility,
		properties_remove,
		properties_create,
		properties_value_update,
		patch.Notes,
		patch.ProjectMemberships,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"update", patch,
		).Error("could not patch data")

		var err_not_found service.RecordNotFoundError
		if errors.As(err, &err_not_found) {
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_ENTITY_NOT_FOUND,
				Message:   msgErr,
				Payload:   nil,
			})
		}
		var err_lock service.RecordLockError
		if errors.As(err, &err_lock) {
			return c.JSON(http.StatusServiceUnavailable, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_RECORD_LOCK_NOT_ACQUIRED,
				Message:   msgErr,
				Payload:   nil,
			})
		}

		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, result)
}

type DataPropertiesUpdate struct {
	Id           uuid.UUID
	Remove       []string
	Create       []service.Property
	ValuesUpdate []service.PropertyValueUpdate
}

func (h *DataHandler) DataPropertiesUpdate(c *echo.Context) error {
	const msgErr = "Could not update data properties"
	user_id := userId(c)
	var update DataPropertiesUpdate
	err := c.Bind(&update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("invalid update")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	sufficient_permission, err := h.data_service.UserHasDataPermission(
		user_id,
		update.Id,
		service.DataPermissionPropertiesModify,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not validate user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to update data properties")
		return c.NoContent(http.StatusForbidden)
	}

	err = h.validatePropertiesUpdate(c, update.Id, DataUpdateProperties{
		Remove:       update.Remove,
		Create:       update.Create,
		ValuesUpdate: update.ValuesUpdate,
	})
	if err != nil {
		return err
	}

	err = h.data_service.DataPropertiesUpdate(update.Id, update.Remove, update.Create, update.ValuesUpdate)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"update", update,
		).Error("could not update data properties")

		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)
}

// Validates property updates by
// 1. Duplicate keys are not present in creation.
// 2. Update values are compatible with the property's data type.
func (h *DataHandler) validatePropertiesUpdate(c *echo.Context, data_id uuid.UUID, update DataUpdateProperties) error {
	const msgErr = "Could not update data properties"
	for _, property := range update.Create {
		err := validatePropertyValueAsType(property.Type, property.Value)
		if err != nil {
			c.Logger().With(
				"error", err,
				"property", property,
			).Info("incompatible property type and value")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   msgErr,
				Payload:   `{details: "Invalid property value"}`,
			})
		}
	}

	update_keys := make([]string, len(update.ValuesUpdate))
	for idx, property := range update.ValuesUpdate {
		if slices.Contains(update_keys, property.Key) {
			c.Logger().With(
				"key", property.Key,
			).Info("duplicate key in property update value")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_PAYLOAD,
				Message:   msgErr,
				Payload:   `{details: "Property key duplicated"}`,
			})
		}

		update_keys[idx] = property.Key
	}
	update_properties, err := h.data_service.DataPropertiesByKeys(data_id, update_keys)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"keys", update_keys,
		).Error("could not get updated data properties")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	for _, property := range update.ValuesUpdate {
		idx_base := slices.IndexFunc(update_properties, func(base service.Property) bool {
			return base.Key == property.Key
		})
		if idx_base < 0 {
			c.Logger().With(
				"error", err,
				"data", data_id,
				"key", property.Key,
			).Error("could not find data properties")
			panic("invalid data property update")
		}

		property_type := update_properties[idx_base].Type
		err = validatePropertyValueAsType(property_type, property.Value)
		if err != nil {
			c.Logger().With(
				"error", err,
				"property", property,
			).Error("incompatible property type and value")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   msgErr,
				Payload:   `{details: "Invalid property values"}`,
			})
		}
	}

	return nil
}

func validatePropertyValueAsType(ptype service.PropertyType, value any) error {
	ok := false
	switch ptype {
	case service.PropertyTypeBool:
		_, ok = value.(bool)
	case service.PropertyTypeFloat:
		_, ok = value.(float64)
	case service.PropertyTypeInt:
		val, ok_val := value.(float64)
		if ok_val {
			if val == math.Round(val) {
				ok = true
			}
		}
	case service.PropertyTypeUint:
		val, ok_val := value.(float64)
		if ok_val {
			ival := math.Round(val)
			if val == ival && ival >= 0 {
				ok = true
			}
		}
	case service.PropertyTypeQuantity:
		val, ok_val := value.(map[string]any)
		if ok_val {
			magnitude, ok_mag := val["Magnitude"]
			unit, ok_unit := val["Unit"]
			if ok_mag && ok_unit {
				_, ok_mag = magnitude.(float64)
				_, ok_unit = unit.(string)
				ok = ok_mag && ok_unit
			}
		}
	case service.PropertyTypeString:
		_, ok = value.(string)
	case service.PropertyTypeTimestamp:
		_, ok = value.(time.Time)
	default:
		panic(fmt.Sprintf("unexpected service.PropertyType: %#v", ptype))
	}

	if !ok {
		return fmt.Errorf("invalid value for type")
	} else {
		return nil
	}
}

type DataNotesCreate struct {
	Id    uuid.UUID
	Notes []service.DataNoteCreate
}

func (h *DataHandler) DataNotesCreate(c *echo.Context) error {
	const err_msg = "Could not create data notes"

	user_id := userId(c)
	var notes DataNotesCreate
	err := c.Bind(&notes)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("invalid data")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	sufficient_permission, err := h.data_service.UserHasDataPermission(
		user_id,
		notes.Id,
		service.DataPermissionNoteCreate,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not validate user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to create data notes")
		return c.NoContent(http.StatusForbidden)
	}

	ids, err := h.data_service.DataNotesCreate(notes.Id, user_id, notes.Notes)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data", notes.Id,
			"notes", notes.Notes,
		).Error("could not create data notes")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusCreated, ResourceCreatedMultiple{Ids: ids})
}

type RecentDataResources struct {
	Data               []service.RecentDataRx
	Origins            []service.DataOriginRx
	DataTypes          []service.DataType
	Users              []service.User
	Projects           []service.Project
	ProjectMemberships []service.ProjectDataMembershipRx
}

func (h *DataHandler) DataRecent(c *echo.Context) error {
	const err_msg = "Could not get recent data"

	user_id := userId(c)
	var limit int
	query_limit := c.QueryParam("limit")
	if query_limit == "" {
		limit = -1
	} else {
		int_limit, err := strconv.Atoi(query_limit)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user_id,
			).Info("invalid limit query")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   "Invalid limit query",
				Payload:   nil,
			})
		}
		limit = int_limit
	}

	data, err := h.data_service.DataRecentOfUser(user_id, limit)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"limit", limit,
		).Error("could not get recent user data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get recent data",
			Payload:   nil,
		})
	}

	var origin_ids uuid.UUIDs
	var type_ids uuid.UUIDs
	var user_ids uuid.UUIDs
	for _, datum := range data {
		switch datum.Creator.Type() {
		case service.DataCreatorTypeUser:
			creator := datum.Creator.(service.DataCreatorUser)
			if !slices.Contains(origin_ids, creator.Origin) {
				origin_ids = append(origin_ids, creator.Origin)
			}

			if !slices.Contains(type_ids, datum.Type) {
				type_ids = append(type_ids, datum.Type)
			}

			if !slices.Contains(user_ids, creator.Id) {
				user_ids = append(user_ids, creator.Id)
			}

		case service.DataCreatorTypeTransform:
			c.Logger().With(
				"data", datum,
			).Error("recent data should only return user data")
			panic("recent data should only return user data")
		default:
			panic("unexpected service.DataCreatorType")
		}
	}

	origins, err := h.data_service.DataOriginRxsById(origin_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"origins", origin_ids,
		).Error("could not get data origins")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	data_types, err := h.data_service.DataTypesById(type_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data types", type_ids,
		).Error("could not get data types")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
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
			Message:   err_msg,
			Payload:   nil,
		})
	}

	data_ids := make(uuid.UUIDs, len(data))
	for idx, datum := range data {
		data_ids[idx] = datum.Id
	}
	project_data_memberships, err := h.data_service.DataProjectMembershipsMany(data_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_ids,
		).Error("could not get data project memberships")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	var data_project_ids uuid.UUIDs
	for _, rx := range project_data_memberships {
		data_project_ids = append(data_project_ids, rx.Project)
	}

	prj_permissions, err := h.project_service.ProjectsUserPermissions(data_project_ids, user_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"projects", data_project_ids,
		).Error("could not get user projects permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	user_project_ids := make(uuid.UUIDs, len(data_project_ids))
	for prj, perms := range prj_permissions {
		if slices.Contains(user_project_ids, prj) {
			continue
		}

		if slices.ContainsFunc(perms, func(p service.ProjectPermission) bool {
			return p == service.ProjectPermissionOwner || p == service.ProjectPermissionRead
		}) {
			user_project_ids = append(user_project_ids, prj)
		}
	}
	projects, err := h.project_service.ProjectsById(user_project_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"projects", user_project_ids,
		).Error("could not get user projects")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	resources := RecentDataResources{
		Data:               data,
		Origins:            origins,
		DataTypes:          data_types,
		Users:              users,
		Projects:           projects,
		ProjectMemberships: project_data_memberships,
	}

	return c.JSON(http.StatusOK, resources)
}

func (h *DataHandler) DataOrigins(c *echo.Context) error {
	origins, err := h.data_service.DataOriginsAll()
	if err != nil {
		user_id := userId(c)
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not get data origins")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data origins",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusOK, origins)
}

type DataOriginCreate struct {
	Label       string     `json:"label"`
	Description string     `json:"description"`
	Active      bool       `json:"active"`
	DataTypes   uuid.UUIDs `json:"dataTypes"`
}

func (h *DataHandler) DataOriginCreate(c *echo.Context) error {
	const err_msg = "Could not create data origin"
	user_id := userId(c)
	sufficient_permission, err := h.user_service.UserHasDbPermission(
		user_id,
		service.DbPermissionDataOriginCreate,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not validate user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to create data origin")
		return c.NoContent(http.StatusForbidden)
	}

	var origin_dto DataOriginCreate
	err = c.Bind(&origin_dto)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data origin", c.Request().Body,
		).Error("invalid data origin")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	origin := service.DataOriginCreate{
		Creator:     user_id,
		Label:       origin_dto.Label,
		Description: origin_dto.Description,
		Active:      origin_dto.Active,
		DataTypes:   origin_dto.DataTypes,
	}
	id, err := h.data_service.DataOriginCreate(origin)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data origin", origin,
		).Error("could not create data origin")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   err_msg,
			Payload:   nil,
		})
	}

	res := ResourceCreated{Id: id}
	loc := url.URL{Path: "/api/data-origin"}
	loc.RawQuery = res.ToUrlQuery().Encode()
	c.Response().Header().Set(echo.HeaderLocation, loc.String())
	return c.JSON(http.StatusCreated, res)
}

func (h *DataHandler) DataOrigin(c *echo.Context) error {
	user_id := userId(c)
	origin_id, err := uuid.Parse(c.QueryParam("id"))
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data origin id", c.Param("id"),
		).Info("could not get data origin id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}

	origin, valid, err := h.data_service.DataOriginById(origin_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data origin", origin_id,
		).Error("could not get data origin")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data origin",
			Payload:   nil,
		})
	}
	if !valid {
		c.Logger().With(
			"user", user_id,
			"data origin", origin_id,
		).Error("could not get data origin")
		return c.NoContent(http.StatusNotFound)
	}

	return c.JSON(http.StatusOK, origin)
}

func (h *DataHandler) DataOriginUpdate(c *echo.Context) error {
	user_id := userId(c)
	sufficient_permission, err := h.user_service.UserHasDbPermission(
		user_id,
		service.DbPermissionDataOriginModify,
	)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Error("could not validate user permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update data origin",
			Payload:   nil,
		})
	}
	if !sufficient_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to create data origin")
		return c.NoContent(http.StatusForbidden)
	}

	var update service.DataOrigin
	err = c.Bind(&update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"update", update,
		).Error("invalid data origin update")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Could not udpate data origin",
			Payload:   nil,
		})
	}

	err = h.data_service.DataOriginUpdate(update)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"update", update,
		).Error("could not get data origin")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not update data origin",
			Payload:   nil,
		})
	}

	return c.NoContent(http.StatusOK)
}

func (h *DataHandler) DataValues(c *echo.Context) error {
	user_id := userId(c)
	data_id_str := c.QueryParam("id")
	if data_id_str == "" {
		c.Logger().With("user", user_id).Warn("data id not present")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_ITEM,
			Message:   "Missing id query",
			Payload:   nil,
		})
	}
	data_id, err := uuid.Parse(data_id_str)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data id", data_id_str,
		).Info("invalid data id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}

	permissions, err := h.data_service.DataUserPermission(user_id, data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"user", user_id,
		).Error("could not get user data permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	has_permission := slices.Contains(permissions, service.DataPermissionReadValues) ||
		slices.Contains(permissions, service.DataPermissionOwner)
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to create data origin")
		return c.NoContent(http.StatusForbidden)
	}

	values, err := h.data_service.DataValuesById(data_id)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
		).Error("could not get data values")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}

	if values.Storage == service.DataStorageFiles {
		srcs := values.Values.([]service.DataSource)
		for idx, src := range srcs {
			switch src.Cardinality {
			case service.DataSourceCardinalityMultiple:
				info := src.Source.([]service.SourceFileInfo)
				for idx := range info {
					info[idx].Path = ""
				}
			case service.DataSourceCardinalitySingle:
				info := src.Source.(service.SourceFileInfo)
				info.Path = ""
				srcs[idx].Source = info
			default:
				panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", src.Cardinality))
			}
		}
	}

	return c.JSON(http.StatusOK, values)
}

func (h *DataHandler) DataValuesPreview(c *echo.Context) error {
	const previewInternalMultipleLimitDefault = 100

	user_id := userId(c)
	data_id_str := c.QueryParam("id")
	if data_id_str == "" {
		c.Logger().With("user", user_id).Warn("data id not present")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "id query must be present",
			Payload:   nil,
		})
	}
	data_id, err := uuid.Parse(data_id_str)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
			"data id", data_id_str,
		).Info("invalid data id")
		return c.JSON(http.StatusUnprocessableEntity, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_UUID,
			Message:   "Invalid id query",
			Payload:   nil,
		})
	}

	has_permission, err := h.data_service.UserHasDataPermission(user_id, data_id, service.DataPermissionReadValues)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
			"user", user_id,
		).Error("could not get user data permissions")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	if !has_permission {
		c.Logger().With(
			"user", user_id,
		).Info("insufficient permission to create data origin")
		return c.NoContent(http.StatusForbidden)
	}

	preview, valid, err := h.data_service.DataValuesPreviewById(data_id, previewInternalMultipleLimitDefault)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_id,
		).Error("could not get data preview")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data",
			Payload:   nil,
		})
	}
	if !valid {
		return c.NoContent(http.StatusNotFound)
	}

	if preview.Storage == service.DataStorageFiles {
		srcs := preview.Preview.([]service.DataSource)
		for idx, src := range srcs {
			switch src.Cardinality {
			case service.DataSourceCardinalityMultiple:
				info := src.Source.([]service.SourceFileInfo)
				for idx := range info {
					info[idx].Path = ""
				}
			case service.DataSourceCardinalitySingle:
				info := src.Source.(service.SourceFileInfo)
				info.Path = ""
				srcs[idx].Source = info
			default:
				panic(fmt.Sprintf("unexpected service.DataSourceCardinality: %#v", src.Cardinality))
			}
		}
	}

	return c.JSON(http.StatusOK, preview)
}

func sanitizeStringForFilename(s string) string {
	invalid := regexp.MustCompile(`[^\w\d\s\.\-_]`)
	sanitized := invalid.ReplaceAllString(s, "_")
	return string(sanitized)
}

func formatTimeForFilename(t time.Time) string {
	return fmt.Sprintf(
		"%d-%02d-%02d-%02d-%02d-%02d",
		t.Year(),
		t.Month(),
		t.Day(),
		t.Hour(),
		t.Minute(),
		t.Second(),
	)
}

func copyFileToZipArchive(
	logger *slog.Logger,
	archive *zip.Writer,
	path string,
	filename string,
) error {
	f, err := archive.Create(filename)
	if err != nil {
		logger.With(
			"error", err,
		).Error("zip archive could not create file")
		return err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		logger.With(
			"error", err,
			"file", path,
		).Error("could not read file")
		return err
	}

	_, err = f.Write(data)
	if err != nil {
		logger.With(
			"error", err,
			"file", path,
		).Error("could not write data to archive file")
		return err
	}

	return nil
}

func writeBytesToZipArchive(
	logger *slog.Logger,
	archive *zip.Writer,
	data []byte,
	filename string,
) error {
	f, err := archive.Create(filename)
	if err != nil {
		logger.With(
			"error", err,
		).Error("zip archive could not create file")
		return err
	}
	_, err = f.Write(data)
	if err != nil {
		logger.With(
			"error", err,
		).Error("could not write data to archive file")
		return err
	}

	return nil
}

func removeFiles(paths []string, logger *slog.Logger) {
	for _, path := range paths {
		err := os.Remove(path)
		if err != nil {
			logger.With(
				"error", err,
				"file", path,
			).Error("could not remove file")
		}
	}
}

func (h *DataHandler) DataStats(c *echo.Context) error {
	user_id := userId(c)

	stats, err := h.data_service.DataStats(user_id)
	if err != nil {
		c.Logger().With("error", err).Error("could not get data stats")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   "Could not get data stats",
			Payload:   nil,
		})
	}

	return c.JSON(http.StatusCreated, stats)
}

type DataScanRecord struct {
	Data               service.DataRx
	Properties         []service.Property
	Creator            service.DataCreator
	ProjectMemberships []service.ProjectDataMembershipRx
}

type DataScanResources struct {
	Data          []DataScanRecord
	DataTypes     []service.DataType
	Origins       []service.DataOriginRx
	Users         []service.User
	Transforms    []service.DataTypeTransformRx
	TransformCmds []service.DataTypeTransformCmdRx
	Projects      []service.Project
}

func (h *DataHandler) DataScan(c *echo.Context) error {
	type scanQueryParams struct {
		Limit   int      `query:"limit"`
		Offset  int      `query:"offset"`
		OrderBy []string `query:"orderby"`
		Query   *string  `query:"query"`
	}
	type scanQuery struct {
		Limit   int                   `query:"limit"`
		Offset  int                   `query:"offset"`
		OrderBy []service.OrderClause `query:"orderby"`
		Query   *string               `query:"query"`
	}

	user_id := userId(c)
	const msgErr = "Could not get data"

	var params scanQueryParams
	err := c.Bind(&params)
	if err != nil {
		c.Logger().With(
			"error", err,
			"user", user_id,
		).Info("could not bind data")
		return c.JSON(http.StatusBadRequest, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_INVALID_PAYLOAD,
			Message:   "Invalid query",
			Payload:   nil,
		})
	}
	req := scanQuery{
		Limit:   params.Limit,
		Offset:  params.Offset,
		OrderBy: make([]service.OrderClause, 0, 1),
		Query:   params.Query,
	}
	orderbyTimestamp := false
	for _, clause := range params.OrderBy {
		cparams := strings.Split(clause, ":")
		var col_str string
		var dir service.OrderDirection
		switch len(cparams) {
		case 1:
			col_str = cparams[0]
			dir = service.OrderDirectionAscending
		case 2:
			col_str = cparams[0]
			switch strings.ToLower(cparams[1]) {
			case "asc":
				dir = service.OrderDirectionAscending
			case "desc":
				dir = service.OrderDirectionDescending
			default:
				c.Logger().With(
					"error", err,
					"user", user_id,
					"direction", cparams[1],
				).Info("invalid order direction")
				return c.JSON(http.StatusBadRequest, AppError{
					RequestId: requestId(c),
					Code:      APP_ERR_INVALID_PAYLOAD,
					Message:   "Invalid query",
					Payload:   nil,
				})
			}
		default:
			c.Logger().With(
				"error", err,
				"user", user_id,
				"orderby", clause,
			).Info("invalid orderby query")
			return c.JSON(http.StatusBadRequest, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_PAYLOAD,
				Message:   "Invalid query",
				Payload:   nil,
			})
		}

		var col service.OrderByDataColumn
		switch col_str {
		case service.OrderByDataColumnTimestamp:
			col = service.OrderByDataColumnTimestamp
		case service.OrderByDataColumnDataType:
			col = service.OrderByDataColumnDataType
		case service.OrderByDataColumnCreator:
			col = service.OrderByDataColumnCreator
		case service.OrderByDataColumnVisibility:
			col = service.OrderByDataColumnVisibility
		default:
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_PAYLOAD,
				Message:   "Invalid orderby query param",
				Payload:   nil,
			})
		}

		if col == service.OrderByDataColumnTimestamp {
			orderbyTimestamp = true
		}
		req.OrderBy = append(req.OrderBy, service.OrderClause{
			Column:    col,
			Direction: dir,
		})
	}
	if !orderbyTimestamp {
		req.OrderBy = append(req.OrderBy, service.OrderClause{
			Column:    "timestamp",
			Direction: service.OrderDirectionDescending,
		})
	}

	var data_ids uuid.UUIDs
	if req.Query == nil {
		data_ids, err = h.data_service.DataScan(user_id, req.Limit, req.Offset, req.OrderBy)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user_id,
				"request", req,
			).Error("could not parse serach query")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   "Invalid query",
				Payload:   fmt.Sprintf("{details: %v}", err),
			})
		}
	} else {
		exprs, err := query.Parse(*req.Query)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user_id,
				"request", req,
				"query", req.Query,
			).Error("could not parse serach query")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   "Invalid query",
				Payload:   fmt.Sprintf("{details: %v}", err),
			})
		}
		data_ids, err = h.query_service.QueryDataScan(
			user_id,
			exprs,
			req.Limit,
			req.Offset,
			req.OrderBy,
		)
		if err != nil {
			c.Logger().With(
				"error", err,
				"user", user_id,
				"query", req.Query,
			).Error("could not parse serach query")
			return c.JSON(http.StatusUnprocessableEntity, AppError{
				RequestId: requestId(c),
				Code:      APP_ERR_INVALID_ITEM,
				Message:   "Invalid query",
				Payload:   fmt.Sprintf("{details: %v}", err),
			})
		}
	}

	data, err := h.data_service.DataByIds(data_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_ids,
		).Error("could not get data")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	data_properties, err := h.data_service.DataPropertiesById(data_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_ids,
		).Error("could not get data properties")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	data_rows := make([]DataScanRecord, len(data_ids))
	for idx, id := range data_ids {
		idx_data := slices.IndexFunc(data, func(datum service.DataRx) bool {
			return datum.Id == id
		})
		if idx_data < 0 {
			panic("invalid data")
		}

		data_rx := data[idx_data]
		data_rows[idx] = DataScanRecord{
			Data:       data_rx,
			Properties: data_properties[data_rx.Id],
		}
	}

	data_type_ids := uuid.UUIDs{}
	for _, d := range data {
		if !slices.Contains(data_type_ids, d.Type) {
			data_type_ids = append(data_type_ids, d.Type)
		}
	}
	data_types, err := h.data_service.DataTypesById(data_type_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data types", data_type_ids,
		).Error("could not get data types")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	data_creators, err := h.data_service.DataCreators(data_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_ids,
		).Error("could not get data creators")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	user_ids := make(uuid.UUIDs, 0)
	creator_transform_ids := make([]service.DataTypeTransformCmdId, 0)
	data_origin_ids := make(uuid.UUIDs, 0)
	for _, creator := range data_creators.Users {
		idx := slices.IndexFunc(data_rows, func(rx DataScanRecord) bool {
			return rx.Data.Id == creator.Data
		})
		if idx < 0 {
			panic("invalid data")
		}

		if !slices.Contains(data_origin_ids, creator.Origin) {
			data_origin_ids = append(data_origin_ids, creator.Origin)
		}
		if !slices.Contains(user_ids, creator.Creator) {
			user_ids = append(user_ids, creator.Creator)
		}

		data_rows[idx].Creator = service.DataCreatorUser{
			Id:         creator.Creator,
			OriginType: creator.OriginType,
			Origin:     creator.Origin,
		}
	}
	for _, creator := range data_creators.Transforms {
		idx := slices.IndexFunc(data_rows, func(rx DataScanRecord) bool {
			return rx.Data.Id == creator.Data
		})
		if idx < 0 {
			panic("invalid data")
		}

		tdx := slices.IndexFunc(creator_transform_ids, func(id service.DataTypeTransformCmdId) bool {
			return id.Id == creator.Creator && id.Revision == creator.Revision
		})
		if tdx < 0 {
			creator_transform_ids = append(creator_transform_ids, service.DataTypeTransformCmdId{
				Id:       creator.Creator,
				Revision: creator.Revision,
			})
		}
		data_rows[idx].Creator = service.DataCreatorTransform{
			Id:       creator.Creator,
			Revision: creator.Revision,
		}
	}

	origins, err := h.data_service.DataOriginRxsById(data_origin_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"origins", data_origin_ids,
		).Error("could not get data origins")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	project_memberships, err := h.project_service.DataMemberships(data_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"data", data_ids,
		).Error("could not get project memberships")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}
	project_ids := make(uuid.UUIDs, 0)
	for _, membership := range project_memberships {
		idx := slices.IndexFunc(data_rows, func(rx DataScanRecord) bool {
			return rx.Data.Id == membership.Data
		})
		if idx < 0 {
			panic("invalid data")
		}

		user_ids = append(user_ids, membership.Creator)
		project_ids = append(project_ids, membership.Project)
		if data_rows[idx].ProjectMemberships == nil {
			data_rows[idx].ProjectMemberships = []service.ProjectDataMembershipRx{membership}
		} else {
			data_rows[idx].ProjectMemberships = append(data_rows[idx].ProjectMemberships, membership)
		}
	}

	projects, err := h.project_service.ProjectsById(project_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"projects", project_ids,
		).Error("could not get project")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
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
			Message:   msgErr,
			Payload:   nil,
		})
	}

	transform_ids := make(uuid.UUIDs, 0)
	for _, id := range creator_transform_ids {
		if !slices.Contains(transform_ids, id.Id) {
			transform_ids = append(transform_ids, id.Id)
		}
	}

	transforms, err := h.transform_service.DataTypeTransformRxs(transform_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"tranforms", transform_ids,
		).Error("could not get data type transforms")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	transform_cmds, err := h.transform_service.DataTypeTransformCmdRxs(creator_transform_ids)
	if err != nil {
		c.Logger().With(
			"error", err,
			"tranforms", transform_ids,
		).Error("could not get data type transform commands")
		return c.JSON(http.StatusInternalServerError, AppError{
			RequestId: requestId(c),
			Code:      APP_ERR_DB_QUERY,
			Message:   msgErr,
			Payload:   nil,
		})
	}

	resources := DataScanResources{
		Data:          data_rows,
		DataTypes:     data_types,
		Origins:       origins,
		Users:         users,
		Transforms:    transforms,
		TransformCmds: transform_cmds,
		Projects:      projects,
	}

	return c.JSON(http.StatusOK, resources)
}
